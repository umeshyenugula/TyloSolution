package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestPaymentDetailsAndComplaintsWorkflow(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	_, err := h.app.Auth.CreateAdmin(ctx, "", "payadm@tylosolution.org", "Finance Admin", "Finance Lead", "AdminStrong#2026")
	if err != nil {
		t.Fatal(err)
	}
	admCookies := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "payadm@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN",
	}).Result().Cookies()

	_, stu1Cookies := registerAndVerifyStudent(t, h, "payer1@college.edu", "StudentStrong#2026")
	_, stu2Cookies := registerAndVerifyStudent(t, h, "payer2@college.edu", "StudentStrong#2026")

	trackID := "33333333-3333-3333-3333-333333333301"
	appRes := h.doJSON("POST", "/api/v1/internships/"+trackID+"/apply", map[string]any{
		"eligibility_confirmed": true, "accept_terms": true, "statement_of_purpose": "Testing payment management.",
	}, stu1Cookies...)
	if appRes.Code != http.StatusCreated {
		t.Fatalf("apply failed: %d %s", appRes.Code, appRes.Body.String())
	}
	var appEnv struct {
		Data domain.TrackApplication `json:"data"`
	}
	_ = json.Unmarshal(appRes.Body.Bytes(), &appEnv)

	ordRes := h.doJSON("POST", "/api/v1/payments/orders", map[string]any{
		"application_id": appEnv.Data.ID, "accept_policies": true,
	}, stu1Cookies...)
	if ordRes.Code != http.StatusCreated {
		t.Fatalf("create order failed: %d %s", ordRes.Code, ordRes.Body.String())
	}
	var ordEnv struct {
		Data struct {
			Order domain.PaymentOrder `json:"order"`
		} `json:"data"`
	}
	_ = json.Unmarshal(ordRes.Body.Bytes(), &ordEnv)

	// Linked payment complaint on a CREATED/unpaid order
	cmpRes := h.doJSON("POST", "/api/v1/payments/complaints", map[string]any{
		"order_id":          ordEnv.Data.Order.ID,
		"category":          "PAYMENT_DEBITED_NOT_UPDATED",
		"subject":           "UPI debited but order still pending",
		"gateway_reference": "UTR9988776655",
		"description":       "Money was deducted via UPI at 19:50 IST but portal status shows CREATED.",
	}, stu1Cookies...)
	if cmpRes.Code != http.StatusCreated {
		t.Fatalf("linked complaint failed: %d %s", cmpRes.Code, cmpRes.Body.String())
	}
	var cmpEnv struct {
		Data domain.PaymentComplaint `json:"data"`
	}
	_ = json.Unmarshal(cmpRes.Body.Bytes(), &cmpEnv)
	if !strings.HasPrefix(cmpEnv.Data.ComplaintRef, "CMP-") || cmpEnv.Data.Status != "OPEN" {
		t.Fatalf("unexpected complaint response: %+v", cmpEnv.Data)
	}

	// Unlinked general complaint
	genRes := h.doJSON("POST", "/api/v1/payments/complaints", map[string]any{
		"category":              "CHECKOUT_FAILURE",
		"subject":               "Gateway page crashed before order ID appeared",
		"gateway_reference":     "pay_manual_test_01",
		"amount_disputed_paise": 149900,
		"description":           "Checkout closed unexpectedly and redirected back without an order entry.",
	}, stu1Cookies...)
	if genRes.Code != http.StatusCreated {
		t.Fatalf("general complaint failed: %d %s", genRes.Code, genRes.Body.String())
	}

	// IDOR guard: Student 2 cannot attach Student 1's order_id
	idorRes := h.doJSON("POST", "/api/v1/payments/complaints", map[string]any{
		"order_id":    ordEnv.Data.Order.ID,
		"category":    "OTHER",
		"subject":     "Cross-account order access attempt",
		"description": "Trying to complain about another student's payment order.",
	}, stu2Cookies...)
	if idorRes.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-student order complaint, got %d", idorRes.Code)
	}

	// Enriched student payment detail includes track_domain, student_email, application_status, complaints_count
	myPay := h.doJSON("GET", "/api/v1/payments/me", nil, stu1Cookies...)
	if myPay.Code != http.StatusOK || !strings.Contains(myPay.Body.String(), `"complaints_count":1`) || !strings.Contains(myPay.Body.String(), "payer1@college.edu") {
		t.Fatalf("enriched payment details missing expected fields: %d %s", myPay.Code, myPay.Body.String())
	}

	// RBAC guard: Student cannot access admin complaints
	if r := h.doJSON("GET", "/api/v1/admin/payment-complaints", nil, stu1Cookies...); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for student on admin complaints, got %d", r.Code)
	}

	// Admin lists & resolves complaint (requires summary when RESOLVED)
	admList := h.doJSON("GET", "/api/v1/admin/payment-complaints?status=OPEN", nil, admCookies...)
	if admList.Code != http.StatusOK || !strings.Contains(admList.Body.String(), cmpEnv.Data.ComplaintRef) {
		t.Fatalf("admin list complaints failed: %d %s", admList.Code, admList.Body.String())
	}
	badUpdate := h.doJSON("PATCH", "/api/v1/admin/payment-complaints/"+cmpEnv.Data.ID, map[string]string{
		"status": "RESOLVED", "admin_notes": "Checked ledger", "resolution_summary": "",
	}, admCookies...)
	if badUpdate.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when resolving without summary, got %d", badUpdate.Code)
	}

	resUpdate := h.doJSON("PATCH", "/api/v1/admin/payment-complaints/"+cmpEnv.Data.ID, map[string]string{
		"status":             "RESOLVED",
		"admin_notes":        "Matched UTR with Razorpay settlement batch.",
		"resolution_summary": "Verified bank debit settlement and synced your application status.",
	}, admCookies...)
	if resUpdate.Code != http.StatusOK || !strings.Contains(resUpdate.Body.String(), `"status":"RESOLVED"`) {
		t.Fatalf("admin resolve complaint failed: %d %s", resUpdate.Code, resUpdate.Body.String())
	}

	// Student sees resolved status and summary
	myCmps := h.doJSON("GET", "/api/v1/payments/complaints/me", nil, stu1Cookies...)
	if myCmps.Code != http.StatusOK || !strings.Contains(myCmps.Body.String(), "Verified bank debit settlement") {
		t.Fatalf("student did not receive updated resolution: %d %s", myCmps.Code, myCmps.Body.String())
	}
}

func TestAdminCreateTrackContract(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	_, err := h.app.Auth.CreateAdmin(ctx, "", "trackadm@tylosolution.org", "Track Admin", "Director", "AdminStrong#2026")
	if err != nil {
		t.Fatal(err)
	}
	admCookies := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "trackadm@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN",
	}).Result().Cookies()

	// Payload matching fixed AdminTracksPage (no price_inr unknown field)
	res := h.doJSON("POST", "/api/v1/admin/internships", map[string]any{
		"title":                  "Cloud DevOps Systems",
		"slug":                   "cloud-devops-systems",
		"domain":                 "Cloud Engineering",
		"short_description":      "Hands-on CI/CD and Kubernetes internship.",
		"description":            "Production containers, observability, and cloud reliability.",
		"enrollment_price_paise": 249900,
		"duration_label":         "8 Weeks",
		"duration_weeks":         8,
		"eligibility":            "Undergraduate / Graduate Students",
		"prerequisites":          "Linux basics",
		"payment_policy":         "PAYMENT_BEFORE_REVIEW",
		"status":                 "PUBLISHED",
		"is_featured":            true,
		"learning_outcomes":      []string{},
	}, admCookies...)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for valid track payload, got %d: %s", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), `"learning_outcomes":null`) {
		t.Fatalf("learning_outcomes should never serialize as null: %s", res.Body.String())
	}
}

func TestModuleUpdateEvaluatorInviteAndPagination(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	_, err := h.app.Auth.CreateAdmin(ctx, "", "opsadm@tylosolution.org", "Ops Admin", "Director", "AdminStrong#2026")
	if err != nil {
		t.Fatal(err)
	}
	admCookies := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "opsadm@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN",
	}).Result().Cookies()

	// 1. Module update with empty prerequisite_module_id string succeeds cleanly (no UUID 500)
	mod1 := "44444444-4444-4444-4444-444444444401"
	modUpd := h.doJSON("PATCH", "/api/v1/admin/modules/"+mod1, map[string]any{
		"title":                  "Web Foundations v2",
		"description":            "Updated module summary",
		"content_html":           "<p>Updated module content</p>",
		"prerequisite_module_id": "",
		"change_summary":         "Updated via admin test",
	}, admCookies...)
	if modUpd.Code != http.StatusOK {
		t.Fatalf("module update with empty prerequisite failed: %d %s", modUpd.Code, modUpd.Body.String())
	}
	// Self-prerequisite blocked cleanly with 400
	modSelf := h.doJSON("PATCH", "/api/v1/admin/modules/"+mod1, map[string]any{
		"prerequisite_module_id": mod1,
	}, admCookies...)
	if modSelf.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for self-prerequisite, got %d", modSelf.Code)
	}

	// 2. Evaluator provisioning + Resend Invite flow
	evRes := h.doJSON("POST", "/api/v1/admin/evaluators", map[string]string{
		"email": "ev.resend@tylosolution.org", "full_name": "Prof. Meera", "designation": "Evaluator",
	}, admCookies...)
	if evRes.Code != http.StatusCreated {
		t.Fatalf("create evaluator failed: %d %s", evRes.Code, evRes.Body.String())
	}
	var evData struct {
		Data struct {
			Evaluator struct {
				ID string `json:"id"`
			} `json:"evaluator"`
			EmailSent bool `json:"email_sent"`
		} `json:"data"`
	}
	_ = json.Unmarshal(evRes.Body.Bytes(), &evData)
	if !evData.Data.EmailSent {
		t.Fatalf("expected email_sent=true in test log mode")
	}

	resendRes := h.doJSON("POST", "/api/v1/admin/evaluators/"+evData.Data.Evaluator.ID+"/resend-invite", nil, admCookies...)
	if resendRes.Code != http.StatusOK {
		t.Fatalf("resend invite failed: %d %s", resendRes.Code, resendRes.Body.String())
	}
	var resendEnv struct {
		Data struct {
			InvitationToken string `json:"invitation_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(resendRes.Body.Bytes(), &resendEnv)
	if resendEnv.Data.InvitationToken == "" {
		t.Fatalf("expected invitation_token from resend invite")
	}
	actRes := h.doJSON("POST", "/api/v1/auth/invitations/accept", map[string]string{
		"token": resendEnv.Data.InvitationToken, "password": "OfficerStrong#2026", "confirm_password": "OfficerStrong#2026",
	})
	if actRes.Code != http.StatusOK {
		t.Fatalf("failed activating with resent invite token: %d %s", actRes.Code, actRes.Body.String())
	}

	// 3. Pagination with limit=10 & offset across Students and Audit Logs (12 students -> 10 on offset 0, 2 on offset 10)
	for i := 0; i < 12; i++ {
		email := "stu_" + string(rune('a'+i)) + "@college.edu"
		registerAndVerifyStudent(t, h, email, "StudentStrong#2026")
	}
	stPage1 := h.doJSON("GET", "/api/v1/admin/students?paged=1&limit=10&offset=0", nil, admCookies...)
	stPage2 := h.doJSON("GET", "/api/v1/admin/students?paged=1&limit=10&offset=10", nil, admCookies...)
	var p1, p2 struct {
		Data struct {
			Items  []any `json:"items"`
			Total  int   `json:"total"`
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
		} `json:"data"`
	}
	_ = json.Unmarshal(stPage1.Body.Bytes(), &p1)
	_ = json.Unmarshal(stPage2.Body.Bytes(), &p2)
	if p1.Data.Total != 12 || len(p1.Data.Items) != 10 || p1.Data.Limit != 10 {
		t.Fatalf("students page 1 mismatch: total=%d items=%d limit=%d", p1.Data.Total, len(p1.Data.Items), p1.Data.Limit)
	}
	if len(p2.Data.Items) != 2 || p2.Data.Offset != 10 {
		t.Fatalf("students page 2 mismatch: items=%d offset=%d", len(p2.Data.Items), p2.Data.Offset)
	}

	audPage1 := h.doJSON("GET", "/api/v1/admin/audit-logs?paged=1&limit=10&offset=0", nil, admCookies...)
	audPage2 := h.doJSON("GET", "/api/v1/admin/audit-logs?paged=1&limit=10&offset=10", nil, admCookies...)
	var a1, a2 struct {
		Data struct {
			Items  []any `json:"items"`
			Total  int   `json:"total"`
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
		} `json:"data"`
	}
	_ = json.Unmarshal(audPage1.Body.Bytes(), &a1)
	_ = json.Unmarshal(audPage2.Body.Bytes(), &a2)
	if a1.Data.Total < 15 || len(a1.Data.Items) != 10 || len(a2.Data.Items) == 0 {
		t.Fatalf("audit logs pagination mismatch: total=%d p1=%d p2=%d", a1.Data.Total, len(a1.Data.Items), len(a2.Data.Items))
	}
}

func TestCrossOriginProductionSecurityAndCSRF(t *testing.T) {
	// Verify production CORS, SameSite=None/Secure cookies, and cross-origin CSRF token flow (Vercel -> Render)
	cfg := &config.Config{
		AppEnv:              "production",
		AppName:             "TyloSolution",
		AppURL:              "https://tylosolution.vercel.app",
		APIURL:              "https://tylosolution.onrender.com",
		FrontendOrigin:      "https://tylosolution.vercel.app",
		SessionSecret:       "prod-test-session-secret-0123456789abcdef0123456789abcdef",
		CSRFSecret:          "prod-test-csrf-secret-0123456789abcdef0123456789abcdef",
		CookieSecure:        true,
		CookieSameSite:      "None",
		SessionTTL:          24 * time.Hour,
		SessionIdleTimeout:  2 * time.Hour,
		PublicVerifyBaseURL: "https://tylosolution.vercel.app/verify",
		MaxUploadBytes:      5 << 20,
	}
	store := database.NewMemStore()
	stor, _ := storage.NewAdapter(cfg)
	app := server.NewApp(cfg, logger.New("testing"), store, stor, email.NewAdapter(cfg, logger.New("testing")))
	router := app.Router()

	// Create and verify student directly
	_, err := app.Auth.CreateAdmin(context.Background(), "", "prodadm@tylosolution.org", "Prod Admin", "Lead", "AdminStrong#2026")
	if err != nil {
		t.Fatal(err)
	}

	// 1. CORS preflight allowed for https://tylosolution.vercel.app and blocked for untrusted origin
	prefReq := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	prefReq.Header.Set("Origin", "https://tylosolution.vercel.app")
	prefRec := httptest.NewRecorder()
	router.ServeHTTP(prefRec, prefReq)
	if prefRec.Code != http.StatusNoContent || prefRec.Header().Get("Access-Control-Allow-Origin") != "https://tylosolution.vercel.app" {
		t.Fatalf("expected CORS allow for vercel origin, got %d (%q)", prefRec.Code, prefRec.Header().Get("Access-Control-Allow-Origin"))
	}
	if !strings.Contains(prefRec.Header().Get("Access-Control-Expose-Headers"), "X-CSRF-Token") {
		t.Fatalf("expected X-CSRF-Token in Access-Control-Expose-Headers, got %q", prefRec.Header().Get("Access-Control-Expose-Headers"))
	}

	badOriginReq := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	badOriginReq.Header.Set("Origin", "https://evil.example.com")
	badOriginRec := httptest.NewRecorder()
	router.ServeHTTP(badOriginRec, badOriginReq)
	if badOriginRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected CORS allow for evil origin: %q", badOriginRec.Header().Get("Access-Control-Allow-Origin"))
	}

	// 2. Login returns SameSite=None; Secure cookies + csrf_token in JSON & X-CSRF-Token header
	loginBody, _ := json.Marshal(map[string]string{
		"email": "prodadm@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginReq.Header.Set("Origin", "https://tylosolution.vercel.app")
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("production login failed: %d %s", loginRec.Code, loginRec.Body.String())
	}
	var loginEnv struct {
		Data struct {
			CSRFToken string `json:"csrf_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginEnv)
	if loginEnv.Data.CSRFToken == "" || loginRec.Header().Get("X-CSRF-Token") != loginEnv.Data.CSRFToken {
		t.Fatalf("missing csrf_token in login response/header")
	}

	var hasSecureSameSiteNone bool
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == middleware.SessionCookieName && c.Secure && c.SameSite == http.SameSiteNoneMode && c.HttpOnly {
			hasSecureSameSiteNone = true
		}
	}
	if !hasSecureSameSiteNone {
		t.Fatalf("expected HttpOnly + Secure + SameSite=None session cookie in production mode")
	}

	// 3. State-changing request with only cookie + in-memory X-CSRF-Token header succeeds
	postBody, _ := json.Marshal(map[string]any{
		"title":                  "Prod Verification Track",
		"slug":                   "prod-verification-track",
		"domain":                 "Security",
		"short_description":      "Cross-origin verified track",
		"description":            "Verified production track creation",
		"enrollment_price_paise": 199900,
		"duration_label":         "6 Weeks",
		"duration_weeks":         6,
		"status":                 "PUBLISHED",
		"learning_outcomes":      []string{},
	})
	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/internships", bytes.NewReader(postBody))
	postReq.Header.Set("Content-Type", "application/json")
	postReq.Header.Set("Origin", "https://tylosolution.vercel.app")
	postReq.Header.Set("X-CSRF-Token", loginEnv.Data.CSRFToken)
	for _, c := range loginRec.Result().Cookies() {
		postReq.AddCookie(c)
	}
	postRec := httptest.NewRecorder()
	router.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created with cross-origin CSRF token, got %d: %s", postRec.Code, postRec.Body.String())
	}
}
