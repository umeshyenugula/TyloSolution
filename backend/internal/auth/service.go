package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/email"
	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("account is not active or email is unverified")
	ErrValidation         = errors.New("validation failed")
	ErrEmailExists        = errors.New("an account with this email already exists")
)

var phoneRegex = regexp.MustCompile(`^\+?[0-9\-\s]{7,20}$`)

// Service handles custom application-managed authentication (Argon2id + server sessions).
type Service struct {
	store database.Store
	cfg   *config.Config
	mail  email.Sender
	audit *audit.Service
}

func NewService(store database.Store, cfg *config.Config, mailSender email.Sender, auditSvc *audit.Service) *Service {
	return &Service{store: store, cfg: cfg, mail: mailSender, audit: auditSvc}
}

func (s *Service) shouldExposeTestToken() bool {
	return s.cfg.AppEnv == "testing" && strings.ToLower(strings.TrimSpace(s.cfg.EmailProvider)) != "resend"
}

func (s *Service) sendMail(to, subject, body string) {
	if s.mail == nil {
		return
	}
	if err := s.mail.Send(to, subject, body); err != nil {
		slog.Default().Error("email_delivery_failed", "to", to, "subject", subject, "error", err.Error())
	}
}

func (s *Service) sendMailTemplate(to, subject string, tpl email.Template) error {
	if s.mail == nil {
		return nil
	}
	if err := s.mail.SendTemplate(to, subject, tpl); err != nil {
		slog.Default().Error("email_delivery_failed", "to", to, "subject", subject, "error", err.Error())
		return err
	}
	return nil
}

// HashPassword hashes a plaintext password with Argon2id (64 MiB, 3 iterations, 2 threads).
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	const (
		memory      uint32 = 64 * 1024
		iterations  uint32 = 3
		parallelism uint8  = 2
		keyLen      uint32 = 32
	)
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, iterations, parallelism, b64Salt, b64Hash), nil
}

// VerifyPassword verifies a plaintext password against an Argon2id encoded hash in constant time.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("invalid hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("unsupported argon2 version")
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}
	computed := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(computed, expectedHash) == 1, nil
}

// HashToken produces a deterministic SHA-256 hex digest so raw tokens are never stored in the DB.
func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// GenerateOpaqueToken generates a cryptographically random 32-byte URL-safe token.
func GenerateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ValidateStrongPassword checks password length and complexity requirements.
func ValidateStrongPassword(pw string) error {
	if len(pw) < 10 || len(pw) > 128 {
		return fmt.Errorf("%w: password must be between 10 and 128 characters", ErrValidation)
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range pw {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return fmt.Errorf("%w: password must contain uppercase, lowercase, digit, and special character", ErrValidation)
	}
	return nil
}

type StudentRegisterInput struct {
	FullName              string `json:"full_name"`
	Email                 string `json:"email"`
	Phone                 string `json:"phone"`
	Password              string `json:"password"`
	ConfirmPassword       string `json:"confirm_password"`
	College               string `json:"college"`
	Degree                string `json:"degree"`
	Department            string `json:"department"`
	AcademicYear          string `json:"academic_year"`
	GraduationYear        int    `json:"graduation_year"`
	Country               string `json:"country"`
	State                 string `json:"state"`
	City                  string `json:"city"`
	LinkedInURL           string `json:"linkedin_url"`
	GitHubURL             string `json:"github_url"`
	PortfolioURL          string `json:"portfolio_url"`
	AcceptPrivacyPolicy   bool   `json:"accept_privacy_policy"`
	AcceptTermsConditions bool   `json:"accept_terms_conditions"`
}

type RegisterResult struct {
	User              domain.User `json:"user"`
	VerificationToken string      `json:"verification_token,omitempty"` // returned only in dev/testing for automated verification
}

func (s *Service) RegisterStudent(ctx context.Context, in StudentRegisterInput, ip, ua, reqID string) (*RegisterResult, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.FullName = strings.TrimSpace(in.FullName)
	in.Phone = strings.TrimSpace(in.Phone)

	if in.FullName == "" || in.College == "" || in.Degree == "" || in.Department == "" || in.AcademicYear == "" || in.Country == "" || in.State == "" || in.City == "" {
		return nil, fmt.Errorf("%w: all required profile fields must be provided", ErrValidation)
	}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return nil, fmt.Errorf("%w: invalid email address", ErrValidation)
	}
	if !phoneRegex.MatchString(in.Phone) {
		return nil, fmt.Errorf("%w: invalid phone number", ErrValidation)
	}
	if in.GraduationYear < 1980 || in.GraduationYear > 2100 {
		return nil, fmt.Errorf("%w: invalid graduation year", ErrValidation)
	}
	if in.Password != in.ConfirmPassword {
		return nil, fmt.Errorf("%w: passwords do not match", ErrValidation)
	}
	if err := ValidateStrongPassword(in.Password); err != nil {
		return nil, err
	}
	if !in.AcceptPrivacyPolicy || !in.AcceptTermsConditions {
		return nil, fmt.Errorf("%w: privacy policy and terms acceptance are mandatory", ErrValidation)
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	userID := uuid.NewString()
	u := domain.User{
		ID:            userID,
		Email:         in.Email,
		PasswordHash:  hash,
		Role:          domain.RoleStudent, // Role is ALWAYS hardcoded to STUDENT on public registration
		AccountStatus: domain.AccountPendingVerification,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	p := domain.StudentProfile{
		UserID:         userID,
		FullName:       in.FullName,
		Phone:          in.Phone,
		College:        strings.TrimSpace(in.College),
		Degree:         strings.TrimSpace(in.Degree),
		Department:     strings.TrimSpace(in.Department),
		AcademicYear:   strings.TrimSpace(in.AcademicYear),
		GraduationYear: in.GraduationYear,
		Country:        strings.TrimSpace(in.Country),
		State:          strings.TrimSpace(in.State),
		City:           strings.TrimSpace(in.City),
		LinkedInURL:    strings.TrimSpace(in.LinkedInURL),
		GitHubURL:      strings.TrimSpace(in.GitHubURL),
		PortfolioURL:   strings.TrimSpace(in.PortfolioURL),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.store.CreateStudentUser(ctx, u, p); err != nil {
		if errors.Is(err, database.ErrConflict) {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	// Record explicit consent versions for Privacy Policy & Terms
	policies, _ := s.store.ListActivePolicies(ctx)
	verMap := map[string]string{"PRIVACY_POLICY": "v1.0", "TERMS": "v1.0"}
	for _, pv := range policies {
		verMap[pv.PolicyType] = pv.Version
	}
	_ = s.store.RecordConsent(ctx, domain.UserConsent{
		ID: uuid.NewString(), UserID: userID, PolicyType: "PRIVACY_POLICY", PolicyVersion: verMap["PRIVACY_POLICY"],
		Purpose: "STUDENT_REGISTRATION", IPAddress: ip, UserAgent: ua, AcceptedAt: now,
	})
	_ = s.store.RecordConsent(ctx, domain.UserConsent{
		ID: uuid.NewString(), UserID: userID, PolicyType: "TERMS", PolicyVersion: verMap["TERMS"],
		Purpose: "STUDENT_REGISTRATION", IPAddress: ip, UserAgent: ua, AcceptedAt: now,
	})

	rawTok, err := GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	_ = s.store.CreateEmailVerificationToken(ctx, domain.OneTimeToken{
		ID:        uuid.NewString(),
		UserID:    userID,
		TokenHash: HashToken(rawTok),
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedAt: now,
	})

	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	s.sendMailTemplate(u.Email, "Verify your TyloSolution account", email.Template{
		Category:    "Student Registration",
		Heading:     "Verify Your Email Address",
		Greeting:    fmt.Sprintf("Hello %s,", p.FullName),
		Intro:       "Thank you for registering with TyloSolution. Verify your email address to activate your student account and access internship tracks.",
		Details:     [][2]string{{"Email", u.Email}, {"Role", "Student"}, {"Link Validity", "24 Hours"}},
		ActionLabel: "Verify Email Address",
		ActionURL:   verifyURL,
		Note:        "If you did not create a TyloSolution account, you can safely ignore this message.",
	})

	s.audit.Record(ctx, userID, string(domain.RoleStudent), "STUDENT_REGISTERED", "USER", userID, nil, map[string]any{"email": u.Email}, "Self registration", ip, reqID)

	res := &RegisterResult{User: u}
	if s.shouldExposeTestToken() {
		res.VerificationToken = rawTok
	}
	return res, nil
}

func (s *Service) VerifyEmail(ctx context.Context, rawToken, ip, reqID string) error {
	if strings.TrimSpace(rawToken) == "" {
		return fmt.Errorf("%w: token is required", ErrValidation)
	}
	tok, err := s.store.ConsumeEmailVerificationToken(ctx, HashToken(rawToken))
	if err != nil {
		return database.ErrAlreadyConsumed
	}
	if err := s.store.ActivateUserAndVerifyEmail(ctx, tok.UserID); err != nil {
		return err
	}
	s.audit.Record(ctx, tok.UserID, string(domain.RoleStudent), "EMAIL_VERIFIED", "USER", tok.UserID, nil, nil, "Email verified via token", ip, reqID)
	return nil
}

func (s *Service) ResendVerification(ctx context.Context, emailAddr string) (string, error) {
	u, err := s.store.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		// Return nil to prevent email enumeration
		return "", nil
	}
	if u.AccountStatus != domain.AccountPendingVerification {
		return "", nil
	}
	rawTok, err := GenerateOpaqueToken()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	_ = s.store.CreateEmailVerificationToken(ctx, domain.OneTimeToken{
		ID: uuid.NewString(), UserID: u.ID, TokenHash: HashToken(rawTok), ExpiresAt: now.Add(24 * time.Hour), CreatedAt: now,
	})
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	s.sendMailTemplate(u.Email, "Verify your TyloSolution account", email.Template{
		Category:    "Account Verification",
		Heading:     "New Verification Link Requested",
		Greeting:    "Hello,",
		Intro:       "You requested a fresh verification link for your TyloSolution student account. Open the link below to activate your access.",
		Details:     [][2]string{{"Email", u.Email}, {"Link Validity", "24 Hours"}},
		ActionLabel: "Verify Email Address",
		ActionURL:   verifyURL,
		Note:        "Previous unused verification tokens remain single-use. Ignore this email if you already verified your account.",
	})
	if s.shouldExposeTestToken() {
		return rawTok, nil
	}
	return "", nil
}

type LoginResult struct {
	User         domain.User      `json:"user"`
	Session      domain.AuthSession `json:"-"`
	RawToken     string           `json:"-"`
	DisplayName  string           `json:"display_name"`
}

func (s *Service) Login(ctx context.Context, emailAddr, password, expectedPortal, ip, ua, reqID string) (*LoginResult, error) {
	u, err := s.store.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	ok, err := VerifyPassword(password, u.PasswordHash)
	if err != nil || !ok {
		s.audit.Record(ctx, u.ID, string(u.Role), "LOGIN_FAILED", "USER", u.ID, nil, nil, "Invalid credentials", ip, reqID)
		return nil, ErrInvalidCredentials
	}
	if expectedPortal != "" && !strings.EqualFold(string(u.Role), expectedPortal) {
		return nil, ErrInvalidCredentials
	}
	if u.AccountStatus != domain.AccountActive {
		return nil, ErrAccountInactive
	}

	rawToken, err := GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sess := domain.AuthSession{
		ID:             uuid.NewString(),
		UserID:         u.ID,
		TokenHash:      HashToken(rawToken),
		CreatedAt:      now,
		ExpiresAt:      now.Add(s.cfg.SessionTTL),
		LastActivityAt: now,
		IPAddress:      ip,
		UserAgent:      ua,
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		return nil, err
	}

	displayName := s.GetDisplayName(ctx, u)
	s.audit.Record(ctx, u.ID, string(u.Role), "LOGIN_SUCCESS", "SESSION", sess.ID, nil, nil, "Authenticated session created", ip, reqID)
	return &LoginResult{User: *u, Session: sess, RawToken: rawToken, DisplayName: displayName}, nil
}

func (s *Service) GetDisplayName(ctx context.Context, u *domain.User) string {
	switch u.Role {
	case domain.RoleStudent:
		if p, err := s.store.GetStudentProfile(ctx, u.ID); err == nil {
			return p.FullName
		}
	case domain.RoleEvaluator:
		if p, err := s.store.GetEvaluatorProfile(ctx, u.ID); err == nil {
			return p.FullName
		}
	case domain.RoleAdmin:
		if p, err := s.store.GetAdminProfile(ctx, u.ID); err == nil {
			return p.FullName
		}
	}
	return u.Email
}

func (s *Service) Logout(ctx context.Context, sessionID, userID, role, ip, reqID string) error {
	if err := s.store.RevokeSession(ctx, sessionID); err != nil {
		return err
	}
	s.audit.Record(ctx, userID, role, "LOGOUT", "SESSION", sessionID, nil, nil, "User logged out", ip, reqID)
	return nil
}

func (s *Service) LogoutAll(ctx context.Context, userID, role, ip, reqID string) error {
	if err := s.store.RevokeAllUserSessions(ctx, userID); err != nil {
		return err
	}
	s.audit.Record(ctx, userID, role, "LOGOUT_ALL", "USER", userID, nil, nil, "All sessions revoked", ip, reqID)
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, emailAddr, ip, reqID string) (string, error) {
	u, err := s.store.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		// Generic response to avoid account enumeration
		return "", nil
	}
	rawTok, err := GenerateOpaqueToken()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	_ = s.store.CreatePasswordResetToken(ctx, domain.OneTimeToken{
		ID: uuid.NewString(), UserID: u.ID, TokenHash: HashToken(rawTok), ExpiresAt: now.Add(1 * time.Hour), CreatedAt: now,
	})
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	s.sendMailTemplate(u.Email, "TyloSolution Password Reset", email.Template{
		Category:    "Security Recovery",
		Heading:     "Reset Your Account Password",
		Greeting:    "Hello,",
		Intro:       "We received a password reset request for your TyloSolution account. Use the single-use button below to set a new strong password.",
		Details:     [][2]string{{"Account", u.Email}, {"Role", string(u.Role)}, {"Link Validity", "1 Hour · Single-Use"}},
		ActionLabel: "Reset Password",
		ActionURL:   resetURL,
		Note:        "If you did not request a password reset, no action is needed and your current password remains unchanged.",
	})
	s.audit.Record(ctx, u.ID, string(u.Role), "PASSWORD_RESET_REQUESTED", "USER", u.ID, nil, nil, "Password reset requested", ip, reqID)
	if s.shouldExposeTestToken() {
		return rawTok, nil
	}
	return "", nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword, confirmPassword, ip, reqID string) error {
	if newPassword != confirmPassword {
		return fmt.Errorf("%w: passwords do not match", ErrValidation)
	}
	if err := ValidateStrongPassword(newPassword); err != nil {
		return err
	}
	tok, err := s.store.ConsumePasswordResetToken(ctx, HashToken(rawToken))
	if err != nil {
		return database.ErrAlreadyConsumed
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.store.UpdateUserPassword(ctx, tok.UserID, hash); err != nil {
		return err
	}
	// Revoke all active sessions after password reset
	_ = s.store.RevokeAllUserSessions(ctx, tok.UserID)
	if u, err := s.store.GetUserByID(ctx, tok.UserID); err == nil {
		loginPath := "/student/login"
		if u.Role == domain.RoleEvaluator {
			loginPath = "/officer/login"
		}
		s.sendMailTemplate(u.Email, "Your TyloSolution password was changed", email.Template{
			Category:    "Security Alert",
			Heading:     "Password Updated Successfully",
			Greeting:    "Hello,",
			Intro:       "Your TyloSolution password was recently changed. For your security, all active sessions across devices have been revoked.",
			Details:     [][2]string{{"Account", u.Email}, {"Action", "Password Reset & Session Revocation"}},
			ActionLabel: "Sign In to Portal",
			ActionURL:   strings.TrimRight(s.cfg.AppURL, "/") + loginPath,
			Note:        "If you did not authorize this change, contact admissions@tylosolution.org immediately.",
		})
	}
	s.audit.Record(ctx, tok.UserID, "USER", "PASSWORD_RESET_COMPLETED", "USER", tok.UserID, nil, nil, "Password reset and sessions revoked", ip, reqID)
	return nil
}

type EvaluatorInviteResult struct {
	User            *domain.User
	InvitationToken string
	InviteURL       string
	EmailSent       bool
	EmailError      string
}

// CreateEvaluatorInvite allows an ADMIN to provision an evaluator and send an activation invitation.
func (s *Service) CreateEvaluatorInvite(ctx context.Context, adminID, emailAddr, fullName, phone, designation, bio, ip, reqID string) (*EvaluatorInviteResult, error) {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))
	if _, err := mail.ParseAddress(emailAddr); err != nil || strings.TrimSpace(fullName) == "" {
		return nil, fmt.Errorf("%w: valid email and full name required", ErrValidation)
	}
	// Temporary unusable random password until evaluator accepts invitation and sets their own
	tempSecret, _ := GenerateOpaqueToken()
	unusableHash, _ := HashPassword(tempSecret + "A1!")
	rawInvite, err := GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	userID := uuid.NewString()
	u := domain.User{
		ID: userID, Email: emailAddr, PasswordHash: unusableHash,
		Role: domain.RoleEvaluator, AccountStatus: domain.AccountPendingVerification,
		CreatedAt: now, UpdatedAt: now,
	}
	p := domain.EvaluatorProfile{
		UserID: userID, FullName: strings.TrimSpace(fullName), Phone: strings.TrimSpace(phone),
		Designation: strings.TrimSpace(designation), Bio: strings.TrimSpace(bio),
		CreatedAt: now, UpdatedAt: now,
	}
	inv := domain.OneTimeToken{
		ID: uuid.NewString(), UserID: userID, Email: emailAddr, Role: domain.RoleEvaluator,
		TokenHash: HashToken(rawInvite), InvitedBy: adminID, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now,
	}
	if err := s.store.CreateEvaluatorUser(ctx, u, p, inv); err != nil {
		if errors.Is(err, database.ErrConflict) {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	inviteURL := fmt.Sprintf("%s/officer/activate?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawInvite)
	mailErr := s.sendMailTemplate(emailAddr, "TyloSolution Evaluator Account Invitation", email.Template{
		Category:    "Officer Onboarding",
		Heading:     "Activate Your Evaluator Account",
		Greeting:    fmt.Sprintf("Hello %s,", p.FullName),
		Intro:       "An administrator has provisioned your TyloSolution Evaluation Officer account. Set your own strong password using the invitation link below.",
		Details:     [][2]string{{"Email", emailAddr}, {"Role", "Evaluation Officer"}, {"Designation", p.Designation}, {"Invitation Expiry", "72 Hours"}},
		ActionLabel: "Set Password & Activate",
		ActionURL:   inviteURL,
		Note:        "Passwords are never sent by email. Once activated, sign in at the Officer Login portal.",
	})
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "EVALUATOR_INVITED", "USER", userID, nil, map[string]any{"email": emailAddr, "email_sent": mailErr == nil}, "Evaluator account provisioned", ip, reqID)

	res := &EvaluatorInviteResult{
		User:      &u,
		EmailSent: mailErr == nil,
	}
	if mailErr != nil {
		res.EmailError = mailErr.Error()
	}
	if s.shouldExposeTestToken() || (mailErr != nil && s.cfg.AppEnv != "production") {
		res.InvitationToken = rawInvite
		res.InviteURL = inviteURL
	}
	return res, nil
}

// ResendEvaluatorInvite generates a fresh single-use activation link and dispatches an email for a pending evaluator.
func (s *Service) ResendEvaluatorInvite(ctx context.Context, adminID, evaluatorID, ip, reqID string) (*EvaluatorInviteResult, error) {
	u, err := s.store.GetUserByID(ctx, evaluatorID)
	if err != nil || u.Role != domain.RoleEvaluator {
		return nil, ErrValidation
	}
	if u.AccountStatus == domain.AccountActive {
		return nil, fmt.Errorf("%w: evaluator account is already active", ErrValidation)
	}
	p, err := s.store.GetEvaluatorProfile(ctx, evaluatorID)
	fullName := "Evaluation Officer"
	designation := "Track Evaluator"
	if err == nil && p != nil {
		if p.FullName != "" {
			fullName = p.FullName
		}
		if p.Designation != "" {
			designation = p.Designation
		}
	}
	rawInvite, err := GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	inv := domain.OneTimeToken{
		ID: uuid.NewString(), UserID: u.ID, Email: u.Email, Role: domain.RoleEvaluator,
		TokenHash: HashToken(rawInvite), InvitedBy: adminID, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now,
	}
	if err := s.store.ReplaceAccountInvitation(ctx, inv); err != nil {
		return nil, err
	}
	inviteURL := fmt.Sprintf("%s/officer/activate?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawInvite)
	mailErr := s.sendMailTemplate(u.Email, "TyloSolution Evaluator Account Invitation (Resent)", email.Template{
		Category:    "Officer Onboarding",
		Heading:     "Activate Your Evaluator Account",
		Greeting:    fmt.Sprintf("Hello %s,", fullName),
		Intro:       "A fresh invitation link has been issued for your TyloSolution Evaluation Officer account. Set your password using the link below.",
		Details:     [][2]string{{"Email", u.Email}, {"Role", "Evaluation Officer"}, {"Designation", designation}, {"Invitation Expiry", "72 Hours"}},
		ActionLabel: "Set Password & Activate",
		ActionURL:   inviteURL,
		Note:        "Previous invitation links have been invalidated. Once activated, sign in at the Officer Login portal.",
	})
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "EVALUATOR_INVITE_RESENT", "USER", u.ID, nil, map[string]any{"email": u.Email, "email_sent": mailErr == nil}, "Evaluator invitation re-dispatched", ip, reqID)

	res := &EvaluatorInviteResult{
		User:      u,
		EmailSent: mailErr == nil,
	}
	if mailErr != nil {
		res.EmailError = mailErr.Error()
	}
	if s.shouldExposeTestToken() || (mailErr != nil && s.cfg.AppEnv != "production") {
		res.InvitationToken = rawInvite
		res.InviteURL = inviteURL
	}
	return res, nil
}

// AcceptEvaluatorInvite lets an invited evaluator set their own password and activate their account.
func (s *Service) AcceptEvaluatorInvite(ctx context.Context, rawToken, password, confirmPassword, ip, reqID string) error {
	if password != confirmPassword {
		return fmt.Errorf("%w: passwords do not match", ErrValidation)
	}
	if err := ValidateStrongPassword(password); err != nil {
		return err
	}
	inv, err := s.store.GetInvitationByTokenHash(ctx, HashToken(rawToken))
	if err != nil {
		return database.ErrAlreadyConsumed
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	if err := s.store.UpdateUserPassword(ctx, inv.UserID, hash); err != nil {
		return err
	}
	if err := s.store.ActivateUserAndVerifyEmail(ctx, inv.UserID); err != nil {
		return err
	}
	_ = s.store.MarkInvitationAccepted(ctx, inv.ID)
	s.audit.Record(ctx, inv.UserID, string(domain.RoleEvaluator), "EVALUATOR_ACTIVATED", "USER", inv.UserID, nil, nil, "Evaluator accepted invitation", ip, reqID)
	return nil
}

// CreateAdmin provisions an administrator explicitly (via CLI bootstrap or authorized admin workflow).
func (s *Service) CreateAdmin(ctx context.Context, actorID, emailAddr, fullName, designation, password string) (*domain.User, error) {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))
	if _, err := mail.ParseAddress(emailAddr); err != nil || strings.TrimSpace(fullName) == "" {
		return nil, fmt.Errorf("%w: valid email and full name required", ErrValidation)
	}
	if err := ValidateStrongPassword(password); err != nil {
		return nil, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	userID := uuid.NewString()
	u := domain.User{
		ID: userID, Email: emailAddr, PasswordHash: hash,
		Role: domain.RoleAdmin, AccountStatus: domain.AccountActive,
		EmailVerifiedAt: &now, CreatedAt: now, UpdatedAt: now,
	}
	if designation == "" {
		designation = "System Administrator"
	}
	p := domain.AdminProfile{
		UserID: userID, FullName: strings.TrimSpace(fullName), Designation: designation, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.CreateAdminUser(ctx, u, p); err != nil {
		if errors.Is(err, database.ErrConflict) {
			return nil, ErrEmailExists
		}
		return nil, err
	}
	s.audit.Record(ctx, actorID, "SYSTEM_CLI", "ADMIN_CREATED", "USER", userID, nil, map[string]any{"email": emailAddr}, "Privileged admin account created", "127.0.0.1", "cli")
	return &u, nil
}
