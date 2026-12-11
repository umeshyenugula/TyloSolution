package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/certificates"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/evaluations"
	"github.com/tylosolution/platform/internal/httpx"
	"github.com/tylosolution/platform/internal/middleware"
	"github.com/tylosolution/platform/internal/payments"
)

func (a *App) handleAdminAnalytics(w http.ResponseWriter, r *http.Request) {
	stats, err := a.Store.GetAdminAnalytics(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ANALYTICS_FAILED", "Failed to compute analytics")
		return
	}
	httpx.JSON(w, http.StatusOK, stats, "Admin analytics loaded")
}

func (a *App) handleAdminListInternships(w http.ResponseWriter, r *http.Request) {
	tracks, err := a.Store.ListTracks(r.Context(), database.TrackFilter{IncludeAll: true})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to list tracks")
		return
	}
	httpx.JSON(w, http.StatusOK, tracks, "All tracks loaded")
}

func (a *App) handleAdminCreateInternship(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in struct {
		Title                string               `json:"title"`
		Slug                 string               `json:"slug"`
		Domain               string               `json:"domain"`
		ShortDescription     string               `json:"short_description"`
		Description          string               `json:"description"`
		BannerPath           string               `json:"banner_path"`
		EnrollmentPricePaise int64                `json:"enrollment_price_paise"`
		Currency             string               `json:"currency"`
		DurationLabel        string               `json:"duration_label"`
		DurationWeeks        int                  `json:"duration_weeks"`
		StartDate            string               `json:"start_date"`
		EndDate              string               `json:"end_date"`
		ApplicationDeadline  string               `json:"application_deadline"`
		Eligibility          string               `json:"eligibility"`
		Prerequisites        string               `json:"prerequisites"`
		LearningOutcomes     []string             `json:"learning_outcomes"`
		AvailableSeats       *int                 `json:"available_seats"`
		PaymentPolicy        domain.PaymentPolicy `json:"payment_policy"`
		RefundPolicySummary  string               `json:"refund_policy_summary"`
		Status               domain.TrackStatus   `json:"status"`
		IsFeatured           bool                 `json:"is_featured"`
		Topics               []domain.TrackTopic  `json:"topics"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid track payload")
		return
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Slug) == "" || in.EnrollmentPricePaise < 0 {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Title, slug, and non-negative price are required")
		return
	}
	now := time.Now().UTC()
	startDate := parseDateOr(in.StartDate, now.Add(14*24*time.Hour))
	endDate := parseDateOr(in.EndDate, startDate.Add(56*24*time.Hour))
	deadline := parseDateOr(in.ApplicationDeadline, startDate.Add(-2*24*time.Hour))
	if in.Currency == "" {
		in.Currency = "INR"
	}
	if in.DurationWeeks <= 0 {
		in.DurationWeeks = 8
	}
	if in.DurationLabel == "" {
		in.DurationLabel = strconv.Itoa(in.DurationWeeks) + " Weeks"
	}
	if in.PaymentPolicy == "" {
		in.PaymentPolicy = domain.PolicyPaymentBeforeReview
	}
	if in.Status == "" {
		in.Status = domain.TrackDraft
	}
	if in.LearningOutcomes == nil {
		in.LearningOutcomes = []string{}
	}
	tr := domain.InternshipTrack{
		ID: uuid.NewString(), Title: strings.TrimSpace(in.Title), Slug: strings.ToLower(strings.TrimSpace(in.Slug)),
		Domain: strings.TrimSpace(in.Domain), ShortDescription: strings.TrimSpace(in.ShortDescription),
		Description: strings.TrimSpace(in.Description), BannerPath: in.BannerPath,
		EnrollmentPricePaise: in.EnrollmentPricePaise, Currency: in.Currency,
		DurationLabel: in.DurationLabel, DurationWeeks: in.DurationWeeks,
		StartDate: startDate, EndDate: endDate, ApplicationDeadline: deadline,
		Eligibility: in.Eligibility, Prerequisites: in.Prerequisites, LearningOutcomes: in.LearningOutcomes,
		AvailableSeats: in.AvailableSeats, PaymentPolicy: in.PaymentPolicy,
		RefundPolicySummary: in.RefundPolicySummary, Status: in.Status, IsFeatured: in.IsFeatured,
		CreatedBy: u.ID, CreatedAt: now, UpdatedAt: now,
	}
	created, err := a.Store.CreateTrack(r.Context(), tr, in.Topics)
	if err != nil {
		if errors.Is(err, database.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "SLUG_EXISTS", "A track with this slug already exists")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "CREATE_FAILED", "Could not create track")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "TRACK_CREATED", "TRACK", created.ID, nil, map[string]any{"title": created.Title, "status": created.Status}, "Internship track created", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusCreated, created, "Internship track created")
}

func (a *App) handleAdminUpdateInternship(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	id := chi.URLParam(r, "id")
	ex, err := a.Store.GetTrackByID(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Track not found")
		return
	}
	var in struct {
		Title                *string               `json:"title"`
		Domain               *string               `json:"domain"`
		ShortDescription     *string               `json:"short_description"`
		Description          *string               `json:"description"`
		EnrollmentPricePaise *int64                `json:"enrollment_price_paise"`
		DurationLabel        *string               `json:"duration_label"`
		DurationWeeks        *int                  `json:"duration_weeks"`
		Eligibility          *string               `json:"eligibility"`
		Prerequisites        *string               `json:"prerequisites"`
		AvailableSeats       *int                  `json:"available_seats"`
		PaymentPolicy        *domain.PaymentPolicy `json:"payment_policy"`
		RefundPolicySummary  *string               `json:"refund_policy_summary"`
		Status               *domain.TrackStatus   `json:"status"`
		IsFeatured           *bool                 `json:"is_featured"`
		Topics               []domain.TrackTopic   `json:"topics"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid update payload")
		return
	}
	oldStatus := ex.Status
	if in.Title != nil {
		ex.Title = strings.TrimSpace(*in.Title)
	}
	if in.Domain != nil {
		ex.Domain = strings.TrimSpace(*in.Domain)
	}
	if in.ShortDescription != nil {
		ex.ShortDescription = strings.TrimSpace(*in.ShortDescription)
	}
	if in.Description != nil {
		ex.Description = strings.TrimSpace(*in.Description)
	}
	if in.EnrollmentPricePaise != nil && *in.EnrollmentPricePaise >= 0 {
		ex.EnrollmentPricePaise = *in.EnrollmentPricePaise
	}
	if in.DurationLabel != nil {
		ex.DurationLabel = *in.DurationLabel
	}
	if in.DurationWeeks != nil && *in.DurationWeeks > 0 {
		ex.DurationWeeks = *in.DurationWeeks
	}
	if in.Eligibility != nil {
		ex.Eligibility = *in.Eligibility
	}
	if in.Prerequisites != nil {
		ex.Prerequisites = *in.Prerequisites
	}
	if in.AvailableSeats != nil {
		ex.AvailableSeats = in.AvailableSeats
	}
	if in.PaymentPolicy != nil {
		ex.PaymentPolicy = *in.PaymentPolicy
	}
	if in.RefundPolicySummary != nil {
		ex.RefundPolicySummary = *in.RefundPolicySummary
	}
	if in.Status != nil {
		ex.Status = *in.Status
	}
	if in.IsFeatured != nil {
		ex.IsFeatured = *in.IsFeatured
	}
	updated, err := a.Store.UpdateTrack(r.Context(), *ex, in.Topics)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "UPDATE_FAILED", "Could not update track")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "TRACK_UPDATED", "TRACK", updated.ID,
		map[string]any{"status": oldStatus}, map[string]any{"status": updated.Status}, "Track updated", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, updated, "Track updated")
}

func (a *App) handleAdminTrackModules(w http.ResponseWriter, r *http.Request) {
	mods, err := a.Store.ListModulesByTrack(r.Context(), chi.URLParam(r, "id"), true)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load modules")
		return
	}
	httpx.JSON(w, http.StatusOK, mods, "Track modules loaded")
}

func (a *App) handleAdminCreateModule(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	a.createModuleForTrack(w, r, u.ID, chi.URLParam(r, "id"))
}

func (a *App) handleAdminUpdateModule(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	ex, err := a.Store.GetModuleByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Module not found")
		return
	}
	a.updateModuleRecord(w, r, u.ID, ex)
}

func (a *App) handleAdminTrackAssignments(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListAssignmentsByTrack(r.Context(), chi.URLParam(r, "id"), true)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load assignments")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Track assignments loaded")
}

func (a *App) handleAdminCreateAssignment(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	trackID := chi.URLParam(r, "id")
	var in struct {
		AssignmentNumber  int                       `json:"assignment_number"`
		Title             string                    `json:"title"`
		Description       string                    `json:"description"`
		Instructions      string                    `json:"instructions"`
		MaxMarks          float64                   `json:"max_marks"`
		PassingMarks      float64                   `json:"passing_marks"`
		Deadline          string                    `json:"deadline"`
		SubmissionFormat  string                    `json:"submission_format"`
		AllowedFileTypes  []string                  `json:"allowed_file_types"`
		MaxFileSizeBytes  int64                     `json:"max_file_size_bytes"`
		AllowResubmission bool                      `json:"allow_resubmission"`
		IsMandatory       bool                      `json:"is_mandatory"`
		Rubrics           []domain.AssignmentRubric `json:"rubrics"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid assignment payload")
		return
	}
	if strings.TrimSpace(in.Title) == "" || in.MaxMarks <= 0 || in.PassingMarks < 0 || in.PassingMarks > in.MaxMarks {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Valid title, positive max_marks, and valid passing_marks required")
		return
	}
	if len(in.AllowedFileTypes) == 0 {
		in.AllowedFileTypes = []string{"pdf", "docx", "zip"}
	}
	if in.MaxFileSizeBytes <= 0 {
		in.MaxFileSizeBytes = 10 << 20
	}
	if in.AssignmentNumber <= 0 {
		in.AssignmentNumber = 1
	}
	now := time.Now().UTC()
	asgn := domain.Assignment{
		ID: uuid.NewString(), TrackID: trackID, AssignmentNumber: in.AssignmentNumber,
		Title: strings.TrimSpace(in.Title), Description: strings.TrimSpace(in.Description),
		Instructions: strings.TrimSpace(in.Instructions), MaxMarks: in.MaxMarks, PassingMarks: in.PassingMarks,
		Deadline: parseDateOr(in.Deadline, now.Add(30*24*time.Hour)), SubmissionFormat: "FILE_AND_TEXT",
		AllowedFileTypes: in.AllowedFileTypes, MaxFileSizeBytes: in.MaxFileSizeBytes,
		AllowResubmission: in.AllowResubmission, IsMandatory: in.IsMandatory, IsActive: true,
		CreatedBy: u.ID, CreatedAt: now, UpdatedAt: now,
	}
	created, err := a.Store.CreateAssignment(r.Context(), asgn, in.Rubrics)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "CREATE_FAILED", "Could not create assignment")
		return
	}
	httpx.JSON(w, http.StatusCreated, created, "Assignment created")
}

func (a *App) handleAdminUpdateAssignment(w http.ResponseWriter, r *http.Request) {
	ex, err := a.Store.GetAssignmentByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Assignment not found")
		return
	}
	var in struct {
		Title        *string  `json:"title"`
		Description  *string  `json:"description"`
		MaxMarks     *float64 `json:"max_marks"`
		PassingMarks *float64 `json:"passing_marks"`
		IsActive     *bool    `json:"is_active"`
		IsMandatory  *bool    `json:"is_mandatory"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid assignment update")
		return
	}
	if in.Title != nil {
		ex.Title = *in.Title
	}
	if in.Description != nil {
		ex.Description = *in.Description
	}
	if in.MaxMarks != nil && *in.MaxMarks > 0 {
		ex.MaxMarks = *in.MaxMarks
	}
	if in.PassingMarks != nil && *in.PassingMarks >= 0 && *in.PassingMarks <= ex.MaxMarks {
		ex.PassingMarks = *in.PassingMarks
	}
	if in.IsActive != nil {
		ex.IsActive = *in.IsActive
	}
	if in.IsMandatory != nil {
		ex.IsMandatory = *in.IsMandatory
	}
	updated, err := a.Store.UpdateAssignment(r.Context(), *ex)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "UPDATE_FAILED", "Could not update assignment")
		return
	}
	httpx.JSON(w, http.StatusOK, updated, "Assignment updated")
}

func (a *App) handleAdminListEvaluators(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListEvaluators(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load evaluators")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Evaluators loaded")
}

func (a *App) handleAdminCreateEvaluator(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in struct {
		Email       string `json:"email"`
		FullName    string `json:"full_name"`
		Phone       string `json:"phone"`
		Designation string `json:"designation"`
		Bio         string `json:"bio"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid evaluator payload")
		return
	}
	res, err := a.Auth.CreateEvaluatorInvite(r.Context(), u.ID, in.Email, in.FullName, in.Phone, in.Designation, in.Bio, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	data := map[string]any{
		"evaluator":  res.User,
		"email_sent": res.EmailSent,
	}
	if res.EmailError != "" {
		data["email_error"] = res.EmailError
	}
	if res.InvitationToken != "" {
		data["invitation_token"] = res.InvitationToken
	}
	if res.InviteURL != "" {
		data["invite_url"] = res.InviteURL
	}
	msg := "Evaluator account provisioned and invitation dispatched"
	if !res.EmailSent {
		msg = "Evaluator provisioned, but email dispatch encountered an error"
	}
	httpx.JSON(w, http.StatusCreated, data, msg)
}

func (a *App) handleAdminResendEvaluatorInvite(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	evalID := chi.URLParam(r, "id")
	res, err := a.Auth.ResendEvaluatorInvite(r.Context(), u.ID, evalID, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "RESEND_FAILED", err.Error())
		return
	}
	data := map[string]any{
		"evaluator":  res.User,
		"email_sent": res.EmailSent,
	}
	if res.EmailError != "" {
		data["email_error"] = res.EmailError
	}
	if res.InvitationToken != "" {
		data["invitation_token"] = res.InvitationToken
	}
	if res.InviteURL != "" {
		data["invite_url"] = res.InviteURL
	}
	msg := "Evaluator invitation re-dispatched"
	if !res.EmailSent {
		msg = "Invitation refreshed, but email dispatch encountered an error"
	}
	httpx.JSON(w, http.StatusOK, data, msg)
}

func (a *App) handleAdminAssignEvaluatorTrack(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	evalID := chi.URLParam(r, "id")
	var in struct {
		TrackID        string `json:"track_id"`
		CanEditContent bool   `json:"can_edit_content"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid assignment payload")
		return
	}
	evUser, err := a.Store.GetUserByID(r.Context(), evalID)
	if err != nil || evUser.Role != domain.RoleEvaluator {
		httpx.Error(w, http.StatusNotFound, "EVALUATOR_NOT_FOUND", "Evaluator account not found")
		return
	}
	te := domain.TrackEvaluator{
		ID: uuid.NewString(), TrackID: in.TrackID, EvaluatorID: evalID,
		CanEditContent: in.CanEditContent, AssignedBy: u.ID, AssignedAt: time.Now().UTC(),
	}
	if err := a.Store.AssignTrackEvaluator(r.Context(), te); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ASSIGN_FAILED", "Could not assign track")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "EVALUATOR_TRACK_ASSIGNED", "TRACK_EVALUATOR", te.ID, nil, map[string]any{
		"evaluator_id": evalID, "track_id": in.TrackID, "can_edit_content": in.CanEditContent,
	}, "Track assigned to evaluator", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, te, "Track assigned to evaluator")
}

func (a *App) handleAdminRevokeEvaluatorTrack(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	evalID := chi.URLParam(r, "id")
	trackID := chi.URLParam(r, "trackId")
	_ = a.Store.RevokeTrackEvaluator(r.Context(), trackID, evalID)
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "EVALUATOR_TRACK_REVOKED", "TRACK_EVALUATOR", trackID+":"+evalID, nil, nil, "Track assignment revoked", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, nil, "Evaluator track assignment removed")
}

func parsePageParams(r *http.Request) (limit, offset int, paged bool) {
	limit = 10
	offset = 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}
	limit, offset = database.ClampPage(limit, offset)
	paged = r.URL.Query().Get("paged") == "1"
	return limit, offset, paged
}

func (a *App) handleAdminListStudents(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	trackID := r.URL.Query().Get("track_id")
	limit, offset, paged := parsePageParams(r)
	list, total, err := a.Store.ListStudentsPaged(r.Context(), search, trackID, limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load students")
		return
	}
	if paged {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"items": list, "total": total, "limit": limit, "offset": offset,
		}, "Students loaded")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Students loaded")
}

func (a *App) handleAdminUpdateStudentStatus(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	targetID := chi.URLParam(r, "id")
	var in struct {
		Status domain.AccountStatus `json:"status"`
		Reason string               `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid status update")
		return
	}
	if err := a.Store.UpdateUserStatus(r.Context(), targetID, in.Status); err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "User not found")
		return
	}
	if in.Status != domain.AccountActive {
		_ = a.Store.RevokeAllUserSessions(r.Context(), targetID)
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "ACCOUNT_STATUS_CHANGED", "USER", targetID, nil, map[string]any{"status": in.Status}, in.Reason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, nil, "Account status updated")
}

func (a *App) handleAdminStudentProgress(w http.ResponseWriter, r *http.Request) {
	sum, err := a.Scoring.ComputeStudentTrackScore(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "trackId"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SCORE_ERROR", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, sum, "Student progress computed")
}

func (a *App) handleAdminListApplications(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListApplications(r.Context(), r.URL.Query().Get("track_id"), r.URL.Query().Get("status"))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to list applications")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Applications loaded")
}

func (a *App) handleAdminAcceptApplication(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	appID := chi.URLParam(r, "id")
	var in struct {
		AdminNotes      string `json:"admin_notes"`
		PaymentExempt   bool   `json:"payment_exempt"`
		ExemptionReason string `json:"exemption_reason"`
	}
	_ = httpx.DecodeJSON(r, &in)
	app, ol, err := a.Apps.Accept(r.Context(), u.ID, appID, in.AdminNotes, in.PaymentExempt, in.ExemptionReason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "ACCEPT_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"application": app, "offer_letter": ol}, "Application accepted and offer letter issued")
}

func (a *App) handleAdminRejectApplication(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	appID := chi.URLParam(r, "id")
	var in struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid rejection payload")
		return
	}
	app, err := a.Apps.Reject(r.Context(), u.ID, appID, in.Reason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "REJECT_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, app, "Application rejected")
}

func (a *App) handleAdminListSubmissions(w http.ResponseWriter, r *http.Request) {
	trackID := r.URL.Query().Get("track_id")
	limit, offset, paged := parsePageParams(r)
	subs, total, err := a.Store.ListSubmissionsPaged(r.Context(), trackID, limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load submissions")
		return
	}
	trackTitles := map[string]string{}
	out := make([]map[string]any, 0, len(subs))
	for _, sub := range subs {
		title, ok := trackTitles[sub.TrackID]
		if !ok {
			if tr, tErr := a.Store.GetTrackByID(r.Context(), sub.TrackID); tErr == nil {
				title = tr.Title
			}
			trackTitles[sub.TrackID] = title
		}
		eval, _ := a.Store.GetOfficialEvaluation(r.Context(), sub.AssignmentID, sub.StudentID)
		asgn, _ := a.Store.GetAssignmentByID(r.Context(), sub.AssignmentID)
		hist, _ := a.Store.ListEvaluationHistory(r.Context(), sub.AssignmentID, sub.StudentID)
		out = append(out, map[string]any{
			"track":      title,
			"submission": sub,
			"assignment": asgn,
			"evaluation": eval,
			"history":    hist,
		})
	}
	if paged {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"items": out, "total": total, "limit": limit, "offset": offset,
		}, "Submissions loaded")
		return
	}
	httpx.JSON(w, http.StatusOK, out, "Submissions loaded")
}

func (a *App) handleAdminOverrideEvaluation(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	evalID := chi.URLParam(r, "id")
	var in evaluations.OverrideInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid override payload")
		return
	}
	saved, err := a.Evals.AdminOverride(r.Context(), u.ID, evalID, in, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "OVERRIDE_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, saved, "Marks overridden and recorded in immutable audit history")
}

func (a *App) handleAdminListPayments(w http.ResponseWriter, r *http.Request) {
	limit, offset, paged := parsePageParams(r)
	if paged {
		list, total, err := a.Store.ListAllPaymentsPaged(r.Context(), limit, offset)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load payments")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{
			"items": list, "total": total, "limit": limit, "offset": offset,
		}, "Payments loaded")
		return
	}
	list, _, err := a.Store.ListAllPaymentsPaged(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load payments")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Payments loaded")
}

func (a *App) handleAdminListRefunds(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListRefundRequests(r.Context(), "")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load refund requests")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Refund requests loaded")
}

func (a *App) handleAdminReviewRefund(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	id := chi.URLParam(r, "id")
	var in struct {
		Approve bool   `json:"approve"`
		Reason  string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid refund review payload")
		return
	}
	rr, err := a.Payments.ReviewRefund(r.Context(), u.ID, id, in.Approve, in.Reason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "REFUND_REVIEW_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, rr, "Refund decision processed")
}

func (a *App) handleAdminListPaymentComplaints(w http.ResponseWriter, r *http.Request) {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	limit, offset, paged := parsePageParams(r)
	list, total, err := a.Store.ListPaymentComplaintsPaged(r.Context(), "", status, limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load payment complaints")
		return
	}
	if paged {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"items": list, "total": total, "limit": limit, "offset": offset,
		}, "Payment complaints loaded")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Payment complaints loaded")
}

func (a *App) handleAdminUpdatePaymentComplaint(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	id := chi.URLParam(r, "id")
	var in payments.UpdateComplaintInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid complaint update payload")
		return
	}
	updated, err := a.Payments.ResolveComplaint(r.Context(), u.ID, id, in, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "COMPLAINT_UPDATE_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, updated, "Payment complaint updated")
}

func (a *App) handleAdminListCertificates(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListAllCertificates(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load certificates")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Certificates loaded")
}

func (a *App) handleAdminGetCertConfig(w http.ResponseWriter, r *http.Request) {
	var tid *string
	if q := r.URL.Query().Get("track_id"); q != "" {
		tid = &q
	}
	cfg, err := a.Store.GetCertificateConfig(r.Context(), tid)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "CONFIG_ERROR", "Could not load certificate config")
		return
	}
	httpx.JSON(w, http.StatusOK, cfg, "Certificate configuration loaded")
}

func (a *App) handleAdminUpdateCertConfig(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var cfg domain.CertificateConfig
	if err := httpx.DecodeJSON(r, &cfg); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid configuration payload")
		return
	}
	if !(cfg.DiamondMin > cfg.GoldMin && cfg.GoldMin > cfg.SilverMin && cfg.SilverMin >= cfg.BronzeMin && cfg.BronzeMin >= 0) {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Thresholds must satisfy Diamond > Gold > Silver >= Bronze >= 0")
		return
	}
	cfg.UpdatedBy = u.ID
	saved, err := a.Store.UpsertCertificateConfig(r.Context(), cfg)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "UPDATE_FAILED", "Could not save thresholds")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "CERT_THRESHOLDS_UPDATED", "CERT_CONFIG", saved.ID, nil, map[string]any{
		"diamond": saved.DiamondMin, "gold": saved.GoldMin, "silver": saved.SilverMin, "bronze": saved.BronzeMin,
	}, "Achievement thresholds updated", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, saved, "Certificate thresholds updated")
}

func (a *App) handleAdminIssueCertificate(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var req certificates.IssueRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid certificate issuance payload")
		return
	}
	cert, err := a.Certs.Issue(r.Context(), u.ID, req, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "ISSUE_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, cert, "Certificate issued with unique CID and QR code")
}

func (a *App) handleAdminRevokeCertificate(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	certID := chi.URLParam(r, "id")
	var in struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid revocation payload")
		return
	}
	cert, err := a.Certs.Revoke(r.Context(), certID, u.ID, in.Reason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "REVOKE_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, cert, "Certificate revoked")
}

func (a *App) handleAdminCertificateDownload(w http.ResponseWriter, r *http.Request) {
	certID := chi.URLParam(r, "id")
	cert, err := a.Store.GetCertificateByID(r.Context(), certID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Certificate not found")
		return
	}
	data, err := certificates.RenderCertificatePDF(cert)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PDF_ERROR", "Could not render certificate PDF")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+cert.CID+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *App) handleAdminUpsertCMS(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in domain.CMSContent
	if err := httpx.DecodeJSON(r, &in); err != nil || strings.TrimSpace(in.SectionKey) == "" {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid CMS payload")
		return
	}
	saved, err := a.Store.UpsertCMSContent(r.Context(), in, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "CMS_FAILED", "Could not update content")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "CMS_UPDATED", "CMS", in.SectionKey, nil, nil, "Public CMS updated", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, saved, "Website content updated")
}

func (a *App) handleAdminUpsertPolicy(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in domain.PolicyVersion
	if err := httpx.DecodeJSON(r, &in); err != nil || in.PolicyType == "" || in.Version == "" || in.ContentMarkdown == "" {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "policy_type, version, and content_markdown are required")
		return
	}
	saved, err := a.Store.UpsertPolicyVersion(r.Context(), in, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "POLICY_FAILED", "Could not update policy version")
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "LEGAL_POLICY_UPDATED", "POLICY", in.PolicyType, nil, map[string]any{"version": in.Version}, "New policy version published", middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, saved, "Legal policy version published")
}

func (a *App) handleAdminListEnquiries(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListContactEnquiries(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load enquiries")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Enquiries loaded")
}

func (a *App) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset, paged := parsePageParams(r)
	logs, total, err := a.Store.ListAuditLogsPaged(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load audit logs")
		return
	}
	if paged {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"items": logs, "total": total, "limit": limit, "offset": offset,
		}, "Audit logs loaded")
		return
	}
	httpx.JSON(w, http.StatusOK, logs, "Audit logs loaded")
}

func (a *App) handleAdminListDataRequests(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListDataAccessRequests(r.Context(), "")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load data requests")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Data access requests loaded")
}

func (a *App) handleAdminUpdateDataRequest(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	id := chi.URLParam(r, "id")
	var in struct {
		Status     string `json:"status"`
		AdminNotes string `json:"admin_notes"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid update payload")
		return
	}
	updated, err := a.Store.UpdateDataAccessRequest(r.Context(), id, in.Status, in.AdminNotes, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	a.Audit.Record(r.Context(), u.ID, string(u.Role), "DATA_REQUEST_HANDLED", "DATA_REQUEST", id, nil, map[string]any{"status": in.Status}, in.AdminNotes, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	httpx.JSON(w, http.StatusOK, updated, "Data request updated")
}

func parseDateOr(val string, fallback time.Time) time.Time {
	if val == "" {
		return fallback
	}
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t
	}
	if t, err := time.Parse("2006-01-02", val); err == nil {
		return t
	}
	return fallback
}
