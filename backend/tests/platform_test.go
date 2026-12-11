package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tylosolution/platform/internal/auth"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/logger"
	"github.com/tylosolution/platform/internal/middleware"
	"github.com/tylosolution/platform/internal/scoring"
	"github.com/tylosolution/platform/internal/server"
	"github.com/tylosolution/platform/internal/storage"
)

type testHarness struct {
	app   *server.App
	store *database.MemStore
	srv   http.Handler
}

func newHarness(t *testing.T) *testHarness {
	t.Helper()
	tmpDir := t.TempDir()
	cfg := &config.Config{
		AppEnv:                "testing",
		AppURL:                "http://localhost:5173",
		FrontendOrigin:        "http://localhost:5173",
		SessionSecret:         "test-session-secret-32-chars-minimum-length",
		CSRFSecret:            "test-csrf-secret-32-chars-minimum-length",
		CookieSecure:          false,
		CookieSameSite:        "Lax",
		SessionTTL:            24 * time.Hour,
		SessionIdleTimeout:    2 * time.Hour,
		EmailProvider:         "log",
		RazorpayKeyID:         "rzp_test_tylo123",
		RazorpayKeySecret:     "rzp_secret_for_tests_123456",
		RazorpayWebhookSecret: "rzp_webhook_secret_123456",
		StorageLocalRoot:      tmpDir,
		PublicVerifyBaseURL:   "http://localhost:5173/verify",
		MaxUploadBytes:        5 << 20,
	}
	store := database.NewMemStore()
	log := logger.New("testing")
	stor, err := storage.NewAdapter(cfg)
	if err != nil {
		t.Fatalf("storage init: %v", err)
	}
	app := server.NewApp(cfg, log, store, stor, email.NewAdapter(cfg, log))
	return &testHarness{app: app, store: store, srv: app.Router()}
}

func (h *testHarness) doJSON(method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
		if c.Name == middleware.CSRFCookieName {
			req.Header.Set(middleware.CSRFHeaderName, c.Value)
		}
	}
	rr := httptest.NewRecorder()
	h.srv.ServeHTTP(rr, req)
	return rr
}

func registerAndVerifyStudent(t *testing.T, h *testHarness, emailAddr, password string) (string, []*http.Cookie) {
	t.Helper()
	rr := h.doJSON("POST", "/api/v1/auth/register", map[string]any{
		"full_name": "Aarav Sharma", "email": emailAddr, "phone": "+919876543210",
		"password": password, "confirm_password": password,
		"college": "NIT Surathkal", "degree": "B.Tech", "department": "CSE",
		"academic_year": "3rd Year", "graduation_year": 2027,
		"country": "India", "state": "Karnataka", "city": "Mangaluru",
		"accept_privacy_policy": true, "accept_terms_conditions": true,
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", rr.Code, rr.Body.String())
	}
	var env struct {
		Data struct {
			User              domain.User `json:"user"`
			VerificationToken string      `json:"verification_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &env)
	if env.Data.User.Role != domain.RoleStudent {
		t.Fatalf("expected STUDENT role, got %s", env.Data.User.Role)
	}

	vrr := h.doJSON("POST", "/api/v1/auth/verify-email", map[string]string{"token": env.Data.VerificationToken})
	if vrr.Code != http.StatusOK {
		t.Fatalf("expected 200 on email verify, got %d", vrr.Code)
	}

	lrr := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": emailAddr, "password": password, "portal": "STUDENT",
	})
	if lrr.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", lrr.Code, lrr.Body.String())
	}
	return env.Data.User.ID, lrr.Result().Cookies()
}

func TestAuthenticationAndSecurity(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	// AUTH-001, AUTH-006, AUTH-008
	uid, cookies := registerAndVerifyStudent(t, h, "aarav@student.edu", "StrongPass#2026")

	// AUTH-005: Argon2id hash stored, never plaintext
	u, err := h.store.GetUserByID(ctx, uid)
	if err != nil || u.PasswordHash == "StrongPass#2026" || !bytes.HasPrefix([]byte(u.PasswordHash), []byte("$argon2id$")) {
		t.Fatalf("AUTH-005 failed: invalid password hash")
	}

	// AUTH-016: Session token stored as hash, not raw cookie value
	var rawSession string
	for _, c := range cookies {
		if c.Name == middleware.SessionCookieName {
			rawSession = c.Value
		}
	}
	if rawSession == "" {
		t.Fatalf("expected session cookie")
	}
	if _, err := h.store.GetSessionByTokenHash(ctx, rawSession); err == nil {
		t.Fatalf("AUTH-016 failed: raw token must not match stored hash")
	}
	if _, err := h.store.GetSessionByTokenHash(ctx, auth.HashToken(rawSession)); err != nil {
		t.Fatalf("AUTH-016 failed: hashed session not found")
	}

	// AUTH-002: Duplicate email rejected
	dup := h.doJSON("POST", "/api/v1/auth/register", map[string]any{
		"full_name": "Dup", "email": "aarav@student.edu", "phone": "+919876543211",
		"password": "StrongPass#2026", "confirm_password": "StrongPass#2026",
		"college": "X", "degree": "B.Tech", "department": "CSE", "academic_year": "3rd",
		"graduation_year": 2027, "country": "India", "state": "KA", "city": "BLR",
		"accept_privacy_policy": true, "accept_terms_conditions": true,
	})
	if dup.Code != http.StatusConflict {
		t.Fatalf("AUTH-002 failed: expected 409, got %d", dup.Code)
	}

	// AUTH-003, AUTH-004, LEGAL-001
	weak := h.doJSON("POST", "/api/v1/auth/register", map[string]any{
		"full_name": "Weak", "email": "weak@student.edu", "phone": "+919876543211",
		"password": "123", "confirm_password": "123",
		"college": "X", "degree": "B.Tech", "department": "CSE", "academic_year": "3rd",
		"graduation_year": 2027, "country": "India", "state": "KA", "city": "BLR",
		"accept_privacy_policy": true, "accept_terms_conditions": true,
	})
	if weak.Code != http.StatusBadRequest {
		t.Fatalf("AUTH-004 failed: expected 400, got %d", weak.Code)
	}
	noConsent := h.doJSON("POST", "/api/v1/auth/register", map[string]any{
		"full_name": "NoConsent", "email": "nc@student.edu", "phone": "+919876543211",
		"password": "StrongPass#2026", "confirm_password": "StrongPass#2026",
		"college": "X", "degree": "B.Tech", "department": "CSE", "academic_year": "3rd",
		"graduation_year": 2027, "country": "India", "state": "KA", "city": "BLR",
		"accept_privacy_policy": false, "accept_terms_conditions": false,
	})
	if noConsent.Code != http.StatusBadRequest {
		t.Fatalf("LEGAL-001 failed: expected 400 without consent, got %d", noConsent.Code)
	}

	// AUTH-015 / RBAC-008: Unknown role field in public registration rejected (DisallowUnknownFields)
	esc := h.doJSON("POST", "/api/v1/auth/register", map[string]any{
		"full_name": "Hacker", "email": "hack@student.edu", "phone": "+919876543211",
		"password": "StrongPass#2026", "confirm_password": "StrongPass#2026",
		"role": "ADMIN",
		"college": "X", "degree": "B.Tech", "department": "CSE", "academic_year": "3rd",
		"graduation_year": 2027, "country": "India", "state": "KA", "city": "BLR",
		"accept_privacy_policy": true, "accept_terms_conditions": true,
	})
	if esc.Code != http.StatusBadRequest {
		t.Fatalf("AUTH-015 failed: role field in registration should be rejected, got %d", esc.Code)
	}

	// AUTH-007: Incorrect login
	badLogin := h.doJSON("POST", "/api/v1/auth/login", map[string]string{"email": "aarav@student.edu", "password": "WrongPassword#1"})
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("AUTH-007 failed: expected 401, got %d", badLogin.Code)
	}

	// AUTH-011 & AUTH-012: Password reset revokes previous active session
	fpr := h.doJSON("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "aarav@student.edu"})
	var fpEnv struct {
		Data struct {
			ResetToken string `json:"reset_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(fpr.Body.Bytes(), &fpEnv)
	rrr := h.doJSON("POST", "/api/v1/auth/reset-password", map[string]string{
		"token": fpEnv.Data.ResetToken, "password": "NewStrongPass#2026", "confirm_password": "NewStrongPass#2026",
	})
	if rrr.Code != http.StatusOK {
		t.Fatalf("AUTH-011 failed: expected 200, got %d", rrr.Code)
	}
	oldSessionCheck := h.doJSON("GET", "/api/v1/auth/me", nil, cookies...)
	if oldSessionCheck.Code != http.StatusUnauthorized {
		t.Fatalf("AUTH-012 failed: old session after reset must be revoked (401), got %d", oldSessionCheck.Code)
	}
}

func TestRBACDashboardAndTrackIsolation(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	// Bootstrap Admin
	_, err := h.app.Auth.CreateAdmin(ctx, "", "admin@tylosolution.org", "Chief Admin", "Director", "AdminStrong#2026")
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	admLogin := h.doJSON("POST", "/api/v1/auth/login", map[string]string{"email": "admin@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN"})
	admCookies := admLogin.Result().Cookies()

	// Student
	_, stuCookies := registerAndVerifyStudent(t, h, "stu1@college.edu", "StudentStrong#2026")

	// RBAC-007: Unauthenticated private endpoint -> 401
	if r := h.doJSON("GET", "/api/v1/students/me", nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("RBAC-007 failed: expected 401, got %d", r.Code)
	}
	// RBAC-001: Student -> Admin endpoint -> 403
	if r := h.doJSON("GET", "/api/v1/admin/analytics", nil, stuCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("RBAC-001 failed: expected 403, got %d", r.Code)
	}
	// RBAC-002: Student -> Evaluator endpoint -> 403
	if r := h.doJSON("GET", "/api/v1/evaluator/tracks", nil, stuCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("RBAC-002 failed: expected 403, got %d", r.Code)
	}

	// Admin provisions Evaluator and assigns ONLY Track 1 (not Track 2)
	evRes := h.doJSON("POST", "/api/v1/admin/evaluators", map[string]string{
		"email": "eval@tylosolution.org", "full_name": "Dr. Kavita Rao", "designation": "Lead Evaluator",
	}, admCookies...)
	if evRes.Code != http.StatusCreated {
		t.Fatalf("create evaluator failed: %d %s", evRes.Code, evRes.Body.String())
	}
	var evData struct {
		Data struct {
			Evaluator       domain.User `json:"evaluator"`
			InvitationToken string      `json:"invitation_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(evRes.Body.Bytes(), &evData)

	actRes := h.doJSON("POST", "/api/v1/auth/invitations/accept", map[string]string{
		"token": evData.Data.InvitationToken, "password": "EvalStrong#2026", "confirm_password": "EvalStrong#2026",
	})
	if actRes.Code != http.StatusOK {
		t.Fatalf("evaluator activate failed: %d", actRes.Code)
	}
	evLogin := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "eval@tylosolution.org", "password": "EvalStrong#2026", "portal": "EVALUATOR",
	})
	evCookies := evLogin.Result().Cookies()

	track1ID := "33333333-3333-3333-3333-333333333301"
	track2ID := "33333333-3333-3333-3333-333333333302"
	h.doJSON("POST", "/api/v1/admin/evaluators/"+evData.Data.Evaluator.ID+"/tracks", map[string]any{
		"track_id": track1ID, "can_edit_content": false,
	}, admCookies...)

	// RBAC-003: Evaluator -> Admin endpoint -> 403
	if r := h.doJSON("GET", "/api/v1/admin/payments", nil, evCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("RBAC-003 failed: expected 403, got %d", r.Code)
	}
	// RBAC-004: Evaluator accesses assigned Track 1 -> 200
	if r := h.doJSON("GET", "/api/v1/evaluator/tracks/"+track1ID+"/students", nil, evCookies...); r.Code != http.StatusOK {
		t.Fatalf("RBAC-004 failed: expected 200, got %d", r.Code)
	}
	// RBAC-005: Evaluator accesses unassigned Track 2 -> 403
	if r := h.doJSON("GET", "/api/v1/evaluator/tracks/"+track2ID+"/students", nil, evCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("RBAC-005 failed: expected 403, got %d", r.Code)
	}
	// LMS-003: Evaluator without can_edit_content cannot edit module -> 403
	if r := h.doJSON("POST", "/api/v1/evaluator/tracks/"+track1ID+"/modules", map[string]any{"title": "Blocked", "description": "No"}, evCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("LMS-003 failed: expected 403, got %d", r.Code)
	}
}

func TestScoringAchievementBoundaries(t *testing.T) {
	cfg := &domain.CertificateConfig{
		DiamondMin: 90, GoldMin: 80, SilverMin: 65, BronzeMin: 40,
	}
	cases := []struct {
		pct  float64
		want domain.AchievementLevel
	}{
		{100, domain.AchievementDiamond},
		{90, domain.AchievementDiamond},
		{89.99, domain.AchievementGold},
		{80, domain.AchievementGold},
		{79.99, domain.AchievementSilver},
		{65, domain.AchievementSilver},
		{64.99, domain.AchievementBronze},
		{40, domain.AchievementBronze},
		{39.99, domain.AchievementNotQualified},
		{0, domain.AchievementNotQualified},
	}
	for _, tc := range cases {
		if got := scoring.DetermineAchievement(tc.pct, cfg); got != tc.want {
			t.Errorf("SCORE boundary %.2f: got %s, want %s", tc.pct, got, tc.want)
		}
	}
}
