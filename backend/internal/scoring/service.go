package scoring

import (
	"context"
	"math"

	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

// Service provides the centralized, reproducible scoring and certificate eligibility engine.
type Service struct {
	store database.Store
}

func NewService(store database.Store) *Service {
	return &Service{store: store}
}

// ComputeStudentTrackScore aggregates official evaluations and module completions from database records.
func (s *Service) ComputeStudentTrackScore(ctx context.Context, studentID, trackID string) (*domain.ScoreSummary, error) {
	modules, err := s.store.ListModulesByTrack(ctx, trackID, false)
	if err != nil {
		return nil, err
	}
	progressList, err := s.store.ListModuleProgress(ctx, studentID, trackID)
	if err != nil {
		return nil, err
	}
	progMap := make(map[string]domain.ModuleProgress, len(progressList))
	for _, mp := range progressList {
		progMap[mp.ModuleID] = mp
	}

	var totalMods, completedMods, mandModsTotal, mandModsCompleted int
	for _, mod := range modules {
		totalMods++
		if mod.IsRequired {
			mandModsTotal++
		}
		if mp, ok := progMap[mod.ID]; ok && mp.Status == domain.ModuleCompleted {
			completedMods++
			if mod.IsRequired {
				mandModsCompleted++
			}
		}
	}

	assignments, err := s.store.ListAssignmentsByTrack(ctx, trackID, false)
	if err != nil {
		return nil, err
	}

	var totalAssign, subAssign, evalAssign, mandAssignTotal, mandEvaluated int
	var earnedMarks, maxMarks float64

	for _, a := range assignments {
		totalAssign++
		if a.IsMandatory {
			mandAssignTotal++
		}
		subs, _ := s.store.ListStudentSubmissions(ctx, studentID, a.ID)
		if len(subs) > 0 {
			subAssign++
		}
		eval, err := s.store.GetOfficialEvaluation(ctx, a.ID, studentID)
		if err == nil && eval != nil {
			// Pending or resubmission-required evaluations do not count until evaluated/approved
			if eval.Status == domain.SubEvaluated || eval.Status == domain.SubApproved {
				evalAssign++
				if a.IsMandatory {
					mandEvaluated++
				}
				earnedMarks += eval.MarksAwarded
				maxMarks += a.MaxMarks
			}
		} else if a.IsMandatory {
			// Mandatory assignment without official evaluation still counts toward denominator once evaluated;
			// while pending, eligibility check blocks normal certificate issuance.
		}
	}

	var pct float64
	if maxMarks > 0 {
		pct = math.Round(((earnedMarks/maxMarks)*100)*100) / 100
	}

	cfg, err := s.store.GetCertificateConfig(ctx, &trackID)
	if err != nil {
		return nil, err
	}

	tier := DetermineAchievement(pct, cfg)

	var reasons []string
	app, err := s.store.GetStudentTrackApplication(ctx, studentID, trackID)
	if err != nil || app.Status != domain.AppAccepted {
		reasons = append(reasons, "Application must be accepted by administrator")
	} else {
		track, tErr := s.store.GetTrackByID(ctx, trackID)
		if tErr == nil && track.EnrollmentPricePaise > 0 && !app.PaymentExempt {
			// Verify captured payment exists
			payments, _ := s.store.ListStudentPayments(ctx, studentID)
			paid := false
			for _, pd := range payments {
				if pd.Order.ApplicationID == app.ID && pd.Order.Status == domain.PayCaptured {
					paid = true
					break
				}
			}
			if !paid {
				reasons = append(reasons, "Required enrollment payment is not captured")
			}
		}
	}

	if cfg.RequireAllMandatoryModules && mandModsCompleted < mandModsTotal {
		reasons = append(reasons, "All mandatory course modules must be completed")
	}
	if cfg.RequireAllMandatoryAssignments && mandEvaluated < mandAssignTotal {
		reasons = append(reasons, "All mandatory assignments must be submitted and officially evaluated")
	}
	if pct < cfg.MinPassingPercentage {
		reasons = append(reasons, "Final percentage is below the minimum passing threshold")
	}
	if tier == domain.AchievementNotQualified {
		reasons = append(reasons, "Score does not meet minimum Bronze achievement tier")
	}

	return &domain.ScoreSummary{
		TrackID:                   trackID,
		StudentID:                 studentID,
		TotalModules:              totalMods,
		CompletedModules:          completedMods,
		MandatoryModulesTotal:     mandModsTotal,
		MandatoryModulesCompleted: mandModsCompleted,
		TotalAssignments:          totalAssign,
		SubmittedAssignments:      subAssign,
		EvaluatedAssignments:      evalAssign,
		MandatoryAssignmentsTotal: mandAssignTotal,
		MandatoryEvaluated:        mandEvaluated,
		EarnedMarks:               math.Round(earnedMarks*100) / 100,
		MaxMarks:                  math.Round(maxMarks*100) / 100,
		FinalPercentage:           pct,
		AchievementLevel:          tier,
		CertificateEligible:       len(reasons) == 0,
		IneligibilityReasons:      reasons,
	}, nil
}

// DetermineAchievement maps a rounded percentage onto administrator-configured thresholds.
func DetermineAchievement(pct float64, cfg *domain.CertificateConfig) domain.AchievementLevel {
	switch {
	case pct >= cfg.DiamondMin:
		return domain.AchievementDiamond
	case pct >= cfg.GoldMin:
		return domain.AchievementGold
	case pct >= cfg.SilverMin:
		return domain.AchievementSilver
	case pct >= cfg.BronzeMin:
		return domain.AchievementBronze
	default:
		return domain.AchievementNotQualified
	}
}
