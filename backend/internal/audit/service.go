package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

// Service records immutable security and operational audit events.
type Service struct {
	store database.Store
}

func NewService(store database.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Record(ctx context.Context, actorID, actorRole, action, entityType, entityID string, oldVals, newVals map[string]any, reason, ip, reqID string) {
	_ = s.store.AppendAuditLog(ctx, domain.AuditLog{
		ID:         uuid.NewString(),
		ActorID:    actorID,
		ActorRole:  actorRole,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		OldValues:  oldVals,
		NewValues:  newVals,
		Reason:     reason,
		IPAddress:  ip,
		RequestID:  reqID,
		CreatedAt:  time.Now().UTC(),
	})
}
