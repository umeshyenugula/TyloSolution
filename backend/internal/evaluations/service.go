package evaluations

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

var (
	ErrTrackUnauthorized = errors.New("evaluator is not assigned to this internship track")
	ErrMarksOutOfRange   = errors.New("marks must be between 0 and assignment maximum marks")
	ErrRubricIncomplete  = errors.New("all mandatory rubric criteria must be scored")
	ErrReasonRequired    = errors.New("mandatory override reason is required")
)

type Service struct {
	store database.Store
	audit *audit.Service
}

func NewService(store database.Store, auditSvc *audit.Service) *Service {
	return &Service{store: store, audit: auditSvc}
}

type EvaluateInput struct {
	MarksAwarded float64                   `json:"marks_awarded"`
	Feedback     string                    `json:"feedback"`
	Status       domain.SubmissionStatus   `json:"status"` // EVALUATED | RESUBMISSION_REQUIRED | APPROVED
	RubricScores []domain.RubricScoreInput `json:"rubric_scores"`
}

func (s *Service) Evaluate(ctx context.Context, actorID string, actorRole domain.Role, submissionID string, in EvaluateInput, ip, reqID string) (*domain.AssignmentEvaluation, error) {
	sub, err := s.store.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	assignment, err := s.store.GetAssignmentByID(ctx, sub.AssignmentID)
	if err != nil {
		return nil, err
	}

	if actorRole == domain.RoleEvaluator {
		assigned, _, err := s.store.GetEvaluatorTrackPermission(ctx, actorID, assignment.TrackID)
		if err != nil || !assigned {
			return nil, ErrTrackUnauthorized
		}
	} else if actorRole != domain.RoleAdmin {
		return nil, errors.New("forbidden")
	}

	if in.MarksAwarded < 0 || in.MarksAwarded > assignment.MaxMarks {
		return nil, fmt.Errorf("%w (max %.2f)", ErrMarksOutOfRange, assignment.MaxMarks)
	}
	if strings.TrimSpace(in.Feedback) == "" {
		return nil, errors.New("written feedback is required")
	}

	// Validate mandatory rubric criteria
	if len(assignment.Rubrics) > 0 {
		scored := make(map[string]bool, len(in.RubricScores))
		for _, rs := range in.RubricScores {
			scored[strings.ToLower(strings.TrimSpace(rs.Criterion))] = true
		}
		for _, r := range assignment.Rubrics {
			if r.IsMandatory && !scored[strings.ToLower(strings.TrimSpace(r.Criterion))] {
				return nil, fmt.Errorf("%w: %s", ErrRubricIncomplete, r.Criterion)
			}
		}
	}

	status := in.Status
	if status != domain.SubEvaluated && status != domain.SubResubmissionRequired && status != domain.SubApproved {
		status = domain.SubEvaluated
	}

	var prevMarks *float64
	actionType := "INITIAL_EVALUATION"
	if prev, err := s.store.GetOfficialEvaluation(ctx, assignment.ID, sub.StudentID); err == nil && prev != nil {
		pm := prev.MarksAwarded
		prevMarks = &pm
		actionType = "RE_EVALUATION"
	}

	now := time.Now().UTC()
	eval := domain.AssignmentEvaluation{
		ID:               uuid.NewString(),
		SubmissionID:     sub.ID,
		AssignmentID:     assignment.ID,
		StudentID:        sub.StudentID,
		EvaluatorID:      actorID,
		MarksAwarded:     in.MarksAwarded,
		MaxMarksSnapshot: assignment.MaxMarks,
		Feedback:         strings.TrimSpace(in.Feedback),
		RubricScores:     in.RubricScores,
		Status:           status,
		IsOfficial:       true,
		EvaluatedAt:      now,
	}
	hist := domain.EvaluationHistory{
		ID:           uuid.NewString(),
		EvaluationID: eval.ID,
		SubmissionID: sub.ID,
		AssignmentID: assignment.ID,
		StudentID:    sub.StudentID,
		ActorID:      actorID,
		ActorRole:    actorRole,
		PreviousMarks: prevMarks,
		NewMarks:     in.MarksAwarded,
		Feedback:     eval.Feedback,
		ActionType:   actionType,
		Reason:       "Evaluator assessment",
		CreatedAt:    now,
	}
	saved, err := s.store.SaveEvaluation(ctx, eval, hist)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorID, string(actorRole), "SUBMISSION_EVALUATED", "EVALUATION", saved.ID, nil, map[string]any{
		"marks": saved.MarksAwarded, "status": saved.Status,
	}, "Assignment evaluated", ip, reqID)
	return saved, nil
}

type OverrideInput struct {
	NewMarks float64 `json:"new_marks"`
	Feedback string  `json:"feedback"`
	Reason   string  `json:"reason"`
}

// AdminOverride alters marks with mandatory audit history and preserves prior records.
func (s *Service) AdminOverride(ctx context.Context, adminID, evalID string, in OverrideInput, ip, reqID string) (*domain.AssignmentEvaluation, error) {
	if strings.TrimSpace(in.Reason) == "" {
		return nil, ErrReasonRequired
	}
	orig, err := s.store.GetEvaluationByID(ctx, evalID)
	if err != nil {
		return nil, err
	}
	assignment, err := s.store.GetAssignmentByID(ctx, orig.AssignmentID)
	if err != nil {
		return nil, err
	}
	if in.NewMarks < 0 || in.NewMarks > assignment.MaxMarks {
		return nil, fmt.Errorf("%w (max %.2f)", ErrMarksOutOfRange, assignment.MaxMarks)
	}

	fb := strings.TrimSpace(in.Feedback)
	if fb == "" {
		fb = orig.Feedback
	}
	prev := orig.MarksAwarded
	now := time.Now().UTC()
	eval := domain.AssignmentEvaluation{
		ID:               uuid.NewString(),
		SubmissionID:     orig.SubmissionID,
		AssignmentID:     orig.AssignmentID,
		StudentID:        orig.StudentID,
		EvaluatorID:      adminID,
		MarksAwarded:     in.NewMarks,
		MaxMarksSnapshot: assignment.MaxMarks,
		Feedback:         fb,
		RubricScores:     orig.RubricScores,
		Status:           domain.SubApproved,
		IsOfficial:       true,
		IsOverride:       true,
		OverrideReason:   strings.TrimSpace(in.Reason),
		EvaluatedAt:      now,
	}
	hist := domain.EvaluationHistory{
		ID:            uuid.NewString(),
		EvaluationID:  eval.ID,
		SubmissionID:  orig.SubmissionID,
		AssignmentID:  orig.AssignmentID,
		StudentID:     orig.StudentID,
		ActorID:       adminID,
		ActorRole:     domain.RoleAdmin,
		PreviousMarks: &prev,
		NewMarks:      in.NewMarks,
		Feedback:      fb,
		ActionType:    "ADMIN_OVERRIDE",
		Reason:        strings.TrimSpace(in.Reason),
		CreatedAt:     now,
	}
	saved, err := s.store.SaveEvaluation(ctx, eval, hist)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "MARKS_OVERRIDDEN", "EVALUATION", saved.ID,
		map[string]any{"marks": prev}, map[string]any{"marks": in.NewMarks}, in.Reason, ip, reqID)
	return saved, nil
}
