package applications

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/storage"
)

var (
	ErrDuplicateApplication = errors.New("you already have an active application for this internship track")
	ErrTrackNotOpen         = errors.New("this internship track is not open for applications")
	ErrEligibilityRequired  = errors.New("you must confirm track eligibility and accept terms")
	ErrPaymentRequired      = errors.New("enrollment payment must be captured or exempted before acceptance")
)

type Service struct {
	store   database.Store
	cfg     *config.Config
	storage *storage.Adapter
	mail    email.Sender
	audit   *audit.Service
}

func NewService(store database.Store, cfg *config.Config, stor *storage.Adapter, mailSender email.Sender, auditSvc *audit.Service) *Service {
	return &Service{store: store, cfg: cfg, storage: stor, mail: mailSender, audit: auditSvc}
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

type ApplyInput struct {
	EligibilityConfirmed bool   `json:"eligibility_confirmed"`
	AcceptTerms          bool   `json:"accept_terms"`
	StatementOfPurpose   string `json:"statement_of_purpose"`
}

func (s *Service) Apply(ctx context.Context, studentID, trackID string, in ApplyInput, ip, ua, reqID string) (*domain.TrackApplication, error) {
	if !in.EligibilityConfirmed || !in.AcceptTerms {
		return nil, ErrEligibilityRequired
	}
	track, err := s.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return nil, err
	}
	if track.Status != domain.TrackPublished {
		return nil, ErrTrackNotOpen
	}

	// Record application consent
	policies, _ := s.store.ListActivePolicies(ctx)
	for _, pv := range policies {
		if pv.PolicyType == "TERMS" || pv.PolicyType == "PRIVACY_POLICY" {
			_ = s.store.RecordConsent(ctx, domain.UserConsent{
				ID: uuid.NewString(), UserID: studentID, PolicyType: pv.PolicyType, PolicyVersion: pv.Version,
				Purpose: "INTERNSHIP_APPLICATION:" + trackID, IPAddress: ip, UserAgent: ua, AcceptedAt: time.Now().UTC(),
			})
		}
	}

	initialStatus := domain.AppSubmitted
	if track.EnrollmentPricePaise > 0 && track.PaymentPolicy == domain.PolicyPaymentBeforeReview {
		initialStatus = domain.AppPaymentPending
	}
	now := time.Now().UTC()
	app := domain.TrackApplication{
		ID:                   uuid.NewString(),
		TrackID:              trackID,
		StudentID:            studentID,
		Status:               initialStatus,
		EligibilityConfirmed: true,
		StatementOfPurpose:   strings.TrimSpace(in.StatementOfPurpose),
		SubmittedAt:          now,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	created, err := s.store.CreateApplication(ctx, app)
	if err != nil {
		if errors.Is(err, database.ErrDuplicateApp) {
			return nil, ErrDuplicateApplication
		}
		return nil, err
	}
	s.audit.Record(ctx, studentID, string(domain.RoleStudent), "APPLICATION_SUBMITTED", "APPLICATION", created.ID, nil, map[string]any{"track_id": trackID, "status": created.Status}, "Student applied to track", ip, reqID)
	appURL := ""
	if s.cfg != nil {
		appURL = strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/applications"
	}
	s.notifyStudent(ctx, studentID, "TyloSolution Application Received — "+track.Title, email.Template{
		Category:    "Admissions",
		Heading:     "Internship Application Submitted",
		Greeting:    "Hello,",
		Intro:       "Your internship track application has been recorded cleanly in our admissions system.",
		Details:     [][2]string{{"Internship Track", track.Title}, {"Duration", track.DurationLabel}, {"Status", string(created.Status)}},
		ActionLabel: "View My Applications",
		ActionURL:   appURL,
		Note:        "Payment (where required) and administrative admission review operate as separate milestones.",
	})
	return created, nil
}

func (s *Service) Accept(ctx context.Context, adminID, appID, adminNotes string, paymentExempt bool, exemptionReason, ip, reqID string) (*domain.TrackApplication, *domain.OfferLetter, error) {
	app, err := s.store.GetApplicationByID(ctx, appID)
	if err != nil {
		return nil, nil, err
	}
	track, err := s.store.GetTrackByID(ctx, app.TrackID)
	if err != nil {
		return nil, nil, err
	}

	if track.EnrollmentPricePaise > 0 && !paymentExempt && !app.PaymentExempt && track.PaymentPolicy == domain.PolicyPaymentBeforeReview {
		payments, _ := s.store.ListStudentPayments(ctx, app.StudentID)
		paid := false
		for _, pd := range payments {
			if pd.Order.ApplicationID == app.ID && pd.Order.Status == domain.PayCaptured {
				paid = true
				break
			}
		}
		if !paid {
			return nil, nil, ErrPaymentRequired
		}
	}

	updated, err := s.store.UpdateApplicationStatus(ctx, appID, domain.AppAccepted, adminID, "Application accepted by administrator", adminNotes, &paymentExempt, exemptionReason)
	if err != nil {
		return nil, nil, err
	}

	profile, _ := s.store.GetStudentProfile(ctx, app.StudentID)
	studentName := updated.StudentName
	if profile != nil {
		studentName = profile.FullName
	}

	// Record dynamic offer letter metadata (rendered dynamically on-demand on download)
	offerRef := fmt.Sprintf("TYLO-OFR-%d-%s", time.Now().UTC().Year(), strings.ToUpper(uuid.NewString()[:8]))
	storageKey := fmt.Sprintf("dynamic://offers/%s.pdf", offerRef)
	if _, err := RenderOfferLetterPDF(offerRef, studentName, track, time.Now().UTC()); err != nil {
		return updated, nil, err
	}

	ol, err := s.store.CreateOfferLetter(ctx, domain.OfferLetter{
		ID:             uuid.NewString(),
		ApplicationID:  app.ID,
		StudentID:      app.StudentID,
		TrackID:        track.ID,
		OfferReference: offerRef,
		Version:        1,
		StorageKey:     storageKey,
		IssuedBy:       adminID,
		IssuedAt:       time.Now().UTC(),
		TermsSnapshot:  "Standard TyloSolution Internship Terms v1.0",
	})

	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "APPLICATION_ACCEPTED", "APPLICATION", appID,
		map[string]any{"status": app.Status}, map[string]any{"status": domain.AppAccepted, "offer_reference": offerRef}, adminNotes, ip, reqID)

	portalURL := ""
	if s.cfg != nil {
		portalURL = strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/internships"
	}
	s.notifyStudent(ctx, app.StudentID, "Internship Offer Letter Issued — "+track.Title, email.Template{
		Category:    "Admissions Decision",
		Heading:     "Congratulations — Application Accepted",
		Greeting:    fmt.Sprintf("Dear %s,", studentName),
		Intro:       "Your internship application has been approved by the TyloSolution Admissions Committee. Your official Offer Letter PDF is now available in your Student Portal.",
		Details: [][2]string{
			{"Offer Reference", offerRef},
			{"Internship Track", track.Title},
			{"Duration", track.DurationLabel},
			{"Status", "ACCEPTED"},
		},
		ActionLabel: "Open Internship & Offer Letter",
		ActionURL:   portalURL,
		Note:        "Learning modules and assignments are now unlocked in your Student Dashboard.",
	})

	return updated, ol, err
}

func (s *Service) Reject(ctx context.Context, adminID, appID, reason, ip, reqID string) (*domain.TrackApplication, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, errors.New("rejection reason is required")
	}
	app, err := s.store.GetApplicationByID(ctx, appID)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.UpdateApplicationStatus(ctx, appID, domain.AppRejected, adminID, reason, reason, nil, "")
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "APPLICATION_REJECTED", "APPLICATION", appID,
		map[string]any{"status": app.Status}, map[string]any{"status": domain.AppRejected}, reason, ip, reqID)
	trackTitle := updated.TrackTitle
	if tr, tErr := s.store.GetTrackByID(ctx, app.TrackID); tErr == nil {
		trackTitle = tr.Title
	}
	appsURL := ""
	if s.cfg != nil {
		appsURL = strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/applications"
	}
	s.notifyStudent(ctx, app.StudentID, "TyloSolution Application Update — "+trackTitle, email.Template{
		Category:    "Admissions Decision",
		Heading:     "Application Status Updated",
		Greeting:    "Hello,",
		Intro:       "Our admissions team has reviewed your application. Please review the decision summary below.",
		Details:     [][2]string{{"Internship Track", trackTitle}, {"Status", "REJECTED"}, {"Review Note", reason}},
		ActionLabel: "View Application Status",
		ActionURL:   appsURL,
		Note:        "If you completed an eligible enrollment payment prior to cohort start, you may submit a refund request under our Refund Policy.",
	})
	return updated, nil
}

func RenderOfferLetterPDF(offerRef, studentName string, track *domain.InternshipTrack, issuedAt time.Time) ([]byte, error) {
	if issuedAt.IsZero() {
		issuedAt = time.Now().UTC()
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFillColor(118, 43, 66)
	pdf.Rect(0, 0, 210, 34, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Times", "B", 20)
	pdf.SetXY(16, 10)
	pdf.Cell(180, 10, "TYLOSOLUTION")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(198, 164, 106)
	pdf.SetXY(16, 20)
	pdf.Cell(180, 6, "OFFICIAL INTERNSHIP OFFER LETTER")

	ist := time.FixedZone("IST", 5*3600+1800)
	pdf.SetTextColor(25, 25, 25)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(16, 44)
	pdf.Cell(100, 6, "Offer Reference: "+offerRef)
	pdf.SetXY(130, 44)
	pdf.Cell(64, 6, "Issue Date: "+issuedAt.In(ist).Format("02 Jan 2006"))

	pdf.SetFont("Helvetica", "", 11)
	pdf.SetXY(16, 58)
	pdf.MultiCell(178, 6, fmt.Sprintf("Dear %s,\n\nWe are pleased to offer you admission to the TyloSolution structured industry internship programme:", studentName), "", "L", false)

	pdf.SetFillColor(247, 246, 245)
	pdf.SetDrawColor(198, 164, 106)
	pdf.Rect(16, 82, 178, 42, "DF")

	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(22, 87)
	pdf.Cell(165, 7, "Internship Track: "+track.Title+" ("+track.Domain+")")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetXY(22, 95)
	pdf.Cell(165, 7, "Duration: "+track.DurationLabel)
	pdf.SetXY(22, 103)
	pdf.Cell(165, 7, fmt.Sprintf("Schedule: %s to %s", track.StartDate.In(ist).Format("02 Jan 2006"), track.EndDate.In(ist).Format("02 Jan 2006")))
	pdf.SetXY(22, 111)
	pdf.Cell(165, 7, "Certification Basis: Achievement-tiered (Diamond, Gold, Silver, Bronze) upon module & assignment completion")

	pdf.SetXY(16, 136)
	pdf.SetFont("Helvetica", "", 10.5)
	pdf.MultiCell(178, 6, "Terms of Internship:\n1. You are expected to complete all mandatory learning modules and submit original assignment work.\n2. Evaluations are conducted by assigned programme evaluators and governed by TyloSolution academic integrity standards.\n3. Upon meeting all eligibility requirements, your verifiable Certificate ID (CID) and QR-enabled credential will be issued.", "", "L", false)

	pdf.SetDrawColor(25, 25, 25)
	pdf.Line(16, 205, 80, 205)
	pdf.SetFont("Times", "B", 11)
	pdf.SetXY(16, 208)
	pdf.Cell(80, 6, "Authorized Signatory")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(16, 214)
	pdf.Cell(80, 5, "TyloSolution Admissions & Programmes")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
