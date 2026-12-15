package database

import (
	"context"
	"errors"
	"time"

	"github.com/tylosolution/platform/internal/domain"
)

var (
	ErrNotFound         = errors.New("record not found")
	ErrConflict         = errors.New("record conflict")
	ErrAlreadyConsumed  = errors.New("token already consumed or expired")
	ErrDuplicateApp     = errors.New("duplicate active application for this track")
)

// TrackFilter filters public or administrative internship track queries.
type TrackFilter struct {
	Domain       string
	MaxPrice     *int64
	MaxWeeks     *int
	Availability string // open | closed | all
	Search       string
	IncludeAll   bool // admin sees drafts/archived too
}

// Store defines the persistence contract implemented by PostgreSQL (pgx) and MemStore (tests).
type Store interface {
	Ping(ctx context.Context) error

	// Users & Profiles
	CreateStudentUser(ctx context.Context, u domain.User, p domain.StudentProfile) error
	CreateEvaluatorUser(ctx context.Context, u domain.User, p domain.EvaluatorProfile, inv domain.OneTimeToken) error
	CreateAdminUser(ctx context.Context, u domain.User, p domain.AdminProfile) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	UpdateUserPassword(ctx context.Context, userID, passwordHash string) error
	ActivateUserAndVerifyEmail(ctx context.Context, userID string) error
	UpdateUserStatus(ctx context.Context, userID string, status domain.AccountStatus) error
	GetStudentProfile(ctx context.Context, userID string) (*domain.StudentProfile, error)
	UpdateStudentProfile(ctx context.Context, p domain.StudentProfile) error
	ListStudents(ctx context.Context, search, trackID string) ([]StudentSummary, error)
	ListStudentsPaged(ctx context.Context, search, trackID string, limit, offset int) ([]StudentSummary, int, error)
	GetEvaluatorProfile(ctx context.Context, userID string) (*domain.EvaluatorProfile, error)
	ListEvaluators(ctx context.Context) ([]EvaluatorSummary, error)
	GetAdminProfile(ctx context.Context, userID string) (*domain.AdminProfile, error)

	// Sessions & Tokens
	CreateSession(ctx context.Context, s domain.AuthSession) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*domain.AuthSession, error)
	TouchSession(ctx context.Context, sessionID string, at time.Time) error
	RevokeSession(ctx context.Context, sessionID string) error
	RevokeAllUserSessions(ctx context.Context, userID string) error

	CreateEmailVerificationToken(ctx context.Context, tok domain.OneTimeToken) error
	ConsumeEmailVerificationToken(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error)
	CreatePasswordResetToken(ctx context.Context, tok domain.OneTimeToken) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error)
	GetInvitationByTokenHash(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error)
	ReplaceAccountInvitation(ctx context.Context, inv domain.OneTimeToken) error
	MarkInvitationAccepted(ctx context.Context, id string) error

	// Internships & Evaluators
	ListTracks(ctx context.Context, f TrackFilter) ([]domain.InternshipTrack, error)
	GetTrackBySlug(ctx context.Context, slug string) (*domain.InternshipTrack, error)
	GetTrackByID(ctx context.Context, id string) (*domain.InternshipTrack, error)
	CreateTrack(ctx context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error)
	UpdateTrack(ctx context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error)
	AssignTrackEvaluator(ctx context.Context, te domain.TrackEvaluator) error
	RevokeTrackEvaluator(ctx context.Context, trackID, evaluatorID string) error
	GetEvaluatorTrackPermission(ctx context.Context, evaluatorID, trackID string) (assigned bool, canEdit bool, err error)
	ListEvaluatorTracks(ctx context.Context, evaluatorID string) ([]EvaluatorTrackView, error)

	// Applications & Offer Letters
	CreateApplication(ctx context.Context, app domain.TrackApplication) (*domain.TrackApplication, error)
	GetApplicationByID(ctx context.Context, id string) (*domain.TrackApplication, error)
	GetStudentTrackApplication(ctx context.Context, studentID, trackID string) (*domain.TrackApplication, error)
	ListStudentApplications(ctx context.Context, studentID string) ([]domain.TrackApplication, error)
	ListApplications(ctx context.Context, trackID, status string) ([]domain.TrackApplication, error)
	UpdateApplicationStatus(ctx context.Context, appID string, toStatus domain.ApplicationStatus, changedBy, reason, adminNotes string, paymentExempt *bool, exemptionReason string) (*domain.TrackApplication, error)
	CreateOfferLetter(ctx context.Context, ol domain.OfferLetter) (*domain.OfferLetter, error)
	GetOfferLetterByApplication(ctx context.Context, appID string) (*domain.OfferLetter, error)

	// Learning Modules
	ListModulesByTrack(ctx context.Context, trackID string, includeArchived bool) ([]domain.CourseModule, error)
	GetModuleByID(ctx context.Context, moduleID string) (*domain.CourseModule, error)
	CreateModule(ctx context.Context, m domain.CourseModule, resources []domain.ModuleResource) (*domain.CourseModule, error)
	UpdateModule(ctx context.Context, m domain.CourseModule, resources []domain.ModuleResource, changedBy, summary string) (*domain.CourseModule, error)
	RecordModuleAccess(ctx context.Context, studentID, moduleID string) (*domain.ModuleProgress, error)
	MarkModuleCompleted(ctx context.Context, studentID, moduleID string, version int) (*domain.ModuleProgress, error)
	ListModuleProgress(ctx context.Context, studentID, trackID string) ([]domain.ModuleProgress, error)

	// Assignments, Submissions & Evaluations
	ListAssignmentsByTrack(ctx context.Context, trackID string, includeInactive bool) ([]domain.Assignment, error)
	GetAssignmentByID(ctx context.Context, id string) (*domain.Assignment, error)
	CreateAssignment(ctx context.Context, a domain.Assignment, rubrics []domain.AssignmentRubric) (*domain.Assignment, error)
	UpdateAssignment(ctx context.Context, a domain.Assignment) (*domain.Assignment, error)
	CreateSubmission(ctx context.Context, sub domain.AssignmentSubmission, files []domain.SubmissionFile) (*domain.AssignmentSubmission, error)
	GetSubmissionByID(ctx context.Context, id string) (*domain.AssignmentSubmission, error)
	ListStudentSubmissions(ctx context.Context, studentID, assignmentID string) ([]domain.AssignmentSubmission, error)
	ListTrackSubmissions(ctx context.Context, trackID string) ([]domain.AssignmentSubmission, error)
	ListSubmissionsPaged(ctx context.Context, trackID string, limit, offset int) ([]domain.AssignmentSubmission, int, error)
	SaveEvaluation(ctx context.Context, eval domain.AssignmentEvaluation, hist domain.EvaluationHistory) (*domain.AssignmentEvaluation, error)
	GetOfficialEvaluation(ctx context.Context, assignmentID, studentID string) (*domain.AssignmentEvaluation, error)
	GetEvaluationByID(ctx context.Context, id string) (*domain.AssignmentEvaluation, error)
	ListEvaluationHistory(ctx context.Context, assignmentID, studentID string) ([]domain.EvaluationHistory, error)

	// Payments & Refunds
	CreatePaymentOrder(ctx context.Context, ord domain.PaymentOrder) (*domain.PaymentOrder, error)
	GetPaymentOrderByID(ctx context.Context, id string) (*domain.PaymentOrder, error)
	GetPaymentOrderByRazorpayID(ctx context.Context, rzpOrderID string) (*domain.PaymentOrder, error)
	UpdatePaymentOrderStatus(ctx context.Context, orderID string, status domain.PaymentStatus) error
	CreatePaymentTransaction(ctx context.Context, tx domain.PaymentTransaction) (*domain.PaymentTransaction, error)
	GetPaymentTransactionByID(ctx context.Context, id string) (*domain.PaymentTransaction, error)
	GetPaymentTransactionByOrderID(ctx context.Context, orderID string) (*domain.PaymentTransaction, error)
	ListStudentPayments(ctx context.Context, studentID string) ([]PaymentDetail, error)
	ListAllPayments(ctx context.Context) ([]PaymentDetail, error)
	ListAllPaymentsPaged(ctx context.Context, limit, offset int) ([]PaymentDetail, int, error)
	RecordWebhookEventIfNew(ctx context.Context, eventID, eventType, rzpOrderID, rzpPaymentID string, payload map[string]any, sigValid bool) (isNew bool, err error)
	MarkWebhookEventProcessed(ctx context.Context, eventID string, processed bool) error
	CreateRefundRequest(ctx context.Context, req domain.RefundRequest) (*domain.RefundRequest, error)
	GetRefundRequestByID(ctx context.Context, id string) (*domain.RefundRequest, error)
	GetRefundRequestByRazorpayID(ctx context.Context, refundID string) (*domain.RefundRequest, error)
	ClaimRefundRequest(ctx context.Context, id, reviewedBy, reviewReason string) (*domain.RefundRequest, error)
	ListRefundRequests(ctx context.Context, studentID string) ([]domain.RefundRequest, error)
	UpdateRefundRequestStatus(ctx context.Context, id, status, reviewedBy, reviewReason string, tx *domain.RefundTransaction) (*domain.RefundRequest, error)
	UpdateRefundTransactionStatus(ctx context.Context, refundID, status string, processedAt *time.Time) error
	CreatePaymentComplaint(ctx context.Context, c domain.PaymentComplaint) (*domain.PaymentComplaint, error)
	GetPaymentComplaintByID(ctx context.Context, id string) (*domain.PaymentComplaint, error)
	ListPaymentComplaints(ctx context.Context, studentID, status string) ([]domain.PaymentComplaint, error)
	ListPaymentComplaintsPaged(ctx context.Context, studentID, status string, limit, offset int) ([]domain.PaymentComplaint, int, error)
	UpdatePaymentComplaint(ctx context.Context, id, status, adminNotes, resolutionSummary, handledBy string) (*domain.PaymentComplaint, error)

	// Certificates & Config
	GetCertificateConfig(ctx context.Context, trackID *string) (*domain.CertificateConfig, error)
	UpsertCertificateConfig(ctx context.Context, cfg domain.CertificateConfig) (*domain.CertificateConfig, error)
	CreateCertificate(ctx context.Context, cert domain.Certificate, reason string) (*domain.Certificate, error)
	GetCertificateByCID(ctx context.Context, cid string) (*domain.Certificate, error)
	GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error)
	ListStudentCertificates(ctx context.Context, studentID string) ([]domain.Certificate, error)
	ListAllCertificates(ctx context.Context) ([]domain.Certificate, error)
	RevokeCertificate(ctx context.Context, certID, revokedBy, reason string) (*domain.Certificate, error)
	SupersedeCertificate(ctx context.Context, oldCertID, newCertID string) error
	GetLatestRevocation(ctx context.Context, certID string) (reason string, revokedAt *time.Time, err error)
	LogCertificateVerification(ctx context.Context, cid string, certID *string, status domain.CertificateStatus, ip, ua string) error

	// Legal, Consents, CMS, Audit, Files & Analytics
	ListActivePolicies(ctx context.Context) ([]domain.PolicyVersion, error)
	UpsertPolicyVersion(ctx context.Context, pv domain.PolicyVersion, actorID string) (*domain.PolicyVersion, error)
	RecordConsent(ctx context.Context, c domain.UserConsent) error
	CreateDataAccessRequest(ctx context.Context, req domain.DataAccessRequest) (*domain.DataAccessRequest, error)
	ListDataAccessRequests(ctx context.Context, userID string) ([]domain.DataAccessRequest, error)
	UpdateDataAccessRequest(ctx context.Context, id, status, notes, handledBy string) (*domain.DataAccessRequest, error)

	AppendAuditLog(ctx context.Context, entry domain.AuditLog) error
	ListAuditLogs(ctx context.Context, limit int) ([]domain.AuditLog, error)
	ListAuditLogsPaged(ctx context.Context, limit, offset int) ([]domain.AuditLog, int, error)

	ListCMSContents(ctx context.Context) ([]domain.CMSContent, error)
	UpsertCMSContent(ctx context.Context, cms domain.CMSContent, actorID string) (*domain.CMSContent, error)
	CreateContactEnquiry(ctx context.Context, eq domain.ContactEnquiry) (*domain.ContactEnquiry, error)
	ListContactEnquiries(ctx context.Context) ([]domain.ContactEnquiry, error)

	SaveFileMetadata(ctx context.Context, storageKey, ownerID, category, origName, mimeType string, size int64, sha256 string, isPrivate bool) error
	GetFileMetadata(ctx context.Context, storageKey string) (*FileMeta, error)

	GetAdminAnalytics(ctx context.Context) (*AdminAnalytics, error)
}

type StudentSummary struct {
	User          domain.User           `json:"user"`
	Profile       domain.StudentProfile `json:"profile"`
	Applications  int                   `json:"applications_count"`
	Certificates  int                   `json:"certificates_count"`
}

type EvaluatorSummary struct {
	User           domain.User             `json:"user"`
	Profile        domain.EvaluatorProfile `json:"profile"`
	AssignedTracks []string                `json:"assigned_tracks"`
	CanEditTracks  []string                `json:"can_edit_tracks"`
}

type EvaluatorTrackView struct {
	Track          domain.InternshipTrack `json:"track"`
	CanEditContent bool                   `json:"can_edit_content"`
	StudentCount   int                    `json:"student_count"`
	PendingEvals   int                    `json:"pending_evaluations"`
}

type PaymentDetail struct {
	Order             domain.PaymentOrder        `json:"order"`
	Transaction       *domain.PaymentTransaction `json:"transaction,omitempty"`
	RefundRequest     *domain.RefundRequest      `json:"refund_request,omitempty"`
	RefundTransaction *domain.RefundTransaction  `json:"refund_transaction,omitempty"`
	ComplaintsCount   int                        `json:"complaints_count"`
	TrackTitle        string                     `json:"track_title"`
	TrackDomain       string                     `json:"track_domain,omitempty"`
	StudentName       string                     `json:"student_name"`
	StudentEmail      string                     `json:"student_email,omitempty"`
	ApplicationStatus string                     `json:"application_status,omitempty"`
}

type FileMeta struct {
	StorageKey       string
	OwnerID          string
	Category         string
	OriginalFilename string
	MimeType         string
	FileSizeBytes    int64
	IsPrivate        bool
}

type AdminAnalytics struct {
	TotalStudents        int     `json:"total_students"`
	ActiveStudents       int     `json:"active_students"`
	TotalTracks          int     `json:"total_tracks"`
	PublishedTracks      int     `json:"published_tracks"`
	PendingApplications  int     `json:"pending_applications"`
	AcceptedApplications int     `json:"accepted_applications"`
	RejectedApplications int     `json:"rejected_applications"`
	TotalRevenuePaise    int64   `json:"total_revenue_paise"`
	PendingPayments      int     `json:"pending_payments"`
	RefundsCount         int     `json:"refunds_count"`
	PendingEvaluations   int     `json:"pending_evaluations"`
	CertificatesIssued   int     `json:"certificates_issued"`
	CertificatesRevoked  int     `json:"certificates_revoked"`
}

// ClampPage enforces safe default page sizes (10 per page, max 50) and non-negative SQL offsets.
func ClampPage(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 10
	} else if limit > 50 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
