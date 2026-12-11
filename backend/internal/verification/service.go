package verification

import (
	"context"
	"strings"

	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

// Service exposes unauthenticated, privacy-safe public certificate verification.
type Service struct {
	store database.Store
}

func NewService(store database.Store) *Service {
	return &Service{store: store}
}

// VerifyCID looks up a certificate by CID and returns ONLY approved public fields.
// Private fields (email, phone, marks, submissions, payments) are NEVER returned.
func (s *Service) VerifyCID(ctx context.Context, rawCID, ip, ua string) (*domain.PublicCertificateView, error) {
	cid := strings.ToUpper(strings.TrimSpace(rawCID))
	if cid == "" {
		return &domain.PublicCertificateView{
			CID:             cid,
			Status:          domain.CertNotFound,
			Issuer:          "TyloSolution",
			VerificationRef: "NOT_FOUND",
		}, nil
	}

	cert, err := s.store.GetCertificateByCID(ctx, cid)
	if err != nil {
		_ = s.store.LogCertificateVerification(ctx, cid, nil, domain.CertNotFound, ip, ua)
		return &domain.PublicCertificateView{
			CID:             cid,
			Status:          domain.CertNotFound,
			Issuer:          "TyloSolution",
			VerificationRef: "VER-NOT-FOUND",
		}, nil
	}

	_ = s.store.LogCertificateVerification(ctx, cid, &cert.ID, cert.Status, ip, ua)

	view := &domain.PublicCertificateView{
		CID:              cert.CID,
		Status:           cert.Status,
		StudentName:      cert.StudentNameSnapshot,
		TrackTitle:       cert.TrackTitleSnapshot,
		Duration:         cert.DurationSnapshot,
		AchievementLevel: cert.AchievementLevel,
		IssueDate:        &cert.IssuedAt,
		Issuer:           "TyloSolution",
		VerificationRef:  "VER-" + cert.CID,
	}

	if cert.Status == domain.CertRevoked {
		reason, revokedAt, _ := s.store.GetLatestRevocation(ctx, cert.ID)
		view.RevocationReason = reason
		view.RevokedAt = revokedAt
	}

	return view, nil
}
