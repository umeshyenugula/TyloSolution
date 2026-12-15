package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/middleware"
	"github.com/tylosolution/platform/internal/payments"
)

// TestFullEndToEndRealWorldScenario verifies the complete TyloSolution lifecycle:
// Discover -> Register -> Verify -> Apply -> Tamper Price Blocked -> Razorpay Verify + Idempotent Webhook
// -> Admin Accept + Offer Letter PDF -> LMS Prereq Lock + Access + Idempotent Complete
// -> File Validation + Versioned Assignment Submission -> Evaluator Grading + Admin Override
// -> Score Calculation -> Certificate Issuance (PDF+QR+CID) -> Public CID Verification (No PII) -> Revocation.
func TestFullEndToEndRealWorldScenario(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	// 1. Admin & Evaluator setup
	_, err := h.app.Auth.CreateAdmin(ctx, "", "adm@tylosolution.org", "Admin User", "Director", "AdminStrong#2026")
	if err != nil {
		t.Fatal(err)
	}
	admCookies := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "adm@tylosolution.org", "password": "AdminStrong#2026", "portal": "ADMIN",
	}).Result().Cookies()

	evRes := h.doJSON("POST", "/api/v1/admin/evaluators", map[string]string{
		"email": "officer@tylosolution.org", "full_name": "Prof. Ananya", "designation": "Evaluator",
	}, admCookies...)
	var evData struct {
		Data struct {
			Evaluator       domain.User `json:"evaluator"`
			InvitationToken string      `json:"invitation_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(evRes.Body.Bytes(), &evData)
	h.doJSON("POST", "/api/v1/auth/invitations/accept", map[string]string{
		"token": evData.Data.InvitationToken, "password": "OfficerStrong#2026", "confirm_password": "OfficerStrong#2026",
	})
	evCookies := h.doJSON("POST", "/api/v1/auth/login", map[string]string{
		"email": "officer@tylosolution.org", "password": "OfficerStrong#2026", "portal": "EVALUATOR",
	}).Result().Cookies()

	track1ID := "33333333-3333-3333-3333-333333333301"
	h.doJSON("POST", "/api/v1/admin/evaluators/"+evData.Data.Evaluator.ID+"/tracks", map[string]any{
		"track_id": track1ID, "can_edit_content": true,
	}, admCookies...)

	// 2. Public track discovery (INT-005)
	pubTracks := h.doJSON("GET", "/api/v1/internships", nil)
	if pubTracks.Code != http.StatusOK || !strings.Contains(pubTracks.Body.String(), "Full Stack Web Engineering") {
		t.Fatalf("INT-005 failed: %d", pubTracks.Code)
	}

	// 3. Student registers, verifies email, logs in
	stuID, stuCookies := registerAndVerifyStudent(t, h, "priya@college.edu", "PriyaStrong#2026")

	// 4. Student applies to Track 1 & duplicate application is rejected (INT-006, INT-007)
	appRes := h.doJSON("POST", "/api/v1/internships/"+track1ID+"/apply", map[string]any{
		"eligibility_confirmed": true, "accept_terms": true, "statement_of_purpose": "Excited to build systems.",
	}, stuCookies...)
	if appRes.Code != http.StatusCreated {
		t.Fatalf("INT-006 failed: %d %s", appRes.Code, appRes.Body.String())
	}
	var appEnv struct {
		Data domain.TrackApplication `json:"data"`
	}
	_ = json.Unmarshal(appRes.Body.Bytes(), &appEnv)

	dupApp := h.doJSON("POST", "/api/v1/internships/"+track1ID+"/apply", map[string]any{
		"eligibility_confirmed": true, "accept_terms": true,
	}, stuCookies...)
	if dupApp.Code != http.StatusConflict {
		t.Fatalf("INT-007 failed: expected 409 duplicate application, got %d", dupApp.Code)
	}

	// 5. Payment security (PAY-001..PAY-006)
	// Tampered client amount rejected
	tamperOrd := h.doJSON("POST", "/api/v1/payments/orders", map[string]any{
		"application_id": appEnv.Data.ID, "accept_policies": true, "amount_paise": 100,
	}, stuCookies...)
	if tamperOrd.Code != http.StatusBadRequest {
		t.Fatalf("PAY-002 failed: tampered browser amount must be rejected, got %d", tamperOrd.Code)
	}
	// Missing policy consent rejected (LEGAL-003)
	noConsOrd := h.doJSON("POST", "/api/v1/payments/orders", map[string]any{
		"application_id": appEnv.Data.ID, "accept_policies": false,
	}, stuCookies...)
	if noConsOrd.Code != http.StatusBadRequest {
		t.Fatalf("LEGAL-003 failed: payment without consent must be rejected, got %d", noConsOrd.Code)
	}

	// Valid backend-priced order
	ordRes := h.doJSON("POST", "/api/v1/payments/orders", map[string]any{
		"application_id": appEnv.Data.ID, "accept_policies": true,
	}, stuCookies...)
	if ordRes.Code != http.StatusCreated {
		t.Fatalf("PAY-001 failed: %d %s", ordRes.Code, ordRes.Body.String())
	}
	var ordEnv struct {
		Data struct {
			Order domain.PaymentOrder `json:"order"`
		} `json:"data"`
	}
	_ = json.Unmarshal(ordRes.Body.Bytes(), &ordEnv)

	// Invalid signature rejected (PAY-004)
	badSig := h.doJSON("POST", "/api/v1/payments/verify", map[string]string{
		"razorpay_order_id": ordEnv.Data.Order.RazorpayOrderID, "razorpay_payment_id": "pay_test_999", "razorpay_signature": "deadbeef",
	}, stuCookies...)
	if badSig.Code != http.StatusBadRequest {
		t.Fatalf("PAY-004 failed: expected 400 invalid signature, got %d", badSig.Code)
	}

	// Valid HMAC signature verified (PAY-003)
	rzpPayID := "pay_test_valid_001"
	validSig := payments.ComputeSignature(ordEnv.Data.Order.RazorpayOrderID+"|"+rzpPayID, "rzp_secret_for_tests_123456")
	verPay := h.doJSON("POST", "/api/v1/payments/verify", map[string]string{
		"razorpay_order_id": ordEnv.Data.Order.RazorpayOrderID, "razorpay_payment_id": rzpPayID, "razorpay_signature": validSig,
	}, stuCookies...)
	if verPay.Code != http.StatusOK {
		t.Fatalf("PAY-003 failed: %d %s", verPay.Code, verPay.Body.String())
	}

	// Idempotent webhook (PAY-005, PAY-006)
	whBody, _ := json.Marshal(map[string]any{
		"event":   "payment.captured",
		"payload": map[string]any{"payment": map[string]any{"entity": map[string]any{"id": rzpPayID, "order_id": ordEnv.Data.Order.RazorpayOrderID}}},
	})
	whSig := payments.ComputeSignature(string(whBody), "rzp_webhook_secret_123456")
	for i := 0; i < 2; i++ {
		whReq := httptest.NewRequest("POST", "/api/v1/payments/webhooks/razorpay", bytes.NewReader(whBody))
		whReq.Header.Set("X-Razorpay-Signature", whSig)
		whReq.Header.Set("X-Razorpay-Event-Id", "evt_unique_123")
		whRR := httptest.NewRecorder()
		h.srv.ServeHTTP(whRR, whReq)
		if whRR.Code != http.StatusOK {
			t.Fatalf("PAY-005/006 webhook failed: %d", whRR.Code)
		}
	}

	// Payment receipt PDF (PAY-010)
	rcptRR := h.doJSON("GET", "/api/v1/payments/"+ordEnv.Data.Order.ID+"/receipt", nil, stuCookies...)
	if rcptRR.Code != http.StatusOK || !bytes.HasPrefix(rcptRR.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("PAY-010 failed: expected PDF receipt, got %d", rcptRR.Code)
	}

	// 6. Admin accepts application & Offer Letter PDF generated (INT-008, INT-010)
	accRes := h.doJSON("POST", "/api/v1/admin/applications/"+appEnv.Data.ID+"/accept", map[string]any{"admin_notes": "Welcome!"}, admCookies...)
	if accRes.Code != http.StatusOK {
		t.Fatalf("INT-008 accept failed: %d %s", accRes.Code, accRes.Body.String())
	}
	ofrRes := h.doJSON("GET", "/api/v1/applications/"+appEnv.Data.ID+"/offer-letter", nil, stuCookies...)
	if ofrRes.Code != http.StatusOK || !bytes.HasPrefix(ofrRes.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("INT-010 failed: expected offer letter PDF, got %d", ofrRes.Code)
	}

	// 7. Learning modules: Prerequisite lock (LMS-007), Access (LMS-004), Idempotent Completion (LMS-005, LMS-006)
	mod1 := "44444444-4444-4444-4444-444444444401"
	mod2 := "44444444-4444-4444-4444-444444444402"
	if r := h.doJSON("POST", "/api/v1/modules/"+mod2+"/access", nil, stuCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("LMS-007 failed: locked module must return 403, got %d", r.Code)
	}
	if r := h.doJSON("POST", "/api/v1/modules/"+mod1+"/access", nil, stuCookies...); r.Code != http.StatusOK {
		t.Fatalf("LMS-004 failed: %d", r.Code)
	}
	if r := h.doJSON("POST", "/api/v1/modules/"+mod1+"/complete", nil, stuCookies...); r.Code != http.StatusOK {
		t.Fatalf("LMS-005 failed: %d", r.Code)
	}
	// Duplicate completion is idempotent
	if r := h.doJSON("POST", "/api/v1/modules/"+mod1+"/complete", nil, stuCookies...); r.Code != http.StatusOK {
		t.Fatalf("LMS-006 failed: %d", r.Code)
	}
	// Now Module 2 unlocks
	if r := h.doJSON("POST", "/api/v1/modules/"+mod2+"/complete", nil, stuCookies...); r.Code != http.StatusOK {
		t.Fatalf("Module 2 unlock failed: %d", r.Code)
	}

	// 8. Assignment submission + file validation (ASM-002, ASM-003, ASM-012)
	asgn1 := "55555555-5555-5555-5555-555555555501"
	asgn2 := "55555555-5555-5555-5555-555555555502"

	// Unsupported executable upload rejected (ASM-003)
	badUpload := uploadAssignmentMultipart(h, stuCookies, asgn1, "evil.exe", []byte("MZ..."))
	if badUpload.Code != http.StatusBadRequest {
		t.Fatalf("ASM-003 failed: .exe must be rejected, got %d", badUpload.Code)
	}

	// Valid PDF submission
	sub1Res := uploadAssignmentMultipart(h, stuCookies, asgn1, "architecture.pdf", []byte("%PDF-1.4\nSample architecture"))
	if sub1Res.Code != http.StatusCreated {
		t.Fatalf("ASM-002 failed: %d %s", sub1Res.Code, sub1Res.Body.String())
	}
	var sub1Env struct {
		Data domain.AssignmentSubmission `json:"data"`
	}
	_ = json.Unmarshal(sub1Res.Body.Bytes(), &sub1Env)

	// Resubmission creates version 2 (ASM-012)
	sub1ResV2 := uploadAssignmentMultipart(h, stuCookies, asgn1, "architecture_v2.pdf", []byte("%PDF-1.4\nUpdated architecture"))
	var sub1V2Env struct {
		Data domain.AssignmentSubmission `json:"data"`
	}
	_ = json.Unmarshal(sub1ResV2.Body.Bytes(), &sub1V2Env)
	if sub1V2Env.Data.Version != 2 {
		t.Fatalf("ASM-012 failed: expected version 2, got %d", sub1V2Env.Data.Version)
	}

	sub2Res := h.doJSON("POST", "/api/v1/assignments/"+asgn2+"/submissions", map[string]string{
		"description": "Capstone completed", "submission_url": "https://github.com/example/capstone",
	}, stuCookies...)
	var sub2Env struct {
		Data domain.AssignmentSubmission `json:"data"`
	}
	_ = json.Unmarshal(sub2Res.Body.Bytes(), &sub2Env)

	// 9. Evaluator grading & validation (ASM-006, ASM-007, ASM-008)
	if r := h.doJSON("POST", "/api/v1/evaluator/submissions/"+sub1V2Env.Data.ID+"/evaluate", map[string]any{
		"marks_awarded": 150, "feedback": "Too high", "status": "EVALUATED",
	}, evCookies...); r.Code != http.StatusBadRequest {
		t.Fatalf("ASM-007 failed: marks > max must return 400, got %d", r.Code)
	}
	if r := h.doJSON("POST", "/api/v1/evaluator/submissions/"+sub1V2Env.Data.ID+"/evaluate", map[string]any{
		"marks_awarded": -5, "feedback": "Neg", "status": "EVALUATED",
	}, evCookies...); r.Code != http.StatusBadRequest {
		t.Fatalf("ASM-008 failed: negative marks must return 400, got %d", r.Code)
	}

	eval1 := h.doJSON("POST", "/api/v1/evaluator/submissions/"+sub1V2Env.Data.ID+"/evaluate", map[string]any{
		"marks_awarded": 92, "feedback": "Strong schema design", "status": "EVALUATED",
	}, evCookies...)
	if eval1.Code != http.StatusOK {
		t.Fatalf("ASM-006 failed: %d %s", eval1.Code, eval1.Body.String())
	}
	var eval1Env struct {
		Data domain.AssignmentEvaluation `json:"data"`
	}
	_ = json.Unmarshal(eval1.Body.Bytes(), &eval1Env)

	h.doJSON("POST", "/api/v1/evaluator/submissions/"+sub2Env.Data.ID+"/evaluate", map[string]any{
		"marks_awarded": 88, "feedback": "Solid capstone", "status": "APPROVED",
	}, evCookies...)

	// Admin overrides assignment 1 marks from 92 -> 96 (ASM-010, SCORE-008)
	ovr := h.doJSON("PATCH", "/api/v1/admin/evaluations/"+eval1Env.Data.ID+"/override", map[string]any{
		"new_marks": 96, "reason": "Re-verification bonus for test coverage",
	}, admCookies...)
	if ovr.Code != http.StatusOK {
		t.Fatalf("ASM-010 override failed: %d %s", ovr.Code, ovr.Body.String())
	}

	// Score should now be (96 + 88) / 200 = 92% -> DIAMOND
	sum, err := h.app.Scoring.ComputeStudentTrackScore(ctx, stuID, track1ID)
	if err != nil || sum.FinalPercentage != 92 || sum.AchievementLevel != domain.AchievementDiamond || !sum.CertificateEligible {
		t.Fatalf("SCORE-008 failed: got pct=%.2f tier=%s eligible=%v", sum.FinalPercentage, sum.AchievementLevel, sum.CertificateEligible)
	}

	// 10. Certificate Issuance (CERT-001, CERT-007, CERT-008, CERT-009, CERT-014)
	iss := h.doJSON("POST", "/api/v1/admin/certificates/issue", map[string]any{
		"student_id": stuID, "track_id": track1ID, "reason": "Completed all criteria",
	}, admCookies...)
	if iss.Code != http.StatusCreated {
		t.Fatalf("CERT-001 failed: %d %s", iss.Code, iss.Body.String())
	}
	var certEnv struct {
		Data domain.Certificate `json:"data"`
	}
	_ = json.Unmarshal(iss.Body.Bytes(), &certEnv)
	cid := certEnv.Data.CID
	if !strings.HasPrefix(cid, "TYLO-") {
		t.Fatalf("expected TYLO- CID, got %s", cid)
	}

	// Download Certificate PDF
	pdfRR := h.doJSON("GET", "/api/v1/certificates/"+certEnv.Data.ID+"/download", nil, stuCookies...)
	if pdfRR.Code != http.StatusOK || !bytes.HasPrefix(pdfRR.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("CERT-007 failed: expected PDF bytes, got %d", pdfRR.Code)
	}

	// Public verification (VALID, zero PII)
	verRR := h.doJSON("GET", "/api/v1/verify/"+cid, nil)
	if verRR.Code != http.StatusOK {
		t.Fatalf("CERT-009 failed: %d", verRR.Code)
	}
	bodyStr := verRR.Body.String()
	if !strings.Contains(bodyStr, `"VALID"`) || strings.Contains(bodyStr, "priya@college.edu") || strings.Contains(bodyStr, "9876543210") {
		t.Fatalf("CERT-014 failed: public verification invalid or leaked PII: %s", bodyStr)
	}

	// Unknown CID -> NOT_FOUND (CERT-010)
	if nf := h.doJSON("GET", "/api/v1/verify/TYLO-2026-ZZZZZZZZ", nil); nf.Code != http.StatusNotFound {
		t.Fatalf("CERT-010 failed: expected 404, got %d", nf.Code)
	}

	// 11. Certificate Revocation -> immediate REVOKED in public portal (CERT-011)
	revRR := h.doJSON("POST", "/api/v1/admin/certificates/"+certEnv.Data.ID+"/revoke", map[string]string{
		"reason": "Audit compliance test revocation",
	}, admCookies...)
	if revRR.Code != http.StatusOK {
		t.Fatalf("CERT-011 revoke failed: %d", revRR.Code)
	}
	verRevRR := h.doJSON("GET", "/api/v1/verify/"+cid, nil)
	if !strings.Contains(verRevRR.Body.String(), `"REVOKED"`) {
		t.Fatalf("CERT-011 failed: expected REVOKED status, got %s", verRevRR.Body.String())
	}

	// 12. Audit logs recorded & inaccessible to students (LEGAL-009)
	if r := h.doJSON("GET", "/api/v1/admin/audit-logs", nil, stuCookies...); r.Code != http.StatusForbidden {
		t.Fatalf("LEGAL-009 failed: student must not access audit logs, got %d", r.Code)
	}
	logs, _ := h.store.ListAuditLogs(ctx, 50)
	if len(logs) < 8 {
		t.Fatalf("expected comprehensive audit log trail, got %d entries", len(logs))
	}

	// 13. Admin authors HTML learning content (XSS sanitized) & Student renders it; Public omits gated content_html
	modRes := h.doJSON("POST", "/api/v1/admin/tracks/"+track1ID+"/modules", map[string]any{
		"title":        "Module 3: Dynamic HTML Lesson",
		"description":  "Rich HTML lesson",
		"content_html": `<h2>Lesson Heading</h2><p onclick="evil()">Read carefully</p><script>alert(1)</script><a href="javascript:alert(2)">Bad</a>`,
		"is_required":  false,
	}, admCookies...)
	if modRes.Code != http.StatusCreated {
		t.Fatalf("admin create HTML module failed: %d %s", modRes.Code, modRes.Body.String())
	}
	var modEnv struct {
		Data domain.CourseModule `json:"data"`
	}
	_ = json.Unmarshal(modRes.Body.Bytes(), &modEnv)
	if strings.Contains(modEnv.Data.ContentHTML, "<script>") || strings.Contains(modEnv.Data.ContentHTML, "onclick=") || strings.Contains(modEnv.Data.ContentHTML, "javascript:") {
		t.Fatalf("XSS sanitization failed on module content_html: %s", modEnv.Data.ContentHTML)
	}
	if !strings.Contains(modEnv.Data.ContentHTML, "<h2>Lesson Heading</h2>") {
		t.Fatalf("expected safe HTML tags preserved: %s", modEnv.Data.ContentHTML)
	}

	// Student accesses new module and receives sanitized HTML
	stuMod := h.doJSON("POST", "/api/v1/modules/"+modEnv.Data.ID+"/access", nil, stuCookies...)
	if stuMod.Code != http.StatusOK || !strings.Contains(stuMod.Body.String(), "Lesson Heading") {
		t.Fatalf("student failed to load HTML module content: %d", stuMod.Code)
	}

	// Unauthenticated public track view must not leak gated content_html
	pubDetail := h.doJSON("GET", "/api/v1/internships/full-stack-web-engineering", nil)
	if pubDetail.Code != http.StatusOK || strings.Contains(pubDetail.Body.String(), "Lesson Heading") {
		t.Fatalf("public detail leaked gated module HTML content")
	}

	// Dynamic revoked certificate PDF download still renders on-demand with REVOKED status
	revPdfRR := h.doJSON("GET", "/api/v1/certificates/"+certEnv.Data.ID+"/download", nil, stuCookies...)
	if revPdfRR.Code != http.StatusOK || !bytes.HasPrefix(revPdfRR.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("CERT-012 dynamic revoked PDF failed: %d", revPdfRR.Code)
	}

	// 14. Full refund review flow uses a test-only gateway reference.
	paymentTx, err := h.store.GetPaymentTransactionByOrderID(ctx, ordEnv.Data.Order.ID)
	if err != nil {
		t.Fatal(err)
	}
	refundRes := h.doJSON("POST", "/api/v1/payments/"+paymentTx.ID+"/refund-request", map[string]string{
		"reason": "Payment made for the wrong enrollment",
	}, stuCookies...)
	if refundRes.Code != http.StatusCreated {
		t.Fatalf("refund request failed: %d %s", refundRes.Code, refundRes.Body.String())
	}
	var refundEnv struct {
		Data domain.RefundRequest `json:"data"`
	}
	if err := json.Unmarshal(refundRes.Body.Bytes(), &refundEnv); err != nil {
		t.Fatal(err)
	}
	reviewRes := h.doJSON("POST", "/api/v1/admin/refunds/"+refundEnv.Data.ID+"/review", map[string]any{
		"approve": true, "reason": "Approved after finance review",
	}, admCookies...)
	if reviewRes.Code != http.StatusOK {
		t.Fatalf("refund review failed: %d %s", reviewRes.Code, reviewRes.Body.String())
	}
	var reviewedRefund struct {
		Data domain.RefundRequest `json:"data"`
	}
	if err := json.Unmarshal(reviewRes.Body.Bytes(), &reviewedRefund); err != nil {
		t.Fatal(err)
	}
	if reviewedRefund.Data.Status != "PROCESSED" {
		t.Fatalf("expected test refund to be processed, got %s", reviewedRefund.Data.Status)
	}
	updatedOrder, err := h.store.GetPaymentOrderByID(ctx, ordEnv.Data.Order.ID)
	if err != nil || updatedOrder.Status != domain.PayRefunded {
		t.Fatalf("expected payment order to be refunded, got order=%+v err=%v", updatedOrder, err)
	}
	duplicateRefund := h.doJSON("POST", "/api/v1/payments/"+paymentTx.ID+"/refund-request", map[string]string{
		"reason": "Duplicate refund request",
	}, stuCookies...)
	if duplicateRefund.Code != http.StatusBadRequest {
		t.Fatalf("duplicate refund request must be rejected, got %d", duplicateRefund.Code)
	}
}

func uploadAssignmentMultipart(h *testHarness, cookies []*http.Cookie, assignID, filename string, content []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("description", "Submitted file "+filename)
	part, _ := w.CreateFormFile("file", filename)
	_, _ = part.Write(content)
	_ = w.Close()

	req := httptest.NewRequest("POST", "/api/v1/assignments/"+assignID+"/submissions", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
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
