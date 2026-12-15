package domain

import "time"

// Role constants enforce strict RBAC boundaries across API and DB layers.
type Role string

const (
	RoleStudent   Role = "STUDENT"
	RoleEvaluator Role = "EVALUATOR"
	RoleAdmin     Role = "ADMIN"
)

type AccountStatus string

const (
	AccountPendingVerification AccountStatus = "PENDING_VERIFICATION"
	AccountActive              AccountStatus = "ACTIVE"
	AccountSuspended           AccountStatus = "SUSPENDED"
	AccountDeactivated         AccountStatus = "DEACTIVATED"
)

type TrackStatus string

const (
	TrackDraft            TrackStatus = "DRAFT"
	TrackPublished        TrackStatus = "PUBLISHED"
	TrackEnrollmentClosed TrackStatus = "ENROLLMENT_CLOSED"
	TrackInProgress       TrackStatus = "IN_PROGRESS"
	TrackCompleted        TrackStatus = "COMPLETED"
	TrackArchived         TrackStatus = "ARCHIVED"
)

type PaymentPolicy string

const (
	PolicyPaymentBeforeReview    PaymentPolicy = "PAYMENT_BEFORE_REVIEW"
	PolicyPaymentAfterAcceptance PaymentPolicy = "PAYMENT_AFTER_ACCEPTANCE"
	PolicyExemptionAllowed       PaymentPolicy = "EXEMPTION_ALLOWED"
)

type ApplicationStatus string

const (
	AppDraft             ApplicationStatus = "DRAFT"
	AppSubmitted         ApplicationStatus = "SUBMITTED"
	AppPaymentPending    ApplicationStatus = "PAYMENT_PENDING"
	AppPaymentSuccessful ApplicationStatus = "PAYMENT_SUCCESSFUL"
	AppUnderReview       ApplicationStatus = "UNDER_REVIEW"
	AppAccepted          ApplicationStatus = "ACCEPTED"
	AppRejected          ApplicationStatus = "REJECTED"
	AppWaitlisted        ApplicationStatus = "WAITLISTED"
	AppWithdrawn         ApplicationStatus = "WITHDRAWN"
	AppCancelled         ApplicationStatus = "CANCELLED"
)

type ModuleProgressStatus string

const (
	ModuleLocked     ModuleProgressStatus = "LOCKED"
	ModuleNotStarted ModuleProgressStatus = "NOT_STARTED"
	ModuleInProgress ModuleProgressStatus = "IN_PROGRESS"
	ModuleCompleted  ModuleProgressStatus = "COMPLETED"
)

type SubmissionStatus string

const (
	SubNotSubmitted         SubmissionStatus = "NOT_SUBMITTED"
	SubSubmitted            SubmissionStatus = "SUBMITTED"
	SubUnderEvaluation      SubmissionStatus = "UNDER_EVALUATION"
	SubEvaluated            SubmissionStatus = "EVALUATED"
	SubResubmissionRequired SubmissionStatus = "RESUBMISSION_REQUIRED"
	SubResubmitted          SubmissionStatus = "RESUBMITTED"
	SubApproved             SubmissionStatus = "APPROVED"
)

type PaymentStatus string

const (
	PayCreated           PaymentStatus = "CREATED"
	PayPending           PaymentStatus = "PENDING"
	PayAuthorized        PaymentStatus = "AUTHORIZED"
	PayCaptured          PaymentStatus = "CAPTURED"
	PayFailed            PaymentStatus = "FAILED"
	PayRefunded          PaymentStatus = "REFUNDED"
	PayPartiallyRefunded PaymentStatus = "PARTIALLY_REFUNDED"
	PayDisputed          PaymentStatus = "DISPUTED"
)

type AchievementLevel string

const (
	AchievementDiamond      AchievementLevel = "DIAMOND"
	AchievementGold         AchievementLevel = "GOLD"
	AchievementSilver       AchievementLevel = "SILVER"
	AchievementBronze       AchievementLevel = "BRONZE"
	AchievementNotQualified AchievementLevel = "NOT_QUALIFIED"
)

type CertificateStatus string

const (
	CertValid      CertificateStatus = "VALID"
	CertRevoked    CertificateStatus = "REVOKED"
	CertSuperseded CertificateStatus = "SUPERSEDED"
	CertNotFound   CertificateStatus = "NOT_FOUND"
)

type User struct {
	ID              string        `json:"id"`
	Email           string        `json:"email"`
	PasswordHash    string        `json:"-"`
	Role            Role          `json:"role"`
	AccountStatus   AccountStatus `json:"account_status"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type StudentProfile struct {
	UserID         string    `json:"user_id"`
	FullName       string    `json:"full_name"`
	Phone          string    `json:"phone"`
	College        string    `json:"college"`
	Degree         string    `json:"degree"`
	Department     string    `json:"department"`
	AcademicYear   string    `json:"academic_year"`
	GraduationYear int       `json:"graduation_year"`
	Country        string    `json:"country"`
	State          string    `json:"state"`
	City           string    `json:"city"`
	ProfileImage   string    `json:"profile_image,omitempty"`
	ResumePath     string    `json:"resume_path,omitempty"`
	LinkedInURL    string    `json:"linkedin_url,omitempty"`
	GitHubURL      string    `json:"github_url,omitempty"`
	PortfolioURL   string    `json:"portfolio_url,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type EvaluatorProfile struct {
	UserID      string    `json:"user_id"`
	FullName    string    `json:"full_name"`
	Phone       string    `json:"phone"`
	Designation string    `json:"designation"`
	Bio         string    `json:"bio"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AdminProfile struct {
	UserID      string    `json:"user_id"`
	FullName    string    `json:"full_name"`
	Designation string    `json:"designation"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuthSession struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	TokenHash      string     `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	LastActivityAt time.Time  `json:"last_activity_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	IPAddress      string     `json:"ip_address"`
	UserAgent      string     `json:"user_agent"`
}

type OneTimeToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Email     string     `json:"email,omitempty"`
	Role      Role       `json:"role,omitempty"`
	TokenHash string     `json:"-"`
	InvitedBy string     `json:"invited_by,omitempty"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type InternshipTrack struct {
	ID                  string        `json:"id"`
	Title               string        `json:"title"`
	Slug                string        `json:"slug"`
	Domain              string        `json:"domain"`
	ShortDescription    string        `json:"short_description"`
	Description         string        `json:"description"`
	BannerPath          string        `json:"banner_path"`
	EnrollmentPricePaise int64        `json:"enrollment_price_paise"`
	Currency            string        `json:"currency"`
	DurationLabel       string        `json:"duration_label"`
	DurationWeeks       int           `json:"duration_weeks"`
	StartDate           time.Time     `json:"start_date"`
	EndDate             time.Time     `json:"end_date"`
	ApplicationDeadline time.Time     `json:"application_deadline"`
	Eligibility         string        `json:"eligibility"`
	Prerequisites       string        `json:"prerequisites"`
	LearningOutcomes    []string      `json:"learning_outcomes"`
	AvailableSeats      *int          `json:"available_seats,omitempty"`
	PaymentPolicy       PaymentPolicy `json:"payment_policy"`
	RefundPolicySummary string        `json:"refund_policy_summary"`
	Status              TrackStatus   `json:"status"`
	IsFeatured          bool          `json:"is_featured"`
	CreatedBy           string        `json:"created_by,omitempty"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
	Topics              []TrackTopic  `json:"topics,omitempty"`
}

type TrackTopic struct {
	ID           string    `json:"id"`
	TrackID      string    `json:"track_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	DisplayOrder int       `json:"display_order"`
	CreatedAt    time.Time `json:"created_at"`
}

type TrackEvaluator struct {
	ID             string     `json:"id"`
	TrackID        string     `json:"track_id"`
	EvaluatorID    string     `json:"evaluator_id"`
	CanEditContent bool       `json:"can_edit_content"`
	AssignedBy     string     `json:"assigned_by"`
	AssignedAt     time.Time  `json:"assigned_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
}

type TrackApplication struct {
	ID                   string            `json:"id"`
	TrackID              string            `json:"track_id"`
	StudentID            string            `json:"student_id"`
	Status               ApplicationStatus `json:"status"`
	EligibilityConfirmed bool              `json:"eligibility_confirmed"`
	StatementOfPurpose   string            `json:"statement_of_purpose"`
	PaymentExempt        bool              `json:"payment_exempt"`
	ExemptionReason      string            `json:"exemption_reason"`
	AdminNotes           string            `json:"admin_notes"`
	AllowReapply         bool              `json:"allow_reapply"`
	ReviewedBy           string            `json:"reviewed_by,omitempty"`
	ReviewedAt           *time.Time        `json:"reviewed_at,omitempty"`
	SubmittedAt          time.Time         `json:"submitted_at"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
	TrackTitle           string            `json:"track_title,omitempty"`
	StudentName          string            `json:"student_name,omitempty"`
	StudentEmail         string            `json:"student_email,omitempty"`
}

type OfferLetter struct {
	ID             string    `json:"id"`
	ApplicationID  string    `json:"application_id"`
	StudentID      string    `json:"student_id"`
	TrackID        string    `json:"track_id"`
	OfferReference string    `json:"offer_reference"`
	Version        int       `json:"version"`
	StorageKey     string    `json:"storage_key"`
	IssuedBy       string    `json:"issued_by"`
	IssuedAt       time.Time `json:"issued_at"`
	TermsSnapshot  string    `json:"terms_snapshot"`
}

type CourseModule struct {
	ID                   string           `json:"id"`
	TrackID              string           `json:"track_id"`
	Title                string           `json:"title"`
	Description          string           `json:"description"`
	ContentHTML          string           `json:"content_html"`
	LearningObjectives   []string         `json:"learning_objectives"`
	EstimatedMinutes     int              `json:"estimated_minutes"`
	DisplayOrder         int              `json:"display_order"`
	IsRequired           bool             `json:"is_required"`
	PrerequisiteModuleID *string          `json:"prerequisite_module_id,omitempty"`
	Version              int              `json:"version"`
	IsArchived           bool             `json:"is_archived"`
	CreatedBy            string           `json:"created_by,omitempty"`
	CreatedAt            time.Time        `json:"created_at"`
	UpdatedAt            time.Time        `json:"updated_at"`
	Resources            []ModuleResource `json:"resources,omitempty"`
}

type ModuleResource struct {
	ID            string    `json:"id"`
	ModuleID      string    `json:"module_id"`
	Title         string    `json:"title"`
	ResourceType  string    `json:"resource_type"`
	StorageKey    string    `json:"storage_key,omitempty"`
	ExternalURL   string    `json:"external_url,omitempty"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	MimeType      string    `json:"mime_type"`
	DisplayOrder  int       `json:"display_order"`
	CreatedAt     time.Time `json:"created_at"`
}

type ModuleProgress struct {
	ID                     string               `json:"id"`
	ModuleID               string               `json:"module_id"`
	StudentID              string               `json:"student_id"`
	Status                 ModuleProgressStatus `json:"status"`
	FirstAccessedAt        *time.Time           `json:"first_accessed_at,omitempty"`
	LastAccessedAt         *time.Time           `json:"last_accessed_at,omitempty"`
	AccessCount            int                  `json:"access_count"`
	CompletedAt            *time.Time           `json:"completed_at,omitempty"`
	CompletedModuleVersion *int                 `json:"completed_module_version,omitempty"`
}

type Assignment struct {
	ID                   string              `json:"id"`
	TrackID              string              `json:"track_id"`
	AssignmentNumber     int                 `json:"assignment_number"`
	Title                string              `json:"title"`
	Description          string              `json:"description"`
	Instructions         string              `json:"instructions"`
	MaxMarks             float64             `json:"max_marks"`
	PassingMarks         float64             `json:"passing_marks"`
	Deadline             time.Time           `json:"deadline"`
	SubmissionFormat     string              `json:"submission_format"`
	AllowedFileTypes     []string            `json:"allowed_file_types"`
	MaxFileSizeBytes     int64               `json:"max_file_size_bytes"`
	ReferenceMaterialKey string              `json:"reference_material_key,omitempty"`
	AllowResubmission    bool                `json:"allow_resubmission"`
	IsMandatory          bool                `json:"is_mandatory"`
	IsActive             bool                `json:"is_active"`
	CreatedBy            string              `json:"created_by,omitempty"`
	CreatedAt            time.Time           `json:"created_at"`
	UpdatedAt            time.Time           `json:"updated_at"`
	Rubrics              []AssignmentRubric  `json:"rubrics,omitempty"`
}

type AssignmentRubric struct {
	ID           string  `json:"id"`
	AssignmentID string  `json:"assignment_id"`
	Criterion    string  `json:"criterion"`
	Description  string  `json:"description"`
	MaxMarks     float64 `json:"max_marks"`
	IsMandatory  bool    `json:"is_mandatory"`
	DisplayOrder int     `json:"display_order"`
}

type AssignmentSubmission struct {
	ID            string           `json:"id"`
	AssignmentID  string           `json:"assignment_id"`
	StudentID     string           `json:"student_id"`
	Version       int              `json:"version"`
	Description   string           `json:"description"`
	SubmissionURL string           `json:"submission_url,omitempty"`
	Status        SubmissionStatus `json:"status"`
	IsLatest      bool             `json:"is_latest"`
	SubmittedAt   time.Time        `json:"submitted_at"`
	CreatedAt     time.Time        `json:"created_at"`
	Files         []SubmissionFile `json:"files,omitempty"`
	StudentName   string           `json:"student_name,omitempty"`
	TrackID       string           `json:"track_id,omitempty"`
	AssignmentTitle string         `json:"assignment_title,omitempty"`
}

type SubmissionFile struct {
	ID               string    `json:"id"`
	SubmissionID     string    `json:"submission_id"`
	OriginalFilename string    `json:"original_filename"`
	StorageKey       string    `json:"storage_key"`
	MimeType         string    `json:"mime_type"`
	FileSizeBytes    int64     `json:"file_size_bytes"`
	SHA256Checksum   string    `json:"sha256_checksum"`
	UploadedAt       time.Time `json:"uploaded_at"`
}

type AssignmentEvaluation struct {
	ID               string             `json:"id"`
	SubmissionID     string             `json:"submission_id"`
	AssignmentID     string             `json:"assignment_id"`
	StudentID        string             `json:"student_id"`
	EvaluatorID      string             `json:"evaluator_id"`
	MarksAwarded     float64            `json:"marks_awarded"`
	MaxMarksSnapshot float64            `json:"max_marks_snapshot"`
	Feedback         string             `json:"feedback"`
	RubricScores     []RubricScoreInput `json:"rubric_scores,omitempty"`
	Status           SubmissionStatus   `json:"status"`
	Version          int                `json:"version"`
	IsOfficial       bool               `json:"is_official"`
	IsOverride       bool               `json:"is_override"`
	OverrideReason   string             `json:"override_reason,omitempty"`
	EvaluatedAt      time.Time          `json:"evaluated_at"`
}

type RubricScoreInput struct {
	Criterion string  `json:"criterion"`
	Marks     float64 `json:"marks"`
}

type EvaluationHistory struct {
	ID            string    `json:"id"`
	EvaluationID  string    `json:"evaluation_id"`
	SubmissionID  string    `json:"submission_id"`
	AssignmentID  string    `json:"assignment_id"`
	StudentID     string    `json:"student_id"`
	ActorID       string    `json:"actor_id"`
	ActorRole     Role      `json:"actor_role"`
	PreviousMarks *float64  `json:"previous_marks,omitempty"`
	NewMarks      float64   `json:"new_marks"`
	Feedback      string    `json:"feedback"`
	ActionType    string    `json:"action_type"`
	Reason        string    `json:"reason"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
}

type PaymentOrder struct {
	ID              string        `json:"id"`
	ApplicationID   string        `json:"application_id"`
	StudentID       string        `json:"student_id"`
	TrackID         string        `json:"track_id"`
	RazorpayOrderID string        `json:"razorpay_order_id"`
	AmountPaise     int64         `json:"amount_paise"`
	Currency        string        `json:"currency"`
	Status          PaymentStatus `json:"status"`
	ReceiptNumber   string        `json:"receipt_number"`
	ConsentAccepted bool          `json:"consent_accepted"`
	ConsentVersion  string        `json:"consent_version"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type PaymentTransaction struct {
	ID                string        `json:"id"`
	OrderID           string        `json:"order_id"`
	StudentID         string        `json:"student_id"`
	TrackID           string        `json:"track_id"`
	RazorpayOrderID   string        `json:"razorpay_order_id"`
	RazorpayPaymentID string        `json:"razorpay_payment_id"`
	RazorpaySignature string        `json:"-"`
	AmountPaise       int64         `json:"amount_paise"`
	Currency          string        `json:"currency"`
	Status            PaymentStatus `json:"status"`
	GatewayMethod     string        `json:"gateway_method"`
	VerifiedAt        *time.Time    `json:"verified_at,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
}

type RefundRequest struct {
	ID                   string     `json:"id"`
	TransactionID        string     `json:"transaction_id"`
	OrderID              string     `json:"order_id"`
	StudentID            string     `json:"student_id"`
	RequestedAmountPaise int64      `json:"requested_amount_paise"`
	Reason               string     `json:"reason"`
	Status               string     `json:"status"`
	ReviewedBy           string     `json:"reviewed_by,omitempty"`
	ReviewReason         string     `json:"review_reason,omitempty"`
	ReviewedAt           *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
}

type RefundTransaction struct {
	ID               string     `json:"id"`
	RefundRequestID  string     `json:"refund_request_id"`
	TransactionID    string     `json:"transaction_id"`
	RazorpayRefundID string     `json:"razorpay_refund_id"`
	AmountPaise      int64      `json:"amount_paise"`
	Status           string     `json:"status"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type CertificateConfig struct {
	ID                             string    `json:"id"`
	TrackID                        *string   `json:"track_id,omitempty"`
	DiamondMin                     float64   `json:"diamond_min"`
	GoldMin                        float64   `json:"gold_min"`
	SilverMin                      float64   `json:"silver_min"`
	BronzeMin                      float64   `json:"bronze_min"`
	MinPassingPercentage           float64   `json:"min_passing_percentage"`
	RequireAllMandatoryModules     bool      `json:"require_all_mandatory_modules"`
	RequireAllMandatoryAssignments bool      `json:"require_all_mandatory_assignments"`
	UpdatedBy                      string    `json:"updated_by,omitempty"`
	UpdatedAt                      time.Time `json:"updated_at"`
}

type Certificate struct {
	ID                    string            `json:"id"`
	CID                   string            `json:"cid"`
	StudentID             string            `json:"student_id"`
	TrackID               string            `json:"track_id"`
	ApplicationID         string            `json:"application_id"`
	StudentNameSnapshot   string            `json:"student_name_snapshot"`
	TrackTitleSnapshot    string            `json:"track_title_snapshot"`
	DurationSnapshot      string            `json:"duration_snapshot"`
	FinalPercentage       float64           `json:"final_percentage"`
	AchievementLevel      AchievementLevel  `json:"achievement_level"`
	Status                CertificateStatus `json:"status"`
	IsEarlyOverride       bool              `json:"is_early_override"`
	EarlyOverrideReason   string            `json:"early_override_reason,omitempty"`
	OutstandingConditions []string          `json:"outstanding_conditions,omitempty"`
	IssuedBy              string            `json:"issued_by"`
	IssuedAt              time.Time         `json:"issued_at"`
	StorageKey            string            `json:"storage_key"`
	VerificationURL       string            `json:"verification_url"`
	Version               int               `json:"version"`
	SupersededByID        *string           `json:"superseded_by_id,omitempty"`
}

type PublicCertificateView struct {
	CID               string            `json:"cid"`
	Status            CertificateStatus `json:"status"`
	StudentName       string            `json:"student_name,omitempty"`
	TrackTitle        string            `json:"track_title,omitempty"`
	Duration          string            `json:"duration,omitempty"`
	AchievementLevel  AchievementLevel  `json:"achievement_level,omitempty"`
	IssueDate         *time.Time        `json:"issue_date,omitempty"`
	Issuer            string            `json:"issuer"`
	VerificationRef   string            `json:"verification_reference"`
	RevocationReason  string            `json:"revocation_reason,omitempty"`
	RevokedAt         *time.Time        `json:"revoked_at,omitempty"`
}

type PolicyVersion struct {
	ID              string    `json:"id"`
	PolicyType      string    `json:"policy_type"`
	Title           string    `json:"title"`
	Version         string    `json:"version"`
	ContentMarkdown string    `json:"content_markdown"`
	EffectiveFrom   time.Time `json:"effective_from"`
	IsActive        bool      `json:"is_active"`
}

type UserConsent struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	PolicyType    string    `json:"policy_type"`
	PolicyVersion string    `json:"policy_version"`
	Purpose       string    `json:"purpose"`
	IPAddress     string    `json:"ip_address"`
	UserAgent     string    `json:"user_agent"`
	AcceptedAt    time.Time `json:"accepted_at"`
}

type DataAccessRequest struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	RequestType string     `json:"request_type"`
	Details     string     `json:"details"`
	Status      string     `json:"status"`
	AdminNotes  string     `json:"admin_notes,omitempty"`
	HandledBy   string     `json:"handled_by,omitempty"`
	HandledAt   *time.Time `json:"handled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AuditLog struct {
	ID         string         `json:"id"`
	ActorID    string         `json:"actor_id,omitempty"`
	ActorRole  string         `json:"actor_role"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	OldValues  map[string]any `json:"old_values,omitempty"`
	NewValues  map[string]any `json:"new_values,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	IPAddress  string         `json:"ip_address,omitempty"`
	RequestID  string         `json:"request_id,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

type CMSContent struct {
	SectionKey  string         `json:"section_key"`
	Title       string         `json:"title"`
	Content     map[string]any `json:"content"`
	IsPublished bool           `json:"is_published"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ContactEnquiry struct {
	ID        string    `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ScoreSummary struct {
	TrackID                   string           `json:"track_id"`
	StudentID                 string           `json:"student_id"`
	TotalModules              int              `json:"total_modules"`
	CompletedModules          int              `json:"completed_modules"`
	MandatoryModulesTotal     int              `json:"mandatory_modules_total"`
	MandatoryModulesCompleted int              `json:"mandatory_modules_completed"`
	TotalAssignments          int              `json:"total_assignments"`
	SubmittedAssignments      int              `json:"submitted_assignments"`
	EvaluatedAssignments      int              `json:"evaluated_assignments"`
	MandatoryAssignmentsTotal int              `json:"mandatory_assignments_total"`
	MandatoryEvaluated        int              `json:"mandatory_evaluated"`
	EarnedMarks               float64          `json:"earned_marks"`
	MaxMarks                  float64          `json:"max_marks"`
	FinalPercentage           float64          `json:"final_percentage"`
	AchievementLevel          AchievementLevel `json:"achievement_level"`
	CertificateEligible       bool             `json:"certificate_eligible"`
	IneligibilityReasons      []string         `json:"ineligibility_reasons"`
}

type PaymentComplaint struct {
	ID                  string     `json:"id"`
	ComplaintRef        string     `json:"complaint_ref"`
	StudentID           string     `json:"student_id"`
	OrderID             *string    `json:"order_id,omitempty"`
	TransactionID       *string    `json:"transaction_id,omitempty"`
	Category            string     `json:"category"`
	Subject             string     `json:"subject"`
	Description         string     `json:"description"`
	GatewayReference    string     `json:"gateway_reference,omitempty"`
	AmountDisputedPaise int64      `json:"amount_disputed_paise"`
	Status              string     `json:"status"`
	AdminNotes          string     `json:"admin_notes,omitempty"`
	ResolutionSummary   string     `json:"resolution_summary,omitempty"`
	HandledBy           string     `json:"handled_by,omitempty"`
	ResolvedAt          *time.Time `json:"resolved_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

	// Hydrated presentation fields
	StudentName     string `json:"student_name,omitempty"`
	StudentEmail    string `json:"student_email,omitempty"`
	RazorpayOrderID string `json:"razorpay_order_id,omitempty"`
	ReceiptNumber   string `json:"receipt_number,omitempty"`
	TrackTitle      string `json:"track_title,omitempty"`
}
