package legal

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

type Service struct {
	store database.Store
	audit *audit.Service
}

func NewService(store database.Store, auditSvc *audit.Service) *Service {
	return &Service{store: store, audit: auditSvc}
}

func (s *Service) SubmitDataRequest(ctx context.Context, userID, reqType, details, ip, reqID string) (*domain.DataAccessRequest, error) {
	reqType = strings.ToUpper(strings.TrimSpace(reqType))
	if reqType != "ACCESS" && reqType != "CORRECTION" && reqType != "DELETION" {
		return nil, errors.New("request_type must be ACCESS, CORRECTION, or DELETION")
	}
	if strings.TrimSpace(details) == "" {
		return nil, errors.New("details are required")
	}
	created, err := s.store.CreateDataAccessRequest(ctx, domain.DataAccessRequest{
		ID:          uuid.NewString(),
		UserID:      userID,
		RequestType: reqType,
		Details:     strings.TrimSpace(details),
		Status:      "OPEN",
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "USER", "DATA_ACCESS_REQUEST_CREATED", "DATA_REQUEST", created.ID, nil, map[string]any{"type": reqType}, details, ip, reqID)
	return created, nil
}
