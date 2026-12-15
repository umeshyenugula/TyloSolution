package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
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
	ErrConsentRequired      = errors.New("explicit payment & refund policy consent is required")
	ErrInvalidSignature     = errors.New("invalid Razorpay signature")
	ErrDuplicateTransaction = errors.New("payment transaction already processed")
	ErrAmountMismatch       = errors.New("payment amount does not match track enrollment fee")
	ErrNotRefundable        = errors.New("transaction is not eligible for refund")
)

type Service struct {
	store          database.Store
	cfg            *config.Config
	storage        *storage.Adapter
	mail           email.Sender
	audit          *audit.Service
	gatewayBaseURL string
	httpClient     *http.Client
}

func NewService(store database.Store, cfg *config.Config, stor *storage.Adapter, mailSender email.Sender, auditSvc *audit.Service) *Service {
	return &Service{
		store: store, cfg: cfg, storage: stor, mail: mailSender, audit: auditSvc,
		gatewayBaseURL: "https://api.razorpay.com/v1",
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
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

type CreateOrderInput struct {
	ApplicationID  string `json:"application_id"`
	AcceptPolicies bool   `json:"accept_policies"`
	// Client-supplied AmountPaise is intentionally NOT trusted or used for pricing
	ClientAmountPaise *int64 `json:"amount_paise,omitempty"`
}

type CreateOrderResponse struct {
	Order       domain.PaymentOrder `json:"order"`
	RazorpayKey string              `json:"razorpay_key_id"`
	TestMode    bool                `json:"test_mode"`
}

func (s *Service) CreateOrder(ctx context.Context, studentID string, in CreateOrderInput, ip, ua, reqID string) (*CreateOrderResponse, error) {
	if !in.AcceptPolicies {
		return nil, ErrConsentRequired
	}
	app, err := s.store.GetApplicationByID(ctx, in.ApplicationID)
	if err != nil {
		return nil, err
	}
	if app.StudentID != studentID {
		return nil, errors.New("forbidden: application does not belong to student")
	}
	if app.PaymentExempt {
		return nil, errors.New("application is marked payment-exempt")
	}
	track, err := s.store.GetTrackByID(ctx, app.TrackID)
	if err != nil {
		return nil, err
	}
	if in.ClientAmountPaise != nil && *in.ClientAmountPaise != track.EnrollmentPricePaise {
		return nil, ErrAmountMismatch
	}

	// Record explicit checkout policy consent
	policies, err := s.store.ListActivePolicies(ctx)
	if err != nil {
		return nil, fmt.Errorf("load checkout policies: %w", err)
	}
	refundVer := "v1.0"
	for _, pv := range policies {
		if pv.PolicyType == "REFUND_POLICY" {
			refundVer = pv.Version
		}
		if err := s.store.RecordConsent(ctx, domain.UserConsent{
			ID: uuid.NewString(), UserID: studentID, PolicyType: pv.PolicyType, PolicyVersion: pv.Version,
			Purpose: "PAYMENT_CHECKOUT", IPAddress: ip, UserAgent: ua, AcceptedAt: time.Now().UTC(),
		}); err != nil {
			return nil, fmt.Errorf("record checkout policy consent: %w", err)
		}
	}

	receiptNo := "RCPT-" + strings.ToUpper(uuid.NewString()[:8])
	rzpOrderID, testMode, err := s.createRazorpayGatewayOrder(ctx, track.EnrollmentPricePaise, track.Currency, receiptNo)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ord := domain.PaymentOrder{
		ID:              uuid.NewString(),
		ApplicationID:   app.ID,
		StudentID:       studentID,
		TrackID:         track.ID,
		RazorpayOrderID: rzpOrderID,
		AmountPaise:     track.EnrollmentPricePaise, // ALWAYS backend-computed
		Currency:        track.Currency,
		Status:          domain.PayCreated,
		ReceiptNumber:   receiptNo,
		ConsentAccepted: true,
		ConsentVersion:  refundVer,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	created, err := s.store.CreatePaymentOrder(ctx, ord)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.UpdateApplicationStatus(ctx, app.ID, domain.AppPaymentPending, studentID, "Payment order created", "", nil, ""); err != nil {
		return nil, fmt.Errorf("update application status after payment order creation: %w", err)
	}
	s.audit.Record(ctx, studentID, string(domain.RoleStudent), "PAYMENT_ORDER_CREATED", "PAYMENT_ORDER", created.ID, nil, map[string]any{
		"amount_paise": created.AmountPaise, "razorpay_order_id": created.RazorpayOrderID,
	}, "Checkout initiated", ip, reqID)

	return &CreateOrderResponse{
		Order:       *created,
		RazorpayKey: s.cfg.RazorpayKeyID,
		TestMode:    testMode,
	}, nil
}

func (s *Service) createRazorpayGatewayOrder(ctx context.Context, amountPaise int64, currency, receipt string) (string, bool, error) {
	if s.cfg.AppEnv == "testing" {
		var rnd [6]byte
		if _, err := rand.Read(rnd[:]); err != nil {
			return "", false, fmt.Errorf("generate test payment order: %w", err)
		}
		return "order_test_" + hex.EncodeToString(rnd[:]), true, nil
	}

	if strings.TrimSpace(s.cfg.RazorpayKeyID) == "" || strings.TrimSpace(s.cfg.RazorpayKeySecret) == "" {
		return "", false, errors.New("Razorpay credentials are required to create payment orders")
	}
	payload, err := json.Marshal(map[string]any{
		"amount":   amountPaise,
		"currency": currency,
		"receipt":  receipt,
	})
	if err != nil {
		return "", false, fmt.Errorf("encode Razorpay order request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.gatewayBaseURL+"/orders", bytes.NewReader(payload))
	if err != nil {
		return "", false, fmt.Errorf("build Razorpay order request: %w", err)
	}
	req.SetBasicAuth(s.cfg.RazorpayKeyID, s.cfg.RazorpayKeySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("create Razorpay order: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		slog.Default().Error("razorpay_order_create_failed", "status", resp.StatusCode)
		return "", false, errors.New("failed to create payment gateway order")
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", false, fmt.Errorf("decode Razorpay order response: %w", err)
	}
	if out.ID == "" {
		return "", false, errors.New("Razorpay returned an empty order ID")
	}
	return out.ID, strings.HasPrefix(s.cfg.RazorpayKeyID, "rzp_test_"), nil
}

type VerifyPaymentInput struct {
	RazorpayOrderID   string `json:"razorpay_order_id"`
	RazorpayPaymentID string `json:"razorpay_payment_id"`
	RazorpaySignature string `json:"razorpay_signature"`
}

// VerifyPaymentSignature verifies Razorpay HMAC-SHA256 signature and records the transaction.
func (s *Service) VerifyPaymentSignature(ctx context.Context, studentID string, in VerifyPaymentInput, ip, reqID string) (*domain.PaymentTransaction, error) {
	in.RazorpayOrderID = strings.TrimSpace(in.RazorpayOrderID)
	in.RazorpayPaymentID = strings.TrimSpace(in.RazorpayPaymentID)
	in.RazorpaySignature = strings.TrimSpace(in.RazorpaySignature)
	if in.RazorpayOrderID == "" || in.RazorpayPaymentID == "" || in.RazorpaySignature == "" {
		return nil, ErrInvalidSignature
	}
	ord, err := s.store.GetPaymentOrderByRazorpayID(ctx, in.RazorpayOrderID)
	if err != nil {
		return nil, err
	}
	if ord.StudentID != studentID {
		return nil, errors.New("forbidden: order belongs to another student")
	}
	secret := strings.TrimSpace(s.cfg.RazorpayKeySecret)
	if secret == "" {
		return nil, ErrInvalidSignature
	}
	if !VerifyHMACSHA256(in.RazorpayOrderID+"|"+in.RazorpayPaymentID, in.RazorpaySignature, secret) {
		keyPrefix := s.cfg.RazorpayKeyID
		if len(keyPrefix) > 9 {
			keyPrefix = keyPrefix[:9]
		}
		slog.Default().Warn("razorpay_signature_mismatch",
			"order_id", in.RazorpayOrderID,
			"payment_id", in.RazorpayPaymentID,
			"key_prefix", keyPrefix,
			"secret_len", len(secret),
		)
		s.audit.Record(ctx, studentID, string(domain.RoleStudent), "PAYMENT_SIGNATURE_FAILED", "PAYMENT_ORDER", ord.ID, nil, nil, "Invalid payment signature", ip, reqID)
		return nil, ErrInvalidSignature
	}
	if !(s.cfg.AppEnv == "testing" && strings.HasPrefix(in.RazorpayOrderID, "order_test_")) {
		if err := s.verifyRazorpayPayment(ctx, ord, in.RazorpayPaymentID); err != nil {
			return nil, err
		}
	}

	return s.recordCapturedTransaction(ctx, ord, in.RazorpayPaymentID, in.RazorpaySignature, "razorpay_checkout", ip, reqID)
}

func (s *Service) verifyRazorpayPayment(ctx context.Context, ord *domain.PaymentOrder, paymentID string) error {
	if strings.TrimSpace(s.cfg.RazorpayKeyID) == "" || strings.TrimSpace(s.cfg.RazorpayKeySecret) == "" {
		return errors.New("Razorpay credentials are required to verify payment status")
	}
	payment, err := s.getRazorpayPayment(ctx, paymentID)
	if err != nil {
		return err
	}
	if err := validateRazorpayPayment(payment, ord); err != nil {
		return err
	}
	if payment.Status == "authorized" {
		captureErr := s.captureRazorpayPayment(ctx, ord, paymentID)
		payment, err = s.getRazorpayPayment(ctx, paymentID)
		if err != nil {
			return err
		}
		if err := validateRazorpayPayment(payment, ord); err != nil {
			return err
		}
		if payment.Status != "captured" {
			if captureErr != nil {
				return fmt.Errorf("Razorpay payment capture failed: %w", captureErr)
			}
			return errors.New("Razorpay payment has not been captured")
		}
		return nil
	}
	if payment.Status != "captured" {
		return errors.New("Razorpay payment has not been captured")
	}
	return nil
}

type razorpayPaymentResponse struct {
	OrderID  string `json:"order_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

func (s *Service) getRazorpayPayment(ctx context.Context, paymentID string) (*razorpayPaymentResponse, error) {
	endpoint := s.gatewayBaseURL + "/payments/" + url.PathEscape(paymentID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build Razorpay payment request: %w", err)
	}
	req.SetBasicAuth(s.cfg.RazorpayKeyID, s.cfg.RazorpayKeySecret)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("verify payment with Razorpay: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, errors.New("Razorpay could not confirm the payment")
	}
	var payment razorpayPaymentResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payment); err != nil {
		return nil, fmt.Errorf("decode Razorpay payment response: %w", err)
	}
	return &payment, nil
}

func validateRazorpayPayment(payment *razorpayPaymentResponse, ord *domain.PaymentOrder) error {
	if payment.OrderID != ord.RazorpayOrderID || payment.Amount != ord.AmountPaise || payment.Currency != ord.Currency {
		return errors.New("Razorpay payment details do not match the payment order")
	}
	return nil
}

func (s *Service) captureRazorpayPayment(ctx context.Context, ord *domain.PaymentOrder, paymentID string) error {
	payload, err := json.Marshal(map[string]any{"amount": ord.AmountPaise, "currency": ord.Currency})
	if err != nil {
		return fmt.Errorf("encode Razorpay capture request: %w", err)
	}
	endpoint := s.gatewayBaseURL + "/payments/" + url.PathEscape(paymentID) + "/capture"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build Razorpay capture request: %w", err)
	}
	req.SetBasicAuth(s.cfg.RazorpayKeyID, s.cfg.RazorpayKeySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("capture Razorpay payment: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return errors.New("Razorpay rejected payment capture")
	}
	return nil
}

// ProcessWebhook handles Razorpay webhooks with independent HMAC verification and idempotency.
func (s *Service) ProcessWebhook(ctx context.Context, rawBody []byte, signature, eventID, ip, reqID string) (resultErr error) {
	secret := strings.TrimSpace(s.cfg.RazorpayWebhookSecret)
	if secret == "" {
		return ErrInvalidSignature
	}
	if !VerifyHMACSHA256(string(rawBody), signature, secret) {
		return ErrInvalidSignature
	}

	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return err
	}
	eventType, _ := payload["event"].(string)
	if eventID == "" {
		sum := sha256.Sum256(rawBody)
		eventID = hex.EncodeToString(sum[:])
	}

	var rzpOrderID, rzpPaymentID, rzpRefundID, rzpRefundStatus string
	if p, ok := payload["payload"].(map[string]any); ok {
		if pay, ok := p["payment"].(map[string]any); ok {
			if ent, ok := pay["entity"].(map[string]any); ok {
				rzpOrderID, _ = ent["order_id"].(string)
				rzpPaymentID, _ = ent["id"].(string)
			}
		}
		if refund, ok := p["refund"].(map[string]any); ok {
			if ent, ok := refund["entity"].(map[string]any); ok {
				rzpRefundID, _ = ent["id"].(string)
				rzpPaymentID, _ = ent["payment_id"].(string)
				rzpRefundStatus, _ = ent["status"].(string)
			}
		}
	}

	isNew, err := s.store.RecordWebhookEventIfNew(ctx, eventID, eventType, rzpOrderID, rzpPaymentID, payload, true)
	if err != nil {
		return err
	}
	if !isNew {
		return nil // Idempotent duplicate webhook safely ignored
	}
	defer func() {
		if err := s.store.MarkWebhookEventProcessed(ctx, eventID, resultErr == nil); err != nil {
			if resultErr == nil {
				resultErr = fmt.Errorf("mark Razorpay webhook processed: %w", err)
			} else {
				resultErr = fmt.Errorf("%w; mark Razorpay webhook for retry: %v", resultErr, err)
			}
		}
	}()

	switch eventType {
	case "refund.processed", "refund.failed":
		return s.processRefundWebhook(ctx, eventType, rzpRefundID, rzpRefundStatus, ip, reqID)
	}

	if rzpOrderID == "" {
		return nil
	}
	ord, err := s.store.GetPaymentOrderByRazorpayID(ctx, rzpOrderID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		return err
	}

	switch eventType {
	case "payment.captured":
		if !(s.cfg.AppEnv == "testing" && strings.HasPrefix(ord.RazorpayOrderID, "order_test_")) {
			if err := s.verifyRazorpayPayment(ctx, ord, rzpPaymentID); err != nil {
				return err
			}
		}
		if _, err := s.recordCapturedTransaction(ctx, ord, rzpPaymentID, signature, "razorpay_webhook", ip, reqID); err != nil && !errors.Is(err, ErrDuplicateTransaction) {
			return err
		}
	case "payment.failed":
		if err := s.store.UpdatePaymentOrderStatus(ctx, ord.ID, domain.PayFailed); err != nil {
			return err
		}
		s.audit.Record(ctx, ord.StudentID, "SYSTEM", "PAYMENT_FAILED", "PAYMENT_ORDER", ord.ID, nil, nil, "Webhook payment.failed", ip, reqID)
	}
	return nil
}

func (s *Service) processRefundWebhook(ctx context.Context, eventType, refundID, gatewayStatus, ip, reqID string) error {
	if refundID == "" {
		return errors.New("Razorpay refund webhook is missing the refund ID")
	}
	rr, err := s.store.GetRefundRequestByRazorpayID(ctx, refundID)
	if err != nil {
		return err
	}
	status := "FAILED"
	var processedAt *time.Time
	if eventType == "refund.processed" && gatewayStatus == "processed" {
		status = "PROCESSED"
		now := time.Now().UTC()
		processedAt = &now
	} else if eventType == "refund.processed" {
		return fmt.Errorf("unexpected Razorpay refund status %q", gatewayStatus)
	} else if eventType != "refund.failed" {
		return fmt.Errorf("unsupported Razorpay refund event %q", eventType)
	}
	if err := s.store.UpdateRefundTransactionStatus(ctx, refundID, status, processedAt); err != nil {
		return err
	}
	if _, err := s.store.UpdateRefundRequestStatus(ctx, rr.ID, status, rr.ReviewedBy, rr.ReviewReason, nil); err != nil {
		return err
	}
	if status == "PROCESSED" {
		if err := s.store.UpdatePaymentOrderStatus(ctx, rr.OrderID, domain.PayRefunded); err != nil {
			return err
		}
	}
	s.audit.Record(ctx, rr.StudentID, "SYSTEM", "REFUND_"+status, "REFUND_REQUEST", rr.ID, nil,
		map[string]any{"razorpay_refund_id": refundID}, "Razorpay refund webhook", ip, reqID)
	s.notifyStudent(ctx, rr.StudentID, "TyloSolution Refund Update — "+refundID, email.Template{
		Category: "Refund Status",
		Heading:  "Refund " + strings.ToLower(status),
		Greeting: "Hello,",
		Intro:    "Razorpay has updated the status of your refund.",
		Details: [][2]string{
			{"Refund Reference", refundID},
			{"Amount", fmt.Sprintf("INR %.2f", float64(rr.RequestedAmountPaise)/100.0)},
			{"Status", status},
		},
		ActionLabel: "View Transaction History",
		ActionURL:   strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments",
	})
	return nil
}

func (s *Service) recordCapturedTransaction(ctx context.Context, ord *domain.PaymentOrder, paymentID, sig, method, ip, reqID string) (*domain.PaymentTransaction, error) {
	if existing, err := s.store.GetPaymentTransactionByOrderID(ctx, ord.ID); err == nil {
		if existing.RazorpayPaymentID == paymentID {
			return existing, ErrDuplicateTransaction
		}
		return nil, ErrDuplicateTransaction
	} else if !errors.Is(err, database.ErrNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	ptx := domain.PaymentTransaction{
		ID:                uuid.NewString(),
		OrderID:           ord.ID,
		StudentID:         ord.StudentID,
		TrackID:           ord.TrackID,
		RazorpayOrderID:   ord.RazorpayOrderID,
		RazorpayPaymentID: paymentID,
		RazorpaySignature: sig,
		AmountPaise:       ord.AmountPaise,
		Currency:          ord.Currency,
		Status:            domain.PayCaptured,
		GatewayMethod:     method,
		VerifiedAt:        &now,
		CreatedAt:         now,
	}
	created, err := s.store.CreatePaymentTransaction(ctx, ptx)
	if err != nil {
		if errors.Is(err, database.ErrConflict) {
			return nil, ErrDuplicateTransaction
		}
		return nil, err
	}
	if err := s.store.UpdatePaymentOrderStatus(ctx, ord.ID, domain.PayCaptured); err != nil {
		return nil, fmt.Errorf("update payment order after capture: %w", err)
	}
	// Payment success moves application to PAYMENT_SUCCESSFUL (never automatically ACCEPTED)
	app, err := s.store.GetApplicationByID(ctx, ord.ApplicationID)
	if err == nil && app.Status != domain.AppAccepted {
		if _, uErr := s.store.UpdateApplicationStatus(ctx, ord.ApplicationID, domain.AppPaymentSuccessful, ord.StudentID, "Payment verified; awaiting administrative review", "", nil, ""); uErr != nil {
			return nil, fmt.Errorf("update application status after payment: %w", uErr)
		}
	}
	s.audit.Record(ctx, ord.StudentID, string(domain.RoleStudent), "PAYMENT_CAPTURED", "PAYMENT_TRANSACTION", created.ID, nil, map[string]any{
		"amount_paise": created.AmountPaise, "razorpay_payment_id": paymentID,
	}, "Verified payment captured", ip, reqID)

	trackTitle := "Internship Track"
	if tr, tErr := s.store.GetTrackByID(ctx, ord.TrackID); tErr == nil {
		trackTitle = tr.Title
	}
	payURL := strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments"
	s.notifyStudent(ctx, ord.StudentID, "TyloSolution Payment Receipt — "+ord.ReceiptNumber, email.Template{
		Category: "Payment Confirmation",
		Heading:  "Enrollment Payment Captured",
		Greeting: "Hello,",
		Intro:    "Your enrollment fee payment has been verified and recorded cleanly. Your application now enters administrative review.",
		Details: [][2]string{
			{"Receipt Number", ord.ReceiptNumber},
			{"Track", trackTitle},
			{"Amount Paid", fmt.Sprintf("%s %.2f", ord.Currency, float64(ord.AmountPaise)/100.0)},
			{"Razorpay Order ID", ord.RazorpayOrderID},
			{"Payment ID", paymentID},
			{"Status", "CAPTURED"},
		},
		ActionLabel: "View Payment & Receipt",
		ActionURL:   payURL,
		Note:        "Payment capture and admissions acceptance are separate events. Your PDF receipt is available inside the Payments tab.",
	})
	return created, nil
}

func (s *Service) RequestRefund(ctx context.Context, studentID, txID, reason, ip, reqID string) (*domain.RefundRequest, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, errors.New("refund reason is required")
	}
	ptx, err := s.store.GetPaymentTransactionByID(ctx, txID)
	if err != nil {
		return nil, err
	}
	if ptx.StudentID != studentID {
		return nil, errors.New("forbidden")
	}
	if ptx.Status != domain.PayCaptured {
		return nil, ErrNotRefundable
	}
	req := domain.RefundRequest{
		ID:                   uuid.NewString(),
		TransactionID:        ptx.ID,
		OrderID:              ptx.OrderID,
		StudentID:            studentID,
		RequestedAmountPaise: ptx.AmountPaise,
		Reason:               strings.TrimSpace(reason),
		Status:               "PENDING",
		CreatedAt:            time.Now().UTC(),
	}
	created, err := s.store.CreateRefundRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, studentID, string(domain.RoleStudent), "REFUND_REQUESTED", "REFUND_REQUEST", created.ID, nil, map[string]any{"amount_paise": req.RequestedAmountPaise}, reason, ip, reqID)
	return created, nil
}

func (s *Service) ReviewRefund(ctx context.Context, adminID, refundReqID string, approve bool, reviewReason, ip, reqID string) (*domain.RefundRequest, error) {
	if strings.TrimSpace(reviewReason) == "" {
		return nil, errors.New("review reason is required")
	}
	rr, err := s.store.GetRefundRequestByID(ctx, refundReqID)
	if err != nil {
		return nil, err
	}
	if rr.Status != "PENDING" {
		return nil, errors.New("refund request has already been processed")
	}
	if !approve {
		updated, err := s.store.UpdateRefundRequestStatus(ctx, rr.ID, "REJECTED", adminID, reviewReason, nil)
		s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "REFUND_REJECTED", "REFUND_REQUEST", rr.ID, nil, nil, reviewReason, ip, reqID)
		if err == nil {
			s.notifyStudent(ctx, rr.StudentID, "TyloSolution Refund Request Update", email.Template{
				Category: "Refund Status",
				Heading:  "Refund Request Declined",
				Greeting: "Hello,",
				Intro:    "Your refund request has been reviewed by the TyloSolution Finance Team.",
				Details: [][2]string{
					{"Request ID", rr.ID},
					{"Amount", fmt.Sprintf("INR %.2f", float64(rr.RequestedAmountPaise)/100.0)},
					{"Status", "REJECTED"},
					{"Reason", reviewReason},
				},
				ActionLabel: "Open Payments Portal",
				ActionURL:   strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments",
			})
		}
		return updated, err
	}

	ptx, err := s.store.GetPaymentTransactionByID(ctx, rr.TransactionID)
	if err != nil {
		return nil, err
	}
	if ptx.StudentID != rr.StudentID || ptx.OrderID != rr.OrderID ||
		ptx.Status != domain.PayCaptured || rr.RequestedAmountPaise <= 0 || rr.RequestedAmountPaise > ptx.AmountPaise {
		return nil, ErrNotRefundable
	}
	rr, err = s.store.ClaimRefundRequest(ctx, rr.ID, adminID, reviewReason)
	if err != nil {
		return nil, err
	}
	rzpRefundID, gatewayStatus, err := s.createRazorpayRefund(ctx, ptx, rr)
	if err != nil {
		return nil, err
	}
	requestStatus := "PROCESSING"
	transactionStatus := strings.ToUpper(gatewayStatus)
	var processedAt *time.Time
	if gatewayStatus == "processed" {
		requestStatus = "PROCESSED"
		now := time.Now().UTC()
		processedAt = &now
	} else if gatewayStatus == "failed" {
		requestStatus = "FAILED"
	}
	rtx := &domain.RefundTransaction{
		ID:               uuid.NewString(),
		RefundRequestID:  rr.ID,
		TransactionID:    rr.TransactionID,
		RazorpayRefundID: rzpRefundID,
		AmountPaise:      rr.RequestedAmountPaise,
		Status:           transactionStatus,
		ProcessedAt:      processedAt,
		CreatedAt:        time.Now().UTC(),
	}
	updated, err := s.store.UpdateRefundRequestStatus(ctx, rr.ID, requestStatus, adminID, reviewReason, rtx)
	if err != nil {
		return nil, err
	}
	if requestStatus == "PROCESSED" {
		if err := s.store.UpdatePaymentOrderStatus(ctx, rr.OrderID, domain.PayRefunded); err != nil {
			return nil, fmt.Errorf("update payment order after refund: %w", err)
		}
	}
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "REFUND_"+requestStatus, "REFUND_REQUEST", rr.ID, nil, map[string]any{"razorpay_refund_id": rzpRefundID, "amount_paise": rr.RequestedAmountPaise}, reviewReason, ip, reqID)
	s.notifyStudent(ctx, rr.StudentID, "TyloSolution Refund Update — "+rzpRefundID, email.Template{
		Category: "Refund Confirmation",
		Heading:  "Refund " + strings.ToLower(requestStatus),
		Greeting: "Hello,",
		Intro:    "Your refund request was submitted to Razorpay and its status is shown below.",
		Details: [][2]string{
			{"Refund Reference", rzpRefundID},
			{"Amount", fmt.Sprintf("INR %.2f", float64(rr.RequestedAmountPaise)/100.0)},
			{"Status", requestStatus},
			{"Note", reviewReason},
		},
		ActionLabel: "View Transaction History",
		ActionURL:   strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments",
	})
	return updated, nil
}

func (s *Service) createRazorpayRefund(ctx context.Context, ptx *domain.PaymentTransaction, rr *domain.RefundRequest) (string, string, error) {
	if s.cfg.AppEnv == "testing" {
		return "rfnd_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:14], "processed", nil
	}
	if strings.TrimSpace(s.cfg.RazorpayKeyID) == "" || strings.TrimSpace(s.cfg.RazorpayKeySecret) == "" {
		return "", "", errors.New("Razorpay credentials are required to issue refunds")
	}
	payload, err := json.Marshal(map[string]any{
		"amount": rr.RequestedAmountPaise,
		"notes":  map[string]string{"refund_request_id": rr.ID},
	})
	if err != nil {
		return "", "", fmt.Errorf("encode Razorpay refund request: %w", err)
	}
	endpoint := s.gatewayBaseURL + "/payments/" + url.PathEscape(ptx.RazorpayPaymentID) + "/refund"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", "", fmt.Errorf("build Razorpay refund request: %w", err)
	}
	req.SetBasicAuth(s.cfg.RazorpayKeyID, s.cfg.RazorpayKeySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("issue Razorpay refund: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		slog.Default().Error("razorpay_refund_create_failed", "status", resp.StatusCode, "refund_request_id", rr.ID)
		return "", "", errors.New("Razorpay could not issue the refund")
	}
	var result struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return "", "", fmt.Errorf("decode Razorpay refund response: %w", err)
	}
	if result.ID == "" || (result.Status != "processed" && result.Status != "pending" && result.Status != "failed") {
		return "", "", errors.New("Razorpay returned an invalid refund response")
	}
	return result.ID, result.Status, nil
}

func (s *Service) GenerateReceiptPDF(ord *domain.PaymentOrder, tx *domain.PaymentTransaction, studentName, trackTitle string) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFillColor(118, 43, 66)
	pdf.Rect(0, 0, 210, 32, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Times", "B", 18)
	pdf.SetXY(15, 10)
	pdf.Cell(180, 10, "TYLOSOLUTION — OFFICIAL PAYMENT RECEIPT")

	pdf.SetTextColor(25, 25, 25)
	pdf.SetFont("Helvetica", "", 11)
	y := 45.0
	lines := [][2]string{
		{"Receipt Number", ord.ReceiptNumber},
		{"Student Name", studentName},
		{"Internship Track", trackTitle},
		{"Razorpay Order ID", ord.RazorpayOrderID},
		{"Razorpay Payment ID", tx.RazorpayPaymentID},
		{"Amount Paid", fmt.Sprintf("%s %.2f", ord.Currency, float64(ord.AmountPaise)/100.0)},
		{"Status", string(ord.Status)},
		{"Verified At (IST)", tx.CreatedAt.In(time.FixedZone("IST", 5*3600+1800)).Format("02 Jan 2006 15:04 IST")},
	}
	for _, pair := range lines {
		pdf.SetFont("Helvetica", "B", 10)
		pdf.SetXY(15, y)
		pdf.Cell(55, 8, pair[0]+":")
		pdf.SetFont("Helvetica", "", 10)
		pdf.Cell(125, 8, pair[1])
		y += 9
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type RaiseComplaintInput struct {
	OrderID             string `json:"order_id,omitempty"`
	TransactionID       string `json:"transaction_id,omitempty"`
	Category            string `json:"category"`
	Subject             string `json:"subject"`
	Description         string `json:"description"`
	GatewayReference    string `json:"gateway_reference,omitempty"`
	AmountDisputedPaise int64  `json:"amount_disputed_paise,omitempty"`
}

type UpdateComplaintInput struct {
	Status            string `json:"status"`
	AdminNotes        string `json:"admin_notes"`
	ResolutionSummary string `json:"resolution_summary"`
}

func isValidComplaintCategory(cat string) bool {
	switch cat {
	case "PAYMENT_DEBITED_NOT_UPDATED",
		"DUPLICATE_CHARGE",
		"REFUND_NOT_RECEIVED",
		"RECEIPT_DISCREPANCY",
		"CHECKOUT_FAILURE",
		"FEE_OR_EXEMPTION_ISSUE",
		"OTHER":
		return true
	default:
		return false
	}
}

func isValidComplaintStatus(st string) bool {
	switch st {
	case "OPEN", "UNDER_REVIEW", "RESOLVED", "CLOSED", "REJECTED":
		return true
	default:
		return false
	}
}

// RaiseComplaint allows a student to raise a payment/billing complaint in any scenario
// (either linked to an existing order/transaction or as a general payment query).
func (s *Service) RaiseComplaint(ctx context.Context, studentID string, in RaiseComplaintInput, ip, reqID string) (*domain.PaymentComplaint, error) {
	cat := strings.ToUpper(strings.TrimSpace(in.Category))
	if !isValidComplaintCategory(cat) {
		return nil, errors.New("invalid complaint category")
	}
	subj := strings.TrimSpace(in.Subject)
	if len(subj) < 3 || len(subj) > 200 {
		return nil, errors.New("complaint subject must be between 3 and 200 characters")
	}
	desc := strings.TrimSpace(in.Description)
	if len(desc) < 5 || len(desc) > 4000 {
		return nil, errors.New("complaint description must be between 5 and 4000 characters")
	}
	if in.AmountDisputedPaise < 0 {
		return nil, errors.New("disputed amount cannot be negative")
	}

	var orderPtr *string
	var txPtr *string
	disputedPaise := in.AmountDisputedPaise

	if oid := strings.TrimSpace(in.OrderID); oid != "" {
		ord, err := s.store.GetPaymentOrderByID(ctx, oid)
		if err != nil {
			return nil, errors.New("referenced payment order not found")
		}
		if ord.StudentID != studentID {
			return nil, errors.New("forbidden: payment order does not belong to student")
		}
		orderPtr = &ord.ID
		if disputedPaise == 0 {
			disputedPaise = ord.AmountPaise
		}
		if tx, err := s.store.GetPaymentTransactionByOrderID(ctx, ord.ID); err == nil {
			txPtr = &tx.ID
		}
	}

	if tid := strings.TrimSpace(in.TransactionID); tid != "" {
		ptx, err := s.store.GetPaymentTransactionByID(ctx, tid)
		if err != nil {
			return nil, errors.New("referenced payment transaction not found")
		}
		if ptx.StudentID != studentID {
			return nil, errors.New("forbidden: payment transaction does not belong to student")
		}
		if orderPtr != nil && *orderPtr != ptx.OrderID {
			return nil, errors.New("transaction does not match specified order")
		}
		txPtr = &ptx.ID
		if orderPtr == nil {
			orderPtr = &ptx.OrderID
		}
		if disputedPaise == 0 {
			disputedPaise = ptx.AmountPaise
		}
	}

	var rnd [3]byte
	_, _ = rand.Read(rnd[:])
	ref := fmt.Sprintf("CMP-%d-%s", time.Now().UTC().Year(), strings.ToUpper(hex.EncodeToString(rnd[:])))
	now := time.Now().UTC()

	c := domain.PaymentComplaint{
		ID:                  uuid.NewString(),
		ComplaintRef:        ref,
		StudentID:           studentID,
		OrderID:             orderPtr,
		TransactionID:       txPtr,
		Category:            cat,
		Subject:             subj,
		Description:         desc,
		GatewayReference:    strings.TrimSpace(in.GatewayReference),
		AmountDisputedPaise: disputedPaise,
		Status:              "OPEN",
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	created, err := s.store.CreatePaymentComplaint(ctx, c)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, studentID, string(domain.RoleStudent), "PAYMENT_COMPLAINT_RAISED", "PAYMENT_COMPLAINT", created.ID, nil, map[string]any{
		"complaint_ref": created.ComplaintRef,
		"category":      created.Category,
		"order_id":      created.OrderID,
	}, created.Subject, ip, reqID)

	payURL := strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments"
	s.notifyStudent(ctx, studentID, "TyloSolution Payment Complaint Registered — "+created.ComplaintRef, email.Template{
		Category: "Payment Support",
		Heading:  "Payment Complaint Logged",
		Greeting: "Hello,",
		Intro:    "Your payment complaint has been logged with the TyloSolution Finance & Operations desk. Our team will verify the gateway records and update your ticket.",
		Details: [][2]string{
			{"Complaint Reference", created.ComplaintRef},
			{"Category", strings.ReplaceAll(created.Category, "_", " ")},
			{"Subject", created.Subject},
			{"Gateway / UTR Ref", func() string {
				if created.GatewayReference != "" {
					return created.GatewayReference
				}
				return created.RazorpayOrderID
			}()},
			{"Status", created.Status},
		},
		ActionLabel: "Track Complaint Status",
		ActionURL:   payURL,
		Note:        "Keep your Complaint Reference for future correspondence with TyloSolution support.",
	})
	return created, nil
}

// ResolveComplaint allows administrators to inspect, update, resolve, or close a payment complaint.
func (s *Service) ResolveComplaint(ctx context.Context, adminID, complaintID string, in UpdateComplaintInput, ip, reqID string) (*domain.PaymentComplaint, error) {
	st := strings.ToUpper(strings.TrimSpace(in.Status))
	if !isValidComplaintStatus(st) {
		return nil, errors.New("invalid complaint status")
	}
	existing, err := s.store.GetPaymentComplaintByID(ctx, complaintID)
	if err != nil {
		return nil, err
	}
	notes := strings.TrimSpace(in.AdminNotes)
	summary := strings.TrimSpace(in.ResolutionSummary)
	if (st == "RESOLVED" || st == "REJECTED") && summary == "" {
		return nil, errors.New("resolution summary is required when resolving or rejecting a complaint")
	}

	updated, err := s.store.UpdatePaymentComplaint(ctx, complaintID, st, notes, summary, adminID)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, adminID, string(domain.RoleAdmin), "PAYMENT_COMPLAINT_UPDATED", "PAYMENT_COMPLAINT", updated.ID,
		map[string]any{"status": existing.Status},
		map[string]any{"status": updated.Status, "complaint_ref": updated.ComplaintRef},
		summary, ip, reqID)

	if st != "OPEN" {
		payURL := strings.TrimRight(s.cfg.AppURL, "/") + "/student/dashboard/payments"
		s.notifyStudent(ctx, updated.StudentID, "TyloSolution Payment Complaint Update — "+updated.ComplaintRef, email.Template{
			Category: "Payment Support Update",
			Heading:  "Complaint Status: " + strings.ReplaceAll(updated.Status, "_", " "),
			Greeting: "Hello,",
			Intro:    "An administrator has reviewed your payment complaint and updated its status.",
			Details: [][2]string{
				{"Complaint Reference", updated.ComplaintRef},
				{"Subject", updated.Subject},
				{"Updated Status", updated.Status},
				{"Resolution Summary", func() string {
					if updated.ResolutionSummary != "" {
						return updated.ResolutionSummary
					}
					return updated.AdminNotes
				}()},
			},
			ActionLabel: "View Payment History",
			ActionURL:   payURL,
		})
	}
	return updated, nil
}

func ComputeSignature(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func VerifyHMACSHA256(payload, providedSig, secret string) bool {
	expected := ComputeSignature(payload, secret)
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(providedSig))))
}
