package certificates

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"
	qrcode "github.com/skip2/go-qrcode"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/scoring"
	"github.com/tylosolution/platform/internal/storage"
)

var (
	ErrNotEligible        = errors.New("student is not eligible for certificate issuance")
	ErrReasonRequired     = errors.New("mandatory reason is required for this action")
	ErrAlreadyRevoked     = errors.New("certificate is already revoked")
)

// Service handles certificate CID generation, PDF+QR rendering, issuance, revocation, and reissuance.
type Service struct {
	store   database.Store
	cfg     *config.Config
	storage *storage.Adapter
	scoring *scoring.Service
	mail    email.Sender
	audit   *audit.Service
}

func NewService(store database.Store, cfg *config.Config, stor *storage.Adapter, scoreSvc *scoring.Service, mailSender email.Sender, auditSvc *audit.Service) *Service {
	return &Service{store: store, cfg: cfg, storage: stor, scoring: scoreSvc, mail: mailSender, audit: auditSvc}
}

func (s *Service) notifyStudent(ctx context.Context, studentID, subject string, tpl email.Template) {
	if s.mail == nil {
		return
	}
	u, err := s.store.GetUserByID(ctx, studentID)
	if err != nil || strings.TrimSpace(u.Email) == "" {
		return
	}
	if err := s.mail.SendTemplate(u.Email, subject, tpl); err != nil {
		slog.Default().Error("email_delivery_failed", "to", u.Email, "subject", subject, "error", err.Error())
	}
}

// GenerateCID generates a globally unique, non-sequential, cryptographically random CID: TYLO-YYYY-XXXXXXXX.
func GenerateCID(year int) (string, error) {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	var b strings.Builder
	for i := 0; i < 8; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return fmt.Sprintf("TYLO-%d-%s", year, b.String()), nil
}

type IssueRequest struct {
	StudentID     string `json:"student_id"`
	TrackID       string `json:"track_id"`
	EarlyOverride bool   `json:"early_override"`
	Reason        string `json:"reason"`
	SupersedeID   string `json:"supersede_id,omitempty"`
}

func (s *Service) Issue(ctx context.Context, adminID string, req IssueRequest, ip, reqID string) (*domain.Certificate, error) {
	app, err := s.store.GetStudentTrackApplication(ctx, req.StudentID, req.TrackID)
	if err != nil {
		return nil, fmt.Errorf("student application not found: %w", err)
	}
	if app.Status != domain.AppAccepted {
		return nil, fmt.Errorf("%w: application is not accepted", ErrNotEligible)
	}
	track, err := s.store.GetTrackByID(ctx, req.TrackID)
	if err != nil {
		return nil, err
	}
	profile, err := s.store.GetStudentProfile(ctx, req.StudentID)
	if err != nil {
		return nil, err
	}

	summary, err := s.scoring.ComputeStudentTrackScore(ctx, req.StudentID, req.TrackID)
	if err != nil {
		return nil, err
	}

	if !summary.CertificateEligible {
		if !req.EarlyOverride {
			return nil, fmt.Errorf("%w: %s", ErrNotEligible, strings.Join(summary.IneligibilityReasons, "; "))
		}
		if strings.TrimSpace(req.Reason) == "" {
			return nil, fmt.Errorf("%w: early issuance override requires a written reason", ErrReasonRequired)
		}
	}

	tier := summary.AchievementLevel
	if tier == domain.AchievementNotQualified && req.EarlyOverride {
		// Record explicit override tier as Bronze when early-issued before full grading
		tier = domain.AchievementBronze
	}

	now := time.Now().UTC()
	var cid string
	for attempt := 0; attempt < 5; attempt++ {
		candidate, err := GenerateCID(now.Year())
		if err != nil {
			return nil, err
		}
		if _, err := s.store.GetCertificateByCID(ctx, candidate); errors.Is(err, database.ErrNotFound) {
			cid = candidate
			break
		}
	}
	if cid == "" {
		return nil, errors.New("failed to allocate unique certificate ID")
	}

	verifyURL := fmt.Sprintf("%s/%s", s.cfg.PublicVerifyBaseURL, cid)
	version := 1
	if req.SupersedeID != "" {
		if oldCert, err := s.store.GetCertificateByID(ctx, req.SupersedeID); err == nil {
			version = oldCert.Version + 1
		}
	}

	cert := domain.Certificate{
		ID:                    uuid.NewString(),
		CID:                   cid,
		StudentID:             req.StudentID,
		TrackID:               req.TrackID,
		ApplicationID:         app.ID,
		StudentNameSnapshot:   profile.FullName,
		TrackTitleSnapshot:    track.Title,
		DurationSnapshot:      track.DurationLabel,
		FinalPercentage:       summary.FinalPercentage,
		AchievementLevel:      tier,
		Status:                domain.CertValid,
		IsEarlyOverride:       req.EarlyOverride && !summary.CertificateEligible,
		EarlyOverrideReason:   strings.TrimSpace(req.Reason),
		OutstandingConditions: summary.IneligibilityReasons,
		IssuedBy:              adminID,
		IssuedAt:              now,
		StorageKey:            fmt.Sprintf("dynamic://certificates/%s.pdf", cid),
		VerificationURL:       verifyURL,
		Version:               version,
	}

	// Verify PDF renders cleanly at issuance; served dynamically on download without relying on local disk persistence.
	if _, err := RenderCertificatePDF(&cert); err != nil {
		return nil, fmt.Errorf("render certificate pdf: %w", err)
	}

	issueReason := strings.TrimSpace(req.Reason)
	if issueReason == "" {
		issueReason = "Standard verified certificate issuance"
	}
	created, err := s.store.CreateCertificate(ctx, cert, issueReason)
	if err != nil {
		return nil, err
	}

	if req.SupersedeID != "" {
		_ = s.store.SupersedeCertificate(ctx, req.SupersedeID, created.ID)
	}

	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "CERTIFICATE_ISSUED", "CERTIFICATE", created.ID, nil, map[string]any{
		"cid":               created.CID,
		"student_id":        created.StudentID,
		"track_id":          created.TrackID,
		"achievement_level": created.AchievementLevel,
		"early_override":    created.IsEarlyOverride,
	}, issueReason, ip, reqID)

	s.notifyStudent(ctx, created.StudentID, "TyloSolution Certificate Issued — "+created.CID, email.Template{
		Category:    "Achievement Credential",
		Heading:     "Internship Certificate Issued",
		Greeting:    fmt.Sprintf("Congratulations %s,", created.StudentNameSnapshot),
		Intro:       "Your verified TyloSolution internship certificate has been issued and registered in our public QR verification portal.",
		Details: [][2]string{
			{"Certificate ID", created.CID},
			{"Internship Track", created.TrackTitleSnapshot},
			{"Achievement Level", string(created.AchievementLevel)},
			{"Final Score", fmt.Sprintf("%.2f%%", created.FinalPercentage)},
		},
		ActionLabel: "Verify Certificate Online",
		ActionURL:   created.VerificationURL,
		Note:        "You can download your signed PDF certificate from the Certificates section of your Student Portal.",
	})

	return created, nil
}

func (s *Service) Revoke(ctx context.Context, certID, adminID, reason, ip, reqID string) (*domain.Certificate, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	cert, err := s.store.GetCertificateByID(ctx, certID)
	if err != nil {
		return nil, err
	}
	if cert.Status == domain.CertRevoked {
		return nil, ErrAlreadyRevoked
	}
	revoked, err := s.store.RevokeCertificate(ctx, certID, adminID, reason)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "CERTIFICATE_REVOKED", "CERTIFICATE", certID,
		map[string]any{"status": cert.Status}, map[string]any{"status": domain.CertRevoked}, reason, ip, reqID)
	s.notifyStudent(ctx, cert.StudentID, "TyloSolution Certificate Revoked — "+cert.CID, email.Template{
		Category:    "Credential Governance",
		Heading:     "Certificate Status Updated to Revoked",
		Greeting:    fmt.Sprintf("Hello %s,", cert.StudentNameSnapshot),
		Intro:       "This is an official notice that the TyloSolution certificate referenced below has been revoked.",
		Details: [][2]string{
			{"Certificate ID", cert.CID},
			{"Internship Track", cert.TrackTitleSnapshot},
			{"Status", "REVOKED"},
			{"Reason", reason},
		},
		ActionLabel: "Check Verification Registry",
		ActionURL:   cert.VerificationURL,
	})
	return revoked, nil
}

// RenderCertificatePDF builds an official landscape PDF featuring Maroon (#762B42), White (#FFFFFF),
// minimal Gold (#C6A46A) accents, calligraphic display typography, and an embedded verification QR code.
func RenderCertificatePDF(cert *domain.Certificate) ([]byte, error) {
	qrBytes, err := qrcode.Encode(cert.VerificationURL, qrcode.Medium, 256)
	if err != nil {
		return nil, err
	}

	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	// White canvas (297 x 210 mm)
	pdf.SetFillColor(255, 255, 255)
	pdf.Rect(0, 0, 297, 210, "F")

	// Outer Maroon border (#762B42 -> RGB 118, 43, 66)
	pdf.SetDrawColor(118, 43, 66)
	pdf.SetLineWidth(2.4)
	pdf.Rect(10, 10, 277, 190, "D")

	// Inner Gold hairline accent (#C6A46A -> RGB 198, 164, 106)
	pdf.SetDrawColor(198, 164, 106)
	pdf.SetLineWidth(0.7)
	pdf.Rect(14, 14, 269, 182, "D")

	// Header maroon seal bar
	pdf.SetFillColor(118, 43, 66)
	pdf.Rect(14, 14, 269, 22, "F")

	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Times", "B", 16)
	pdf.SetXY(22, 19)
	pdf.CellFormat(160, 10, "TYLOSOLUTION", "", 0, "L", false, 0, "")

	pdf.SetTextColor(198, 164, 106)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(180, 20)
	pdf.CellFormat(95, 8, "OFFICIAL INTERNSHIP ACHIEVEMENT CREDENTIAL", "", 0, "R", false, 0, "")

	// Certificate Title
	pdf.SetTextColor(25, 25, 25)
	pdf.SetFont("Times", "B", 28)
	pdf.SetXY(20, 48)
	pdf.CellFormat(257, 12, "CERTIFICATE OF ACHIEVEMENT", "", 1, "C", false, 0, "")

	pdf.SetDrawColor(198, 164, 106)
	pdf.SetLineWidth(0.5)
	pdf.Line(95, 62, 202, 62)

	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(80, 80, 80)
	pdf.SetXY(20, 68)
	pdf.CellFormat(257, 7, "THIS CREDENTIAL IS PROUDLY AWARDED TO", "", 1, "C", false, 0, "")

	// Recipient Name (Calligraphic serif style in Maroon; paired with Bonheur Royale on web)
	pdf.SetFont("Times", "BI", 32)
	pdf.SetTextColor(118, 43, 66)
	pdf.SetXY(20, 79)
	pdf.CellFormat(257, 14, cert.StudentNameSnapshot, "", 1, "C", false, 0, "")

	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(60, 60, 60)
	pdf.SetXY(25, 98)
	pdf.CellFormat(247, 7, "for successfully completing the structured industry internship programme in", "", 1, "C", false, 0, "")

	// Track Title
	pdf.SetFont("Times", "BI", 22)
	pdf.SetTextColor(25, 25, 25)
	pdf.SetXY(20, 108)
	pdf.CellFormat(257, 11, cert.TrackTitleSnapshot, "", 1, "C", false, 0, "")

	// Achievement tier badge
	pdf.SetFillColor(247, 246, 245)
	pdf.SetDrawColor(198, 164, 106)
	pdf.Rect(83, 125, 131, 16, "DF")
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetTextColor(118, 43, 66)
	pdf.SetXY(83, 128)
	pdf.CellFormat(131, 10, fmt.Sprintf("ACHIEVEMENT TIER: %s   |   DURATION: %s", cert.AchievementLevel, strings.ToUpper(cert.DurationSnapshot)), "", 1, "C", false, 0, "")

	if cert.Status == domain.CertRevoked {
		pdf.SetFont("Helvetica", "B", 16)
		pdf.SetTextColor(185, 28, 28)
		pdf.SetXY(20, 145)
		pdf.CellFormat(257, 8, "STATUS: REVOKED / INVALIDATED", "", 1, "C", false, 0, "")
	}

	// Footer metadata, QR code & signatory
	pdf.SetTextColor(25, 25, 25)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(24, 158)
	pdf.CellFormat(90, 5, "CERTIFICATE ID: "+cert.CID, "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(24, 164)
	pdf.CellFormat(90, 5, "ISSUE DATE: "+cert.IssuedAt.In(time.FixedZone("IST", 5*3600+1800)).Format("02 Jan 2006"), "", 1, "L", false, 0, "")
	pdf.SetXY(24, 170)
	pdf.CellFormat(120, 5, "VERIFY AT: "+cert.VerificationURL, "", 1, "L", false, 0, "")

	// Embed QR code
	opt := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	pdf.RegisterImageOptionsReader("qr-"+cert.CID, opt, bytes.NewReader(qrBytes))
	pdf.ImageOptions("qr-"+cert.CID, 135, 154, 28, 28, false, opt, 0, "")

	// Authorized signatory
	pdf.SetDrawColor(25, 25, 25)
	pdf.SetLineWidth(0.4)
	pdf.Line(205, 172, 272, 172)
	pdf.SetFont("Times", "B", 11)
	pdf.SetXY(205, 173)
	pdf.CellFormat(67, 5, "Director of Programmes", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(90, 90, 90)
	pdf.SetXY(205, 178)
	pdf.CellFormat(67, 4, "TyloSolution Authorized Signatory", "", 1, "C", false, 0, "")

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
