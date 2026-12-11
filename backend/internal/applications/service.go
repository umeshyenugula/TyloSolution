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

// RenderOfferLetterPDF generates a clean, classic A4 Portrait Offer Letter with understated editorial letterhead,
// structured cohort schedule, concise governance clauses, and formal signatory confirmation.
func RenderOfferLetterPDF(offerRef, studentName string, track *domain.InternshipTrack, issuedAt time.Time) ([]byte, error) {
	if issuedAt.IsZero() {
		issuedAt = time.Now().UTC()
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	// Subtle archival ivory paper canvas (matches Certificate stationery without heavy color fill)
	pdf.SetFillColor(251, 250, 247)
	pdf.Rect(0, 0, 210, 297, "F")

	// Minimal single hairline frame
	pdf.SetDrawColor(198, 195, 187)
	pdf.SetLineWidth(0.3)
	pdf.Rect(11, 11, 188, 275, "D")

	// Classic Letterhead Header
	pdf.SetDrawColor(54, 52, 49)
	pdf.SetLineWidth(0.45)
	pdf.CurveBezierCubic(17, 26, 20, 18, 24, 19, 23, 27, "D")
	pdf.CurveBezierCubic(17, 21, 20, 22, 23, 23, 26, 21, "D")
	pdf.Circle(21, 21.8, 0.6, "F")

	pdf.SetTextColor(28, 27, 25)
	pdf.SetFont("Times", "", 19)
	pdf.SetXY(29, 17.5)
	pdf.CellFormat(90, 8, "TyloSolution", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(96, 93, 87)
	pdf.SetXY(29, 25.5)
	pdf.CellFormat(100, 4.5, "Office of Admissions & Academic Programmes", "", 0, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(96, 93, 87)
	pdf.SetXY(126, 18)
	pdf.MultiCell(67, 4.2, "Bengaluru, Karnataka, India\nadmissions@tylosolution.org\nOfficial Cohort Admission Letter", "", "R", false)

	pdf.SetDrawColor(178, 174, 165)
	pdf.SetLineWidth(0.35)
	pdf.Line(17, 34, 193, 34)

	ist := time.FixedZone("IST", 5*3600+1800)

	// Date & Reference Row
	pdf.SetTextColor(68, 66, 62)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(17, 39)
	pdf.CellFormat(88, 5, "Date: "+issuedAt.In(ist).Format("02 January 2006"), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(105, 39)
	pdf.CellFormat(88, 5, "Offer Reference: "+offerRef, "", 1, "R", false, 0, "")

	// Classic Letter Title
	pdf.SetTextColor(28, 27, 25)
	pdf.SetFont("Times", "", 21)
	pdf.SetXY(17, 49)
	pdf.CellFormat(176, 9, "Internship Offer Letter", "", 1, "C", false, 0, "")

	pdf.SetDrawColor(186, 182, 174)
	pdf.SetDashPattern([]float64{0.5, 1.2}, 0)
	pdf.Line(64, 60, 146, 60)
	pdf.SetDashPattern([]float64{}, 0)

	// Salutation & Opening Paragraph
	pdf.SetTextColor(36, 34, 31)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetXY(17, 66)
	pdf.CellFormat(176, 5.5, fmt.Sprintf("Dear %s,", studentName), "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(54, 52, 49)
	pdf.SetXY(17, 73.5)
	pdf.MultiCell(176, 5.2, fmt.Sprintf("Following review of your academic background and eligibility verification, TyloSolution is pleased to formally extend this offer of admission to our structured internship cohort in %s. Your cohort schedule and assessment details are summarized below.", track.Title), "", "L", false)

	// Clean Monochrome Cohort Summary Table
	rows := [][2]string{
		{"Candidate Name", studentName},
		{"Internship Track", track.Title},
		{"Practice Domain", track.Domain},
		{"Cohort Duration", fmt.Sprintf("%s (%d Weeks)", track.DurationLabel, track.DurationWeeks)},
		{"Programme Schedule", fmt.Sprintf("%s to %s", track.StartDate.In(ist).Format("02 Jan 2006"), track.EndDate.In(ist).Format("02 Jan 2006"))},
		{"Delivery & Mode", "Structured Remote Learning · Mandatory Modules & Evaluated Deliverables"},
		{"Assessment Policy", "Rubric-based Officer Grading (Diamond, Gold, Silver, Bronze merit tiers)"},
	}

	y := 95.0
	for idx, row := range rows {
		if idx%2 == 0 {
			pdf.SetFillColor(246, 244, 239)
		} else {
			pdf.SetFillColor(253, 252, 250)
		}
		pdf.SetDrawColor(210, 206, 198)
		pdf.SetLineWidth(0.25)
		pdf.Rect(17, y, 176, 7.5, "DF")
		pdf.Line(68, y, 68, y+7.5)

		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetTextColor(88, 85, 79)
		pdf.SetXY(20, y+1.6)
		pdf.CellFormat(46, 4.5, row[0], "", 0, "L", false, 0, "")

		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(28, 27, 25)
		pdf.SetXY(71, y+1.6)
		pdf.CellFormat(119, 4.5, row[1], "", 0, "L", false, 0, "")
		y += 7.5
	}

	// Terms of Internship
	pdf.SetFont("Times", "B", 11.5)
	pdf.SetTextColor(28, 27, 25)
	pdf.SetXY(17, y+7)
	pdf.CellFormat(176, 6, "Terms of Internship & Programme Governance", "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 9.2)
	pdf.SetTextColor(54, 52, 49)
	termsText := strings.Join([]string{
		"1. Curriculum & Prerequisite Progression: Access learning modules in sequence, complete required technical readings, and record server-verified module completion prior to unlocking restricted capstone milestones.",
		"2. Original Work & Academic Integrity: All assignment submissions, design documents, and code repositories must represent your original work. Track evaluators grade submissions against published rubrics and may request formal resubmissions.",
		"3. Merit Classification: Official scores aggregate across evaluated deliverables into four merit tiers — Diamond (90%–100%), Gold (80%–89.99%), Silver (65%–79.99%), and Bronze (40%–64.99%).",
		"4. Credential Verification & Revocation: Upon satisfying all completion and minimum score requirements, TyloSolution issues a unique, QR-linked Certificate ID (CID) publicly verifiable without login. Credentials may be revoked for verified misconduct.",
		"5. Privacy & Compliance: Participation is governed by TyloSolution's Terms of Service, Privacy Policy, and Refund Policy consented to during admission.",
	}, "\n\n")
	pdf.SetXY(17, y+14.5)
	pdf.MultiCell(176, 4.6, termsText, "", "L", false)

	// Clean Classic Footer (Stylized Signature Left · Offer Status Right)
	pdf.SetDrawColor(36, 34, 31)
	pdf.SetLineWidth(0.5)
	pdf.CurveBezierCubic(20, 251, 25, 239, 28, 253, 32, 244, "D")
	pdf.CurveBezierCubic(32, 244, 35, 253, 40, 242, 45, 250, "D")
	pdf.CurveBezierCubic(45, 250, 49, 247, 53, 250, 58, 248, "D")

	pdf.SetFont("Helvetica", "B", 9.8)
	pdf.SetTextColor(28, 27, 25)
	pdf.SetXY(17, 254.5)
	pdf.CellFormat(62, 5, "Director of Admissions", "", 1, "L", false, 0, "")
	pdf.SetDrawColor(186, 182, 174)
	pdf.SetDashPattern([]float64{0.5, 1.2}, 0)
	pdf.Line(17, 260.5, 79, 260.5)
	pdf.SetDashPattern([]float64{}, 0)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(88, 85, 79)
	pdf.SetXY(17, 262.5)
	pdf.CellFormat(70, 4.5, "TyloSolution Academic Board", "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "B", 9.2)
	pdf.SetTextColor(28, 27, 25)
	pdf.SetXY(126, 254.5)
	pdf.CellFormat(67, 5, "Reference "+offerRef, "", 1, "R", false, 0, "")
	pdf.SetDrawColor(186, 182, 174)
	pdf.SetDashPattern([]float64{0.5, 1.2}, 0)
	pdf.Line(128, 260.5, 193, 260.5)
	pdf.SetDashPattern([]float64{}, 0)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(88, 85, 79)
	pdf.SetXY(126, 262.5)
	pdf.CellFormat(67, 4.5, "Status: Admission Confirmed", "", 1, "R", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
