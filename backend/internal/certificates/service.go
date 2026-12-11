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

// RenderCertificatePDF builds an archival ivory A4 Portrait certificate inspired by classic engraved stationery:
// warm parchment canvas, filigree corner & center scrollwork, timeless serif typography, editorial citation,
// stylized vector signatory, centered QR verification code, and serial certification metadata.
func RenderCertificatePDF(cert *domain.Certificate) ([]byte, error) {
	qrBytes, err := qrcode.Encode(cert.VerificationURL, qrcode.Medium, 256)
	if err != nil {
		return nil, err
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	// Subtle warm ivory paper canvas (210 x 297 mm Portrait)
	pdf.SetFillColor(250, 248, 243)
	pdf.Rect(0, 0, 210, 297, "F")

	// Subtle layered wavy micro-watermark lines across backdrop (very light warm tint)
	pdf.SetDrawColor(242, 239, 231)
	pdf.SetLineWidth(0.25)
	for wy := 30.0; wy <= 265.0; wy += 18.0 {
		pdf.CurveBezierCubic(16, wy, 72, wy-5, 138, wy+5, 194, wy, "D")
	}

	// Hairline engraved outer frame with gaps for corner & top/bottom filigree
	pdf.SetDrawColor(172, 168, 159)
	pdf.SetLineWidth(0.35)
	// Top segments
	pdf.Line(30, 11, 95, 11)
	pdf.Line(115, 11, 180, 11)
	// Bottom segments
	pdf.Line(30, 286, 95, 286)
	pdf.Line(115, 286, 180, 286)
	// Side segments
	pdf.Line(11, 30, 11, 267)
	pdf.Line(199, 30, 199, 267)

	// Decorative vector filigree in all four corners & top/bottom centers
	drawCertCornerFiligree(pdf, 11, 11, 1, 1)
	drawCertCornerFiligree(pdf, 199, 11, -1, 1)
	drawCertCornerFiligree(pdf, 11, 286, 1, -1)
	drawCertCornerFiligree(pdf, 199, 286, -1, -1)
	drawCertCenterCrest(pdf, 105, 11, 1)
	drawCertCenterCrest(pdf, 105, 286, -1)

	// Top Brand Mark (delicate winged arch + wordmark centered)
	pdf.SetDrawColor(54, 52, 49)
	pdf.SetLineWidth(0.45)
	pdf.CurveBezierCubic(84, 34, 88, 25, 92, 26, 91, 36, "D")
	pdf.CurveBezierCubic(84, 28, 88, 29, 91, 31, 94, 28, "D")
	pdf.Circle(88.5, 29, 0.7, "F")

	pdf.SetTextColor(44, 42, 39)
	pdf.SetFont("Helvetica", "", 12)
	pdf.SetXY(96, 28)
	pdf.CellFormat(40, 7, "TyloSolution", "", 0, "L", false, 0, "")

	// Main Certificate Title (classic airy serif)
	pdf.SetTextColor(32, 31, 29)
	pdf.SetFont("Times", "", 27)
	pdf.SetXY(15, 49)
	pdf.CellFormat(180, 11, "Internship Completion", "", 1, "C", false, 0, "")
	pdf.SetFont("Times", "", 27)
	pdf.SetXY(15, 61)
	pdf.CellFormat(180, 11, "Certificate", "", 1, "C", false, 0, "")

	// Lead-in line
	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(78, 75, 70)
	pdf.SetXY(20, 82)
	pdf.CellFormat(170, 6, "Proudly presented to", "", 1, "C", false, 0, "")

	// Recipient Name + subtle dotted hairline
	pdf.SetFont("Times", "", 31)
	pdf.SetTextColor(28, 27, 25)
	pdf.SetXY(18, 96)
	pdf.CellFormat(174, 15, cert.StudentNameSnapshot, "", 1, "C", false, 0, "")
	drawDottedLine(pdf, 38, 114.5, 172, 114.5)

	// Editorial Citation Narrative (centered, balanced emphasis)
	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(58, 56, 52)
	pdf.SetXY(26, 125)
	pdf.MultiCell(158, 6.2,
		fmt.Sprintf("For successfully completing the %s structured internship in", strings.TrimSpace(cert.DurationSnapshot)),
		"", "C", false,
	)

	pdf.SetFont("Helvetica", "B", 13.5)
	pdf.SetTextColor(28, 27, 25)
	pdf.SetXY(22, 134)
	pdf.MultiCell(166, 6.8, cert.TrackTitleSnapshot+" at TyloSolution.", "", "C", false)

	pdf.SetFont("Helvetica", "", 10.5)
	pdf.SetTextColor(58, 56, 52)
	pdf.SetXY(26, 149)
	pdf.MultiCell(158, 6,
		fmt.Sprintf("During the programme, %s demonstrated strong execution, technical rigor, and verified competence across evaluated deliverables, graduating with %s standing (%.2f%%).",
			cert.StudentNameSnapshot, string(cert.AchievementLevel), cert.FinalPercentage),
		"", "C", false,
	)

	// Period / Credential Summary Line
	ist := time.FixedZone("IST", 5*3600+1800)
	issuedFmt := cert.IssuedAt.In(ist).Format("02 January 2006")
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetTextColor(36, 34, 31)
	pdf.SetXY(20, 178)
	pdf.CellFormat(170, 6, fmt.Sprintf("Duration: %s   |   Awarded: %s   |   Tier: %s", cert.DurationSnapshot, issuedFmt, string(cert.AchievementLevel)), "", 1, "C", false, 0, "")

	if cert.Status == domain.CertRevoked {
		pdf.SetFillColor(254, 242, 242)
		pdf.SetDrawColor(185, 28, 28)
		pdf.SetLineWidth(0.5)
		pdf.Rect(28, 192, 154, 11, "DF")
		pdf.SetFont("Helvetica", "B", 10.5)
		pdf.SetTextColor(185, 28, 28)
		pdf.SetXY(28, 194.5)
		pdf.CellFormat(154, 6, "NOTICE: THIS CREDENTIAL HAS BEEN REVOKED / INVALIDATED", "", 1, "C", false, 0, "")
	}

	// Bottom 3-Column Layout (Signatory Left · QR Center · Serial & Date Right)
	// Left Column: Stylized calligraphic signature + dotted hairline + signatory role
	pdf.SetDrawColor(36, 34, 31)
	pdf.SetLineWidth(0.55)
	pdf.CurveBezierCubic(32, 232, 37, 218, 40, 234, 44, 224, "D")
	pdf.CurveBezierCubic(44, 224, 47, 234, 52, 222, 57, 231, "D")
	pdf.CurveBezierCubic(57, 231, 61, 227, 65, 231, 70, 229, "D")

	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(32, 31, 29)
	pdf.SetXY(20, 236)
	pdf.CellFormat(56, 5.5, "Director of Programmes", "", 1, "C", false, 0, "")
	drawDottedLine(pdf, 22, 243, 74, 243)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(78, 75, 70)
	pdf.SetXY(20, 245.5)
	pdf.CellFormat(56, 5, "TyloSolution Internship Board", "", 1, "C", false, 0, "")

	// Center Column: Crisp Embedded Verification QR Code
	opt := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	pdf.RegisterImageOptionsReader("qr-"+cert.CID, opt, bytes.NewReader(qrBytes))
	pdf.ImageOptions("qr-"+cert.CID, 90, 219, 30, 30, false, opt, 0, "")
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetTextColor(105, 101, 95)
	pdf.SetXY(84, 250.5)
	pdf.CellFormat(42, 4, "Scan QR to verify", "", 0, "C", false, 0, "")

	// Right Column: Serial Number + dotted rule + Date of Certification
	pdf.SetFont("Helvetica", "B", 9.8)
	pdf.SetTextColor(32, 31, 29)
	pdf.SetXY(128, 236)
	pdf.CellFormat(62, 5.5, "Serial Number "+cert.CID, "", 1, "C", false, 0, "")
	drawDottedLine(pdf, 130, 243, 188, 243)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(78, 75, 70)
	pdf.SetXY(128, 245.5)
	pdf.CellFormat(62, 5, "Date of Certification "+cert.IssuedAt.In(ist).Format("02/01/2006"), "", 1, "C", false, 0, "")

	// Subtle verification URL caption at bottom
	pdf.SetFont("Helvetica", "", 7.2)
	pdf.SetTextColor(125, 121, 114)
	pdf.SetXY(18, 270)
	pdf.CellFormat(174, 4, "Verify authenticity: "+cert.VerificationURL, "", 0, "C", false, 0, "")

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawDottedLine(pdf *fpdf.Fpdf, x1, y1, x2, y2 float64) {
	pdf.SetDrawColor(178, 174, 165)
	pdf.SetLineWidth(0.35)
	pdf.SetDashPattern([]float64{0.5, 1.2}, 0)
	pdf.Line(x1, y1, x2, y2)
	pdf.SetDashPattern([]float64{}, 0)
}

func drawCertCornerFiligree(pdf *fpdf.Fpdf, cx, cy, sx, sy float64) {
	pdf.SetDrawColor(168, 164, 155)
	pdf.SetFillColor(168, 164, 155)
	pdf.SetLineWidth(0.45)

	// Corner scroll loops along horizontal & vertical frame arms
	pdf.CurveBezierCubic(cx, cy, cx+sx*8, cy+sy*1.5, cx+sx*14, cy+sy*6, cx+sx*19, cy+sy*2, "D")
	pdf.CurveBezierCubic(cx, cy, cx+sx*1.5, cy+sy*8, cx+sx*6, cy+sy*14, cx+sx*2, cy+sy*19, "D")
	pdf.CurveBezierCubic(cx+sx*2, cy+sy*2, cx+sx*8, cy+sy*5, cx+sx*5, cy+sy*8, cx+sx*11, cy+sy*11, "D")

	// Small decorative botanical buds at scroll tips
	pdf.Circle(cx+sx*11.5, cy+sy*11.5, 0.75, "F")
	pdf.Circle(cx+sx*17.5, cy+sy*3.5, 0.55, "F")
	pdf.Circle(cx+sx*3.5, cy+sy*17.5, 0.55, "F")

	// Fine secondary leaf arcs
	pdf.SetLineWidth(0.35)
	pdf.CurveBezierCubic(cx+sx*5, cy+sy*2, cx+sx*10, cy+sy*1, cx+sx*13, cy+sy*4, cx+sx*16, cy+sy*1, "D")
	pdf.CurveBezierCubic(cx+sx*2, cy+sy*5, cx+sx*1, cy+sy*10, cx+sx*4, cy+sy*13, cx+sx*1, cy+sy*16, "D")
}

func drawCertCenterCrest(pdf *fpdf.Fpdf, cx, cy, sy float64) {
	pdf.SetDrawColor(168, 164, 155)
	pdf.SetFillColor(168, 164, 155)
	pdf.SetLineWidth(0.4)
	pdf.CurveBezierCubic(cx-9, cy, cx-5, cy+sy*3, cx-2, cy-sy*2, cx, cy+sy*1.5, "D")
	pdf.CurveBezierCubic(cx+9, cy, cx+5, cy+sy*3, cx+2, cy-sy*2, cx, cy+sy*1.5, "D")
	pdf.Circle(cx, cy, 0.8, "F")
}
