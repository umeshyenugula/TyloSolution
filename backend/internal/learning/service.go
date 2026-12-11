package learning

import (
	"context"
	"errors"

	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

var (
	ErrNotEnrolled       = errors.New("student is not accepted in this internship track")
	ErrModuleLocked      = errors.New("module is locked until prerequisite module is completed")
)

type Service struct {
	store database.Store
}

func NewService(store database.Store) *Service {
	return &Service{store: store}
}

type ModuleWithProgress struct {
	Module   domain.CourseModule    `json:"module"`
	Progress *domain.ModuleProgress `json:"progress,omitempty"`
	Locked   bool                   `json:"locked"`
}

func (s *Service) EnsureStudentEnrolled(ctx context.Context, studentID, trackID string) error {
	app, err := s.store.GetStudentTrackApplication(ctx, studentID, trackID)
	if err != nil || app.Status != domain.AppAccepted {
		return ErrNotEnrolled
	}
	return nil
}

func (s *Service) ListStudentModules(ctx context.Context, studentID, trackID string) ([]ModuleWithProgress, error) {
	if err := s.EnsureStudentEnrolled(ctx, studentID, trackID); err != nil {
		return nil, err
	}
	mods, err := s.store.ListModulesByTrack(ctx, trackID, false)
	if err != nil {
		return nil, err
	}
	progs, err := s.store.ListModuleProgress(ctx, studentID, trackID)
	if err != nil {
		return nil, err
	}
	progMap := make(map[string]domain.ModuleProgress, len(progs))
	for _, p := range progs {
		progMap[p.ModuleID] = p
	}
	out := make([]ModuleWithProgress, 0, len(mods))
	for _, m := range mods {
		locked := false
		if m.PrerequisiteModuleID != nil && *m.PrerequisiteModuleID != "" {
			if pre, ok := progMap[*m.PrerequisiteModuleID]; !ok || pre.Status != domain.ModuleCompleted {
				locked = true
			}
		}
		var pPtr *domain.ModuleProgress
		if p, ok := progMap[m.ID]; ok {
			pCopy := p
			pPtr = &pCopy
		}
		out = append(out, ModuleWithProgress{Module: m, Progress: pPtr, Locked: locked})
	}
	return out, nil
}

func (s *Service) AccessModule(ctx context.Context, studentID, moduleID string) (*domain.CourseModule, *domain.ModuleProgress, error) {
	mod, err := s.store.GetModuleByID(ctx, moduleID)
	if err != nil {
		return nil, nil, err
	}
	if err := s.EnsureStudentEnrolled(ctx, studentID, mod.TrackID); err != nil {
		return nil, nil, err
	}
	if err := s.checkPrerequisite(ctx, studentID, mod); err != nil {
		return nil, nil, err
	}
	mp, err := s.store.RecordModuleAccess(ctx, studentID, moduleID)
	return mod, mp, err
}

func (s *Service) CompleteModule(ctx context.Context, studentID, moduleID string) (*domain.ModuleProgress, error) {
	mod, err := s.store.GetModuleByID(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	if err := s.EnsureStudentEnrolled(ctx, studentID, mod.TrackID); err != nil {
		return nil, err
	}
	if err := s.checkPrerequisite(ctx, studentID, mod); err != nil {
		return nil, err
	}
	return s.store.MarkModuleCompleted(ctx, studentID, moduleID, mod.Version)
}

func (s *Service) checkPrerequisite(ctx context.Context, studentID string, mod *domain.CourseModule) error {
	if mod.PrerequisiteModuleID == nil || *mod.PrerequisiteModuleID == "" {
		return nil
	}
	progs, err := s.store.ListModuleProgress(ctx, studentID, mod.TrackID)
	if err != nil {
		return err
	}
	for _, p := range progs {
		if p.ModuleID == *mod.PrerequisiteModuleID && p.Status == domain.ModuleCompleted {
			return nil
		}
	}
	return ErrModuleLocked
}
