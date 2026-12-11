package assignments

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/storage"
)

var (
	ErrNotEnrolled           = errors.New("student is not accepted in this track")
	ErrResubmissionForbidden = errors.New("resubmission is not permitted for this assignment")
	ErrSubmissionEmpty       = errors.New("submission requires description, URL, or uploaded file")
)

type Service struct {
	store   database.Store
	storage *storage.Adapter
	audit   *audit.Service
}

func NewService(store database.Store, stor *storage.Adapter, auditSvc *audit.Service) *Service {
	return &Service{store: store, storage: stor, audit: auditSvc}
}

type UploadedFile struct {
	Filename string
	Data     []byte
}

func (s *Service) Submit(ctx context.Context, studentID, assignmentID, description, submissionURL string, files []UploadedFile, ip, reqID string) (*domain.AssignmentSubmission, error) {
	a, err := s.store.GetAssignmentByID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	app, err := s.store.GetStudentTrackApplication(ctx, studentID, a.TrackID)
	if err != nil || app.Status != domain.AppAccepted {
		return nil, ErrNotEnrolled
	}
	existing, _ := s.store.ListStudentSubmissions(ctx, studentID, assignmentID)
	if len(existing) > 0 && !a.AllowResubmission {
		return nil, ErrResubmissionForbidden
	}
	if strings.TrimSpace(description) == "" && strings.TrimSpace(submissionURL) == "" && len(files) == 0 {
		return nil, ErrSubmissionEmpty
	}

	subID := uuid.NewString()
	var savedFiles []domain.SubmissionFile
	for _, f := range files {
		key, mime, sum, err := s.storage.ValidateAndPut("submissions", f.Filename, f.Data, a.AllowedFileTypes, a.MaxFileSizeBytes)
		if err != nil {
			return nil, err
		}
		_ = s.store.SaveFileMetadata(ctx, key, studentID, "submission", f.Filename, mime, int64(len(f.Data)), sum, true)
		savedFiles = append(savedFiles, domain.SubmissionFile{
			ID:               uuid.NewString(),
			SubmissionID:     subID,
			OriginalFilename: f.Filename,
			StorageKey:       key,
			MimeType:         mime,
			FileSizeBytes:    int64(len(f.Data)),
			SHA256Checksum:   sum,
			UploadedAt:       time.Now().UTC(),
		})
	}

	now := time.Now().UTC()
	sub := domain.AssignmentSubmission{
		ID:            subID,
		AssignmentID:  assignmentID,
		StudentID:     studentID,
		Description:   strings.TrimSpace(description),
		SubmissionURL: strings.TrimSpace(submissionURL),
		Status:        domain.SubSubmitted,
		IsLatest:      true,
		SubmittedAt:   now,
		CreatedAt:     now,
	}
	created, err := s.store.CreateSubmission(ctx, sub, savedFiles)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, studentID, string(domain.RoleStudent), "ASSIGNMENT_SUBMITTED", "SUBMISSION", created.ID, nil, map[string]any{
		"assignment_id": assignmentID, "version": created.Version,
	}, "Assignment submitted", ip, reqID)
	return created, nil
}
