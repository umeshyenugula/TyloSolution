package database

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/domain"
)

// MemStore is a thread-safe in-memory implementation of Store used for automated tests
// and optional standalone local development when no PostgreSQL instance is attached.
type MemStore struct {
	mu sync.RWMutex

	users             map[string]domain.User
	usersByEmail      map[string]string
	studentProfiles   map[string]domain.StudentProfile
	evaluatorProfiles map[string]domain.EvaluatorProfile
	adminProfiles     map[string]domain.AdminProfile

	sessions          map[string]domain.AuthSession
	sessionsByHash    map[string]string
	emailVerifyTokens map[string]domain.OneTimeToken
	pwdResetTokens    map[string]domain.OneTimeToken
	invitations       map[string]domain.OneTimeToken

	tracks          map[string]domain.InternshipTrack
	trackTopics     map[string][]domain.TrackTopic
	trackEvaluators map[string]domain.TrackEvaluator // key: trackID + ":" + evaluatorID

	applications map[string]domain.TrackApplication
	offerLetters map[string]domain.OfferLetter

	modules        map[string]domain.CourseModule
	moduleProgress map[string]domain.ModuleProgress // key: studentID + ":" + moduleID

	assignments       map[string]domain.Assignment
	submissions       map[string]domain.AssignmentSubmission
	evaluations       map[string]domain.AssignmentEvaluation
	evaluationHistory []domain.EvaluationHistory

	paymentOrders     map[string]domain.PaymentOrder
	paymentTxs        map[string]domain.PaymentTransaction
	webhookEvents     map[string]bool
	refundRequests    map[string]domain.RefundRequest
	refundTxs         map[string]domain.RefundTransaction
	paymentComplaints map[string]domain.PaymentComplaint

	certConfigs     map[string]domain.CertificateConfig // key: trackID or "GLOBAL"
	certificates    map[string]domain.Certificate
	certsByCID      map[string]string
	certRevocations map[string]struct {
		reason string
		at     time.Time
	}

	policies      map[string]domain.PolicyVersion
	consents      []domain.UserConsent
	dataRequests  map[string]domain.DataAccessRequest
	auditLogs     []domain.AuditLog
	cmsContents   map[string]domain.CMSContent
	enquiries     []domain.ContactEnquiry
	fileMetadata  map[string]FileMeta
}

// NewMemStore initializes an in-memory store seeded with default policies, thresholds, CMS content, and tracks.
func NewMemStore() *MemStore {
	now := time.Now().UTC()
	m := &MemStore{
		users:             make(map[string]domain.User),
		usersByEmail:      make(map[string]string),
		studentProfiles:   make(map[string]domain.StudentProfile),
		evaluatorProfiles: make(map[string]domain.EvaluatorProfile),
		adminProfiles:     make(map[string]domain.AdminProfile),
		sessions:          make(map[string]domain.AuthSession),
		sessionsByHash:    make(map[string]string),
		emailVerifyTokens: make(map[string]domain.OneTimeToken),
		pwdResetTokens:    make(map[string]domain.OneTimeToken),
		invitations:       make(map[string]domain.OneTimeToken),
		tracks:            make(map[string]domain.InternshipTrack),
		trackTopics:       make(map[string][]domain.TrackTopic),
		trackEvaluators:   make(map[string]domain.TrackEvaluator),
		applications:      make(map[string]domain.TrackApplication),
		offerLetters:      make(map[string]domain.OfferLetter),
		modules:           make(map[string]domain.CourseModule),
		moduleProgress:    make(map[string]domain.ModuleProgress),
		assignments:       make(map[string]domain.Assignment),
		submissions:       make(map[string]domain.AssignmentSubmission),
		evaluations:       make(map[string]domain.AssignmentEvaluation),
		paymentOrders:     make(map[string]domain.PaymentOrder),
		paymentTxs:        make(map[string]domain.PaymentTransaction),
		webhookEvents:     make(map[string]bool),
		refundRequests:    make(map[string]domain.RefundRequest),
		refundTxs:         make(map[string]domain.RefundTransaction),
		paymentComplaints: make(map[string]domain.PaymentComplaint),
		certConfigs:       make(map[string]domain.CertificateConfig),
		certificates:      make(map[string]domain.Certificate),
		certsByCID:        make(map[string]string),
		certRevocations: make(map[string]struct {
			reason string
			at     time.Time
		}),
		policies:     make(map[string]domain.PolicyVersion),
		dataRequests: make(map[string]domain.DataAccessRequest),
		cmsContents:  make(map[string]domain.CMSContent),
		fileMetadata: make(map[string]FileMeta),
	}

	// Default certificate thresholds
	m.certConfigs["GLOBAL"] = domain.CertificateConfig{
		ID:                             "22222222-2222-2222-2222-222222222201",
		DiamondMin:                     90,
		GoldMin:                        80,
		SilverMin:                      65,
		BronzeMin:                      40,
		MinPassingPercentage:           40,
		RequireAllMandatoryModules:     true,
		RequireAllMandatoryAssignments: true,
		UpdatedAt:                      now,
	}

	// Default legal policies
	for _, pv := range []domain.PolicyVersion{
		{ID: uuid.NewString(), PolicyType: "PRIVACY_POLICY", Title: "Privacy Policy", Version: "v1.0", ContentMarkdown: "TyloSolution collects only personal, academic, and assessment data strictly required for internship administration, payment processing, and verifiable certification.", EffectiveFrom: now, IsActive: true},
		{ID: uuid.NewString(), PolicyType: "TERMS", Title: "Terms and Conditions", Version: "v1.0", ContentMarkdown: "Enrolment in TyloSolution programmes requires adherence to academic integrity, eligibility verification, and assessment rules.", EffectiveFrom: now, IsActive: true},
		{ID: uuid.NewString(), PolicyType: "REFUND_POLICY", Title: "Refund & Cancellation Policy", Version: "v1.0", ContentMarkdown: "Full refunds apply on pre-commencement rejection, duplicate payment, or track cancellation, processed via Razorpay.", EffectiveFrom: now, IsActive: true},
		{ID: uuid.NewString(), PolicyType: "DATA_PROTECTION", Title: "Data Protection & Governance Notice", Version: "v1.0", ContentMarkdown: "TyloSolution enforces Argon2id hashing, HttpOnly server sessions, private document storage, and user data rights requests.", EffectiveFrom: now, IsActive: true},
	} {
		m.policies[pv.PolicyType] = pv
	}

	// Default CMS content
	m.cmsContents["announcement_banner"] = domain.CMSContent{
		SectionKey:  "announcement_banner",
		Title:       "Platform Announcement",
		Content:     map[string]any{"enabled": true, "badge": "Admissions Open 2026", "text": "Applications are now open for Cohort 2026 Industry-Aligned Internship Tracks with verified achievement certification."},
		IsPublished: true,
		UpdatedAt:   now,
	}
	m.cmsContents["faqs"] = domain.CMSContent{
		SectionKey: "faqs",
		Title:      "Frequently Asked Questions",
		Content: map[string]any{"items": []map[string]string{
			{"question": "How does TyloSolution evaluate and certify interns?", "answer": "Every enrolled student completes structured modules and graded assignments reviewed by assigned track evaluators. Final scores aggregate official marks into Diamond (90-100%), Gold (80-89.99%), Silver (65-79.99%), and Bronze (40-64.99%) achievement tiers."},
			{"question": "Does payment guarantee automatic admission?", "answer": "No. Payment and administrative admission are independent events. Rejected pre-commencement applications qualify for refund under our Refund Policy."},
			{"question": "How can employers verify a TyloSolution certificate?", "answer": "Scan the QR code on the certificate or enter the unique CID (e.g., TYLO-2026-XXXXXXXX) on /verify without logging in."},
		}},
		IsPublished: true,
		UpdatedAt:   now,
	}

	// Seed 3 published internship tracks + modules + assignments
	t1ID := "33333333-3333-3333-3333-333333333301"
	t2ID := "33333333-3333-3333-3333-333333333302"
	t3ID := "33333333-3333-3333-3333-333333333303"
	seats1, seats2, seats3 := 120, 80, 100
	m.tracks[t1ID] = domain.InternshipTrack{
		ID: t1ID, Title: "Full Stack Web Engineering", Slug: "full-stack-web-engineering", Domain: "Software Engineering",
		ShortDescription: "Master production web architecture with TypeScript, React, Go REST APIs, and PostgreSQL.",
		Description: "An intensive industry-structured internship guiding students from web semantics through production RESTful services, relational database modeling, automated testing, and cloud deployment.",
		EnrollmentPricePaise: 249900, Currency: "INR", DurationLabel: "8 Weeks", DurationWeeks: 8,
		StartDate: now.Add(14 * 24 * time.Hour), EndDate: now.Add(70 * 24 * time.Hour), ApplicationDeadline: now.Add(10 * 24 * time.Hour),
		Eligibility: "Undergraduate or postgraduate students in CS, IT, or engineering disciplines.", Prerequisites: "Programming fundamentals and Git.",
		LearningOutcomes: []string{"Architect modular React & TypeScript interfaces", "Design normalized PostgreSQL schemas", "Build authenticated Go REST APIs"},
		AvailableSeats: &seats1, PaymentPolicy: domain.PolicyPaymentBeforeReview, RefundPolicySummary: "100% refund if rejected prior to cohort start.", Status: domain.TrackPublished, IsFeatured: true, CreatedAt: now, UpdatedAt: now,
	}
	m.trackTopics[t1ID] = []domain.TrackTopic{
		{ID: uuid.NewString(), TrackID: t1ID, Title: "Frontend Architecture (React + TypeScript)", DisplayOrder: 1},
		{ID: uuid.NewString(), TrackID: t1ID, Title: "Go REST APIs & Argon2id Security", DisplayOrder: 2},
		{ID: uuid.NewString(), TrackID: t1ID, Title: "PostgreSQL Schema & Transactions", DisplayOrder: 3},
	}
	m.tracks[t2ID] = domain.InternshipTrack{
		ID: t2ID, Title: "Cloud & DevSecOps Systems", Slug: "cloud-devsecops-systems", Domain: "Cloud & Infrastructure",
		ShortDescription: "Build resilient containerized infrastructure, CI/CD security gates, and observability stacks.",
		Description: "Gain practical engineering competence in container orchestration, infrastructure hardening, automated scanning, and incident resilience.",
		EnrollmentPricePaise: 299900, Currency: "INR", DurationLabel: "10 Weeks", DurationWeeks: 10,
		StartDate: now.Add(21 * 24 * time.Hour), EndDate: now.Add(91 * 24 * time.Hour), ApplicationDeadline: now.Add(15 * 24 * time.Hour),
		Eligibility: "Students and graduates interested in systems engineering and cloud security.", Prerequisites: "Command-line literacy and HTTP basics.",
		LearningOutcomes: []string{"Containerize multi-tier applications", "Implement least-privilege IAM", "Build reproducible CI/CD gates"},
		AvailableSeats: &seats2, PaymentPolicy: domain.PolicyPaymentBeforeReview, RefundPolicySummary: "100% refund prior to acceptance.", Status: domain.TrackPublished, IsFeatured: true, CreatedAt: now, UpdatedAt: now,
	}
	m.tracks[t3ID] = domain.InternshipTrack{
		ID: t3ID, Title: "Applied Data Analytics & Engineering", Slug: "applied-data-analytics-engineering", Domain: "Data & Analytics",
		ShortDescription: "Design analytical SQL pipelines, statistical evaluation models, and executive decision dashboards.",
		Description: "Learn structured data modeling, ETL verification, KPI governance, and reproducible reporting workflows.",
		EnrollmentPricePaise: 229900, Currency: "INR", DurationLabel: "6 Weeks", DurationWeeks: 6,
		StartDate: now.Add(10 * 24 * time.Hour), EndDate: now.Add(52 * 24 * time.Hour), ApplicationDeadline: now.Add(7 * 24 * time.Hour),
		Eligibility: "Students from Engineering, Mathematics, Statistics, or Business Analytics.", Prerequisites: "Spreadsheets or basic SQL.",
		LearningOutcomes: []string{"Write analytical SQL", "Validate data contracts", "Build reproducible KPI pipelines"},
		AvailableSeats: &seats3, PaymentPolicy: domain.PolicyPaymentBeforeReview, RefundPolicySummary: "Full refund on pre-commencement rejection.", Status: domain.TrackPublished, IsFeatured: true, CreatedAt: now, UpdatedAt: now,
	}

	m1ID := "44444444-4444-4444-4444-444444444401"
	m2ID := "44444444-4444-4444-4444-444444444402"
	m.modules[m1ID] = domain.CourseModule{
		ID: m1ID, TrackID: t1ID, Title: "Module 1: Web Architecture & HTTP Foundations",
		Description: "Understand client-server protocols, semantic markup, and browser security headers.",
		ContentHTML: "<h2>Web Architecture &amp; HTTP Foundations</h2><p>Modern web engineering relies on stateless request/response semantics over HTTP/HTTPS and server-side authorization.</p><ul><li><strong>HTTP Methods:</strong> Use GET for reads and POST/PATCH for mutations.</li><li><strong>Headers:</strong> Enforce strict CORS and <code>HttpOnly</code> session cookies.</li></ul>",
		LearningObjectives: []string{"Explain HTTP request/response lifecycles", "Structure semantic HTML"}, EstimatedMinutes: 90, DisplayOrder: 1, IsRequired: true, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	m.modules[m2ID] = domain.CourseModule{
		ID: m2ID, TrackID: t1ID, Title: "Module 2: TypeScript & Component Engineering",
		Description: "Build strongly typed React applications with clean layout isolation.",
		ContentHTML: "<h2>TypeScript &amp; Component Engineering</h2><p>Static typing prevents runtime UI bugs by enforcing backend API contracts at compile time.</p>",
		LearningObjectives: []string{"Model domain types in TypeScript", "Build reusable UI components"}, EstimatedMinutes: 120, DisplayOrder: 2, IsRequired: true, PrerequisiteModuleID: &m1ID, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	m.assignments["55555555-5555-5555-5555-555555555501"] = domain.Assignment{
		ID: "55555555-5555-5555-5555-555555555501", TrackID: t1ID, AssignmentNumber: 1,
		Title: "REST API Contract & Schema Design", Description: "Design a normalized PostgreSQL schema and OpenAPI spec.",
		Instructions: "Submit a PDF architecture brief and repository link.", MaxMarks: 100, PassingMarks: 40,
		Deadline: now.Add(35 * 24 * time.Hour), SubmissionFormat: "FILE_AND_TEXT", AllowedFileTypes: []string{"pdf", "docx", "zip"},
		MaxFileSizeBytes: 10 << 20, AllowResubmission: true, IsMandatory: true, IsActive: true, CreatedAt: now, UpdatedAt: now,
	}
	m.assignments["55555555-5555-5555-5555-555555555502"] = domain.Assignment{
		ID: "55555555-5555-5555-5555-555555555502", TrackID: t1ID, AssignmentNumber: 2,
		Title: "Full-Stack Authenticated Capstone", Description: "Deliver an authenticated application with RBAC and tests.",
		Instructions: "Upload your technical walkthrough PDF/ZIP.", MaxMarks: 100, PassingMarks: 40,
		Deadline: now.Add(60 * 24 * time.Hour), SubmissionFormat: "FILE_AND_TEXT", AllowedFileTypes: []string{"pdf", "docx", "zip"},
		MaxFileSizeBytes: 10 << 20, AllowResubmission: true, IsMandatory: true, IsActive: true, CreatedAt: now, UpdatedAt: now,
	}
	return m
}

func (m *MemStore) Ping(_ context.Context) error { return nil }

func (m *MemStore) CreateStudentUser(_ context.Context, u domain.User, p domain.StudentProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(u.Email)
	if _, exists := m.usersByEmail[email]; exists {
		return ErrConflict
	}
	u.Email = email
	m.users[u.ID] = u
	m.usersByEmail[email] = u.ID
	m.studentProfiles[p.UserID] = p
	return nil
}

func (m *MemStore) CreateEvaluatorUser(_ context.Context, u domain.User, p domain.EvaluatorProfile, inv domain.OneTimeToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(u.Email)
	if _, exists := m.usersByEmail[email]; exists {
		return ErrConflict
	}
	u.Email = email
	m.users[u.ID] = u
	m.usersByEmail[email] = u.ID
	m.evaluatorProfiles[p.UserID] = p
	m.invitations[inv.TokenHash] = inv
	return nil
}

func (m *MemStore) CreateAdminUser(_ context.Context, u domain.User, p domain.AdminProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(u.Email)
	if _, exists := m.usersByEmail[email]; exists {
		return ErrConflict
	}
	u.Email = email
	m.users[u.ID] = u
	m.usersByEmail[email] = u.ID
	m.adminProfiles[p.UserID] = p
	return nil
}

func (m *MemStore) GetUserByEmail(_ context.Context, email string) (*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.usersByEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, ErrNotFound
	}
	u := m.users[id]
	return &u, nil
}

func (m *MemStore) GetUserByID(_ context.Context, id string) (*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (m *MemStore) UpdateUserPassword(_ context.Context, userID, passwordHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = passwordHash
	u.UpdatedAt = time.Now().UTC()
	m.users[userID] = u
	return nil
}

func (m *MemStore) ActivateUserAndVerifyEmail(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	u.AccountStatus = domain.AccountActive
	if u.EmailVerifiedAt == nil {
		u.EmailVerifiedAt = &now
	}
	u.UpdatedAt = now
	m.users[userID] = u
	return nil
}

func (m *MemStore) UpdateUserStatus(_ context.Context, userID string, status domain.AccountStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	u.AccountStatus = status
	u.UpdatedAt = time.Now().UTC()
	m.users[userID] = u
	return nil
}

func (m *MemStore) GetStudentProfile(_ context.Context, userID string) (*domain.StudentProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.studentProfiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (m *MemStore) UpdateStudentProfile(_ context.Context, p domain.StudentProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.studentProfiles[p.UserID]
	if !ok {
		return ErrNotFound
	}
	if p.ProfileImage == "" {
		p.ProfileImage = existing.ProfileImage
	}
	if p.ResumePath == "" {
		p.ResumePath = existing.ResumePath
	}
	p.CreatedAt = existing.CreatedAt
	p.UpdatedAt = time.Now().UTC()
	m.studentProfiles[p.UserID] = p
	return nil
}

func (m *MemStore) ListStudents(ctx context.Context, search, trackID string) ([]StudentSummary, error) {
	items, _, err := m.ListStudentsPaged(ctx, search, trackID, 50, 0)
	return items, err
}

func (m *MemStore) ListStudentsPaged(_ context.Context, search, trackID string, limit, offset int) ([]StudentSummary, int, error) {
	limit, offset = ClampPage(limit, offset)
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []StudentSummary
	q := strings.ToLower(search)
	for _, u := range m.users {
		if u.Role != domain.RoleStudent {
			continue
		}
		p := m.studentProfiles[u.ID]
		if q != "" && !strings.Contains(strings.ToLower(p.FullName), q) && !strings.Contains(strings.ToLower(u.Email), q) && !strings.Contains(strings.ToLower(p.College), q) {
			continue
		}
		if trackID != "" {
			hasTrack := false
			for _, a := range m.applications {
				if a.StudentID == u.ID && a.TrackID == trackID {
					hasTrack = true
					break
				}
			}
			if !hasTrack {
				continue
			}
		}
		apps, certs := 0, 0
		for _, a := range m.applications {
			if a.StudentID == u.ID {
				apps++
			}
		}
		for _, c := range m.certificates {
			if c.StudentID == u.ID && c.Status == domain.CertValid {
				certs++
			}
		}
		out = append(out, StudentSummary{User: u, Profile: p, Applications: apps, Certificates: certs})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].User.CreatedAt.After(out[j].User.CreatedAt) })
	total := len(out)
	if offset >= total {
		return []StudentSummary{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return out[offset:end], total, nil
}

func (m *MemStore) GetEvaluatorProfile(_ context.Context, userID string) (*domain.EvaluatorProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.evaluatorProfiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (m *MemStore) ListEvaluators(_ context.Context) ([]EvaluatorSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []EvaluatorSummary
	for _, u := range m.users {
		if u.Role != domain.RoleEvaluator {
			continue
		}
		es := EvaluatorSummary{User: u, Profile: m.evaluatorProfiles[u.ID]}
		for _, te := range m.trackEvaluators {
			if te.EvaluatorID == u.ID && te.RevokedAt == nil {
				es.AssignedTracks = append(es.AssignedTracks, te.TrackID)
				if te.CanEditContent {
					es.CanEditTracks = append(es.CanEditTracks, te.TrackID)
				}
			}
		}
		out = append(out, es)
	}
	return out, nil
}

func (m *MemStore) GetAdminProfile(_ context.Context, userID string) (*domain.AdminProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.adminProfiles[userID]
	if !ok {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (m *MemStore) CreateSession(_ context.Context, s domain.AuthSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.ID] = s
	m.sessionsByHash[s.TokenHash] = s.ID
	return nil
}

func (m *MemStore) GetSessionByTokenHash(_ context.Context, tokenHash string) (*domain.AuthSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.sessionsByHash[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}
	s := m.sessions[id]
	return &s, nil
}

func (m *MemStore) TouchSession(_ context.Context, sessionID string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok {
		s.LastActivityAt = at
		m.sessions[sessionID] = s
	}
	return nil
}

func (m *MemStore) RevokeSession(_ context.Context, sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok && s.RevokedAt == nil {
		now := time.Now().UTC()
		s.RevokedAt = &now
		m.sessions[sessionID] = s
	}
	return nil
}

func (m *MemStore) RevokeAllUserSessions(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for id, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			s.RevokedAt = &now
			m.sessions[id] = s
		}
	}
	return nil
}

func (m *MemStore) CreateEmailVerificationToken(_ context.Context, tok domain.OneTimeToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emailVerifyTokens[tok.TokenHash] = tok
	return nil
}

func (m *MemStore) ConsumeEmailVerificationToken(_ context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tok, ok := m.emailVerifyTokens[tokenHash]
	if !ok || tok.UsedAt != nil || time.Now().UTC().After(tok.ExpiresAt) {
		return nil, ErrAlreadyConsumed
	}
	now := time.Now().UTC()
	tok.UsedAt = &now
	m.emailVerifyTokens[tokenHash] = tok
	return &tok, nil
}

func (m *MemStore) CreatePasswordResetToken(_ context.Context, tok domain.OneTimeToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pwdResetTokens[tok.TokenHash] = tok
	return nil
}

func (m *MemStore) ConsumePasswordResetToken(_ context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tok, ok := m.pwdResetTokens[tokenHash]
	if !ok || tok.UsedAt != nil || time.Now().UTC().After(tok.ExpiresAt) {
		return nil, ErrAlreadyConsumed
	}
	now := time.Now().UTC()
	tok.UsedAt = &now
	m.pwdResetTokens[tokenHash] = tok
	return &tok, nil
}

func (m *MemStore) GetInvitationByTokenHash(_ context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tok, ok := m.invitations[tokenHash]
	if !ok || tok.UsedAt != nil || time.Now().UTC().After(tok.ExpiresAt) {
		return nil, ErrAlreadyConsumed
	}
	return &tok, nil
}

func (m *MemStore) MarkInvitationAccepted(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for h, tok := range m.invitations {
		if tok.ID == id {
			tok.UsedAt = &now
			m.invitations[h] = tok
		}
	}
	return nil
}

func (m *MemStore) ReplaceAccountInvitation(_ context.Context, inv domain.OneTimeToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for h, tok := range m.invitations {
		if tok.UserID == inv.UserID && tok.UsedAt == nil {
			tok.UsedAt = &now
			m.invitations[h] = tok
		}
	}
	m.invitations[inv.TokenHash] = inv
	return nil
}

func (m *MemStore) ListTracks(_ context.Context, f TrackFilter) ([]domain.InternshipTrack, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.InternshipTrack
	for _, t := range m.tracks {
		if !f.IncludeAll && t.Status != domain.TrackPublished && t.Status != domain.TrackEnrollmentClosed && t.Status != domain.TrackInProgress {
			continue
		}
		if f.Domain != "" && !strings.EqualFold(t.Domain, f.Domain) {
			continue
		}
		if f.MaxPrice != nil && t.EnrollmentPricePaise > *f.MaxPrice {
			continue
		}
		if f.MaxWeeks != nil && t.DurationWeeks > *f.MaxWeeks {
			continue
		}
		if f.Availability == "open" && (t.Status != domain.TrackPublished || time.Now().UTC().After(t.ApplicationDeadline)) {
			continue
		}
		if f.Search != "" {
			q := strings.ToLower(f.Search)
			if !strings.Contains(strings.ToLower(t.Title), q) && !strings.Contains(strings.ToLower(t.ShortDescription), q) && !strings.Contains(strings.ToLower(t.Domain), q) {
				continue
			}
		}
		t.Topics = m.trackTopics[t.ID]
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsFeatured != out[j].IsFeatured {
			return out[i].IsFeatured
		}
		return out[i].StartDate.Before(out[j].StartDate)
	})
	return out, nil
}

func (m *MemStore) GetTrackBySlug(_ context.Context, slug string) (*domain.InternshipTrack, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.tracks {
		if t.Slug == slug {
			t.Topics = m.trackTopics[t.ID]
			return &t, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) GetTrackByID(_ context.Context, id string) (*domain.InternshipTrack, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tracks[id]
	if !ok {
		return nil, ErrNotFound
	}
	t.Topics = m.trackTopics[t.ID]
	return &t, nil
}

func (m *MemStore) CreateTrack(_ context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ex := range m.tracks {
		if ex.Slug == t.Slug {
			return nil, ErrConflict
		}
	}
	m.tracks[t.ID] = t
	m.trackTopics[t.ID] = topics
	t.Topics = topics
	return &t, nil
}

func (m *MemStore) UpdateTrack(_ context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tracks[t.ID]; !ok {
		return nil, ErrNotFound
	}
	t.UpdatedAt = time.Now().UTC()
	m.tracks[t.ID] = t
	if topics != nil {
		m.trackTopics[t.ID] = topics
	}
	t.Topics = m.trackTopics[t.ID]
	return &t, nil
}

func (m *MemStore) AssignTrackEvaluator(_ context.Context, te domain.TrackEvaluator) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	te.RevokedAt = nil
	m.trackEvaluators[te.TrackID+":"+te.EvaluatorID] = te
	return nil
}

func (m *MemStore) RevokeTrackEvaluator(_ context.Context, trackID, evaluatorID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := trackID + ":" + evaluatorID
	if te, ok := m.trackEvaluators[k]; ok {
		now := time.Now().UTC()
		te.RevokedAt = &now
		m.trackEvaluators[k] = te
	}
	return nil
}

func (m *MemStore) GetEvaluatorTrackPermission(_ context.Context, evaluatorID, trackID string) (bool, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	te, ok := m.trackEvaluators[trackID+":"+evaluatorID]
	if !ok || te.RevokedAt != nil {
		return false, false, nil
	}
	return true, te.CanEditContent, nil
}

func (m *MemStore) ListEvaluatorTracks(_ context.Context, evaluatorID string) ([]EvaluatorTrackView, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []EvaluatorTrackView
	for _, te := range m.trackEvaluators {
		if te.EvaluatorID == evaluatorID && te.RevokedAt == nil {
			tr, ok := m.tracks[te.TrackID]
			if !ok {
				continue
			}
			sc, pe := 0, 0
			for _, app := range m.applications {
				if app.TrackID == tr.ID && app.Status == domain.AppAccepted {
					sc++
				}
			}
			for _, sub := range m.submissions {
				if sub.IsLatest && (sub.Status == domain.SubSubmitted || sub.Status == domain.SubResubmitted || sub.Status == domain.SubUnderEvaluation) {
					if a, ok := m.assignments[sub.AssignmentID]; ok && a.TrackID == tr.ID {
						pe++
					}
				}
			}
			out = append(out, EvaluatorTrackView{Track: tr, CanEditContent: te.CanEditContent, StudentCount: sc, PendingEvals: pe})
		}
	}
	return out, nil
}
