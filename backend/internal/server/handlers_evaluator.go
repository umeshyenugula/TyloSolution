package server

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/evaluations"
	"github.com/tylosolution/platform/internal/httpx"
	"github.com/tylosolution/platform/internal/learning"
	"github.com/tylosolution/platform/internal/middleware"
)

func (a *App) ensureEvaluatorTrackAccess(r *http.Request, trackID string, requireEdit bool) (*domain.User, bool) {
	u := middleware.CurrentUser(r.Context())
	if u.Role == domain.RoleAdmin {
		return u, true
	}
	assigned, canEdit, err := a.Store.GetEvaluatorTrackPermission(r.Context(), u.ID, trackID)
	if err != nil || !assigned {
		return u, false
	}
	if requireEdit && !canEdit {
		return u, false
	}
	return u, true
}

func (a *App) handleEvaluatorTracks(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	tracks, err := a.Store.ListEvaluatorTracks(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not load assigned tracks")
		return
	}
	httpx.JSON(w, http.StatusOK, tracks, "Assigned tracks loaded")
}

func (a *App) handleEvaluatorTrackStudents(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	if _, ok := a.ensureEvaluatorTrackAccess(r, trackID, false); !ok {
		httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", "You are not assigned to this internship track")
		return
	}
	apps, err := a.Store.ListApplications(r.Context(), trackID, string(domain.AppAccepted))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load track students")
		return
	}
	var out []map[string]any
	for _, app := range apps {
		prof, _ := a.Store.GetStudentProfile(r.Context(), app.StudentID)
		score, _ := a.Scoring.ComputeStudentTrackScore(r.Context(), app.StudentID, trackID)
		out = append(out, map[string]any{
			"application": app,
			"profile":     prof,
			"progress":    score,
		})
	}
	httpx.JSON(w, http.StatusOK, out, "Track students loaded")
}

func (a *App) handleEvaluatorTrackAssignments(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	if _, ok := a.ensureEvaluatorTrackAccess(r, trackID, false); !ok {
		httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", "You are not assigned to this internship track")
		return
	}
	assigns, err := a.Store.ListAssignmentsByTrack(r.Context(), trackID, false)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load assignments")
		return
	}
	httpx.JSON(w, http.StatusOK, assigns, "Track assignments loaded")
}

func (a *App) handleEvaluatorTrackModules(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	if _, ok := a.ensureEvaluatorTrackAccess(r, trackID, false); !ok {
		httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", "You are not assigned to this internship track")
		return
	}
	mods, err := a.Store.ListModulesByTrack(r.Context(), trackID, false)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load modules")
		return
	}
	httpx.JSON(w, http.StatusOK, mods, "Track modules loaded")
}

func (a *App) handleEvaluatorSubmissions(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	trackID := r.URL.Query().Get("track_id")

	var trackIDs []string
	if trackID != "" {
		if _, ok := a.ensureEvaluatorTrackAccess(r, trackID, false); !ok {
			httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", "You are not assigned to this internship track")
			return
		}
		trackIDs = []string{trackID}
	} else {
		assigned, _ := a.Store.ListEvaluatorTracks(r.Context(), u.ID)
		for _, tv := range assigned {
			trackIDs = append(trackIDs, tv.Track.ID)
		}
	}

	all := []map[string]any{}
	for _, tid := range trackIDs {
		subs, _ := a.Store.ListTrackSubmissions(r.Context(), tid)
		for _, sub := range subs {
			eval, _ := a.Store.GetOfficialEvaluation(r.Context(), sub.AssignmentID, sub.StudentID)
			asgn, _ := a.Store.GetAssignmentByID(r.Context(), sub.AssignmentID)
			all = append(all, map[string]any{
				"submission": sub,
				"evaluation": eval,
				"assignment": asgn,
			})
		}
	}
	httpx.JSON(w, http.StatusOK, all, "Submissions loaded")
}

func (a *App) handleEvaluateSubmission(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	subID := chi.URLParam(r, "id")
	var in evaluations.EvaluateInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid evaluation payload")
		return
	}
	saved, err := a.Evals.Evaluate(r.Context(), u.ID, u.Role, subID, in, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		if errors.Is(err, evaluations.ErrTrackUnauthorized) {
			httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", err.Error())
			return
		}
		if errors.Is(err, evaluations.ErrMarksOutOfRange) || errors.Is(err, evaluations.ErrRubricIncomplete) {
			httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		httpx.Error(w, http.StatusBadRequest, "EVALUATION_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, saved, "Evaluation saved and score recalculated")
}

func (a *App) handleEvaluatorCreateModule(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	u, ok := a.ensureEvaluatorTrackAccess(r, trackID, true)
	if !ok {
		httpx.Error(w, http.StatusForbidden, "CONTENT_EDIT_FORBIDDEN", "Content editing permission not granted for this track")
		return
	}
	a.createModuleForTrack(w, r, u.ID, trackID)
}

func (a *App) handleEvaluatorUpdateModule(w http.ResponseWriter, r *http.Request) {
	modID := chi.URLParam(r, "id")
	existing, err := a.Store.GetModuleByID(r.Context(), modID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Module not found")
		return
	}
	u, ok := a.ensureEvaluatorTrackAccess(r, existing.TrackID, true)
	if !ok {
		httpx.Error(w, http.StatusForbidden, "CONTENT_EDIT_FORBIDDEN", "Content editing permission not granted for this track")
		return
	}
	a.updateModuleRecord(w, r, u.ID, existing)
}

func (a *App) handleEvaluatorTrackAnalytics(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	if _, ok := a.ensureEvaluatorTrackAccess(r, trackID, false); !ok {
		httpx.Error(w, http.StatusForbidden, "TRACK_FORBIDDEN", "You are not assigned to this track")
		return
	}
	apps, _ := a.Store.ListApplications(r.Context(), trackID, string(domain.AppAccepted))
	subs, _ := a.Store.ListTrackSubmissions(r.Context(), trackID)

	var pending int
	for _, s := range subs {
		if s.Status == domain.SubSubmitted || s.Status == domain.SubResubmitted || s.Status == domain.SubUnderEvaluation {
			pending++
		}
	}

	var totalPct, totalModPct float64
	tierDist := map[domain.AchievementLevel]int{}
	var attention []string
	for _, app := range apps {
		sum, err := a.Scoring.ComputeStudentTrackScore(r.Context(), app.StudentID, trackID)
		if err != nil {
			continue
		}
		totalPct += sum.FinalPercentage
		if sum.TotalModules > 0 {
			totalModPct += float64(sum.CompletedModules) * 100.0 / float64(sum.TotalModules)
		}
		tierDist[sum.AchievementLevel]++
		if sum.FinalPercentage < 40 && sum.EvaluatedAssignments > 0 {
			attention = append(attention, app.StudentName)
		}
	}
	n := len(apps)
	avgPct, avgMod := 0.0, 0.0
	if n > 0 {
		avgPct = totalPct / float64(n)
		avgMod = totalModPct / float64(n)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"enrolled_students":       n,
		"pending_evaluations":     pending,
		"average_score_pct":       avgPct,
		"module_completion_pct":   avgMod,
		"grade_distribution":      tierDist,
		"students_needing_review": attention,
	}, "Track analytics computed")
}

// Shared module creation/update helpers (enforces role boundaries before calling)
func (a *App) createModuleForTrack(w http.ResponseWriter, r *http.Request, actorID, trackID string) {
	var in struct {
		Title                string                  `json:"title"`
		Description          string                  `json:"description"`
		ContentHTML          string                  `json:"content_html"`
		LearningObjectives   []string                `json:"learning_objectives"`
		EstimatedMinutes     int                     `json:"estimated_minutes"`
		DisplayOrder         int                     `json:"display_order"`
		IsRequired           bool                    `json:"is_required"`
		PrerequisiteModuleID *string                 `json:"prerequisite_module_id"`
		Resources            []domain.ModuleResource `json:"resources"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid module payload")
		return
	}
	if strings.TrimSpace(in.Title) == "" {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Module title is required")
		return
	}
	if in.EstimatedMinutes <= 0 {
		in.EstimatedMinutes = 60
	}
	if in.LearningObjectives == nil {
		in.LearningObjectives = []string{}
	}
	if in.PrerequisiteModuleID != nil {
		trimmed := strings.TrimSpace(*in.PrerequisiteModuleID)
		if trimmed == "" {
			in.PrerequisiteModuleID = nil
		} else {
			if _, parseErr := uuid.Parse(trimmed); parseErr != nil {
				httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid prerequisite module ID")
				return
			}
			in.PrerequisiteModuleID = &trimmed
		}
	}
	now := time.Now().UTC()
	mod := domain.CourseModule{
		ID:                   uuid.NewString(),
		TrackID:              trackID,
		Title:                strings.TrimSpace(in.Title),
		Description:          strings.TrimSpace(in.Description),
		ContentHTML:          learning.SanitizeHTML(in.ContentHTML),
		LearningObjectives:   in.LearningObjectives,
		EstimatedMinutes:     in.EstimatedMinutes,
		DisplayOrder:         in.DisplayOrder,
		IsRequired:           in.IsRequired,
		PrerequisiteModuleID: in.PrerequisiteModuleID,
		CreatedBy:            actorID,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	created, err := a.Store.CreateModule(r.Context(), mod, in.Resources)
	if err != nil {
		slog.Default().Error("create_module_failed", "track_id", trackID, "error", err.Error())
		httpx.Error(w, http.StatusInternalServerError, "CREATE_FAILED", "Could not create module")
		return
	}
	httpx.JSON(w, http.StatusCreated, created, "Module created")
}

func (a *App) updateModuleRecord(w http.ResponseWriter, r *http.Request, actorID string, existing *domain.CourseModule) {
	var in struct {
		Title                string                  `json:"title"`
		Description          string                  `json:"description"`
		ContentHTML          *string                 `json:"content_html"`
		LearningObjectives   []string                `json:"learning_objectives"`
		EstimatedMinutes     int                     `json:"estimated_minutes"`
		DisplayOrder         int                     `json:"display_order"`
		IsRequired           *bool                   `json:"is_required"`
		PrerequisiteModuleID *string                 `json:"prerequisite_module_id"`
		IsArchived           *bool                   `json:"is_archived"`
		Resources            []domain.ModuleResource `json:"resources"`
		ChangeSummary        string                  `json:"change_summary"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid module update payload")
		return
	}
	if strings.TrimSpace(in.Title) != "" {
		existing.Title = strings.TrimSpace(in.Title)
	}
	if strings.TrimSpace(in.Description) != "" {
		existing.Description = strings.TrimSpace(in.Description)
	}
	if in.ContentHTML != nil {
		existing.ContentHTML = learning.SanitizeHTML(*in.ContentHTML)
	}
	if in.LearningObjectives != nil {
		existing.LearningObjectives = in.LearningObjectives
	} else if existing.LearningObjectives == nil {
		existing.LearningObjectives = []string{}
	}
	if in.EstimatedMinutes > 0 {
		existing.EstimatedMinutes = in.EstimatedMinutes
	}
	if in.DisplayOrder > 0 {
		existing.DisplayOrder = in.DisplayOrder
	}
	if in.IsRequired != nil {
		existing.IsRequired = *in.IsRequired
	}
	if in.PrerequisiteModuleID != nil {
		trimmed := strings.TrimSpace(*in.PrerequisiteModuleID)
		if trimmed == "" {
			existing.PrerequisiteModuleID = nil
		} else if trimmed == existing.ID {
			httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "A module cannot depend on itself as a prerequisite")
			return
		} else {
			if _, parseErr := uuid.Parse(trimmed); parseErr != nil {
				httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid prerequisite module ID")
				return
			}
			existing.PrerequisiteModuleID = &trimmed
		}
	}
	if in.IsArchived != nil {
		existing.IsArchived = *in.IsArchived
	}
	updated, err := a.Store.UpdateModule(r.Context(), *existing, in.Resources, actorID, in.ChangeSummary)
	if err != nil {
		slog.Default().Error("update_module_failed", "module_id", existing.ID, "error", err.Error())
		httpx.Error(w, http.StatusInternalServerError, "UPDATE_FAILED", "Could not update module")
		return
	}
	httpx.JSON(w, http.StatusOK, updated, "Module updated with content versioning")
}
