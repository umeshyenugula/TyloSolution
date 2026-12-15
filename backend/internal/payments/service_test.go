package payments

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
)

func TestCreateRazorpayGatewayOrderUsesGatewayOutsideTests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/orders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var payload struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
			Receipt  string `json:"receipt"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Amount != 250000 || payload.Currency != "INR" || payload.Receipt != "RCPT-123" {
			t.Fatalf("unexpected order payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"order_live_gateway"}`))
	}))
	defer server.Close()

	svc := NewService(nil, &config.Config{
		AppEnv: "production", RazorpayKeyID: "rzp_live_key", RazorpayKeySecret: "live-secret",
	}, nil, nil, nil)
	svc.gatewayBaseURL = server.URL
	svc.httpClient = server.Client()

	orderID, testMode, err := svc.createRazorpayGatewayOrder(context.Background(), 250000, "INR", "RCPT-123")
	if err != nil {
		t.Fatal(err)
	}
	if orderID != "order_live_gateway" || testMode {
		t.Fatalf("unexpected gateway order: id=%q testMode=%t", orderID, testMode)
	}
}

func TestCreateRazorpayGatewayOrderFailsClosedWithoutCredentials(t *testing.T) {
	svc := NewService(nil, &config.Config{AppEnv: "production"}, nil, nil, nil)
	if _, _, err := svc.createRazorpayGatewayOrder(context.Background(), 100, "INR", "receipt"); err == nil {
		t.Fatal("expected missing Razorpay credentials to fail")
	}
}

func TestCreateRazorpayGatewayOrderDoesNotSimulateGatewayFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	svc := NewService(nil, &config.Config{
		AppEnv: "production", RazorpayKeyID: "rzp_live_key", RazorpayKeySecret: "live-secret",
	}, nil, nil, nil)
	svc.gatewayBaseURL = server.URL
	svc.httpClient = server.Client()
	if orderID, _, err := svc.createRazorpayGatewayOrder(context.Background(), 100, "INR", "receipt"); err == nil || orderID != "" {
		t.Fatalf("gateway failure must not create a simulated order: id=%q err=%v", orderID, err)
	}
}

func TestVerifyRazorpayPaymentChecksGatewayOrderAmountCurrencyAndCapture(t *testing.T) {
	response := `{"order_id":"order_live_123","amount":250000,"currency":"INR","status":"captured"}`
	captureCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/payments/pay_123/capture" {
			captureCalled = true
			response = `{"order_id":"order_live_123","amount":250000,"currency":"INR","status":"captured"}`
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/payments/pay_123" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	svc := NewService(nil, &config.Config{
		RazorpayKeyID: "rzp_live_key", RazorpayKeySecret: "live-secret",
	}, nil, nil, nil)
	svc.gatewayBaseURL = server.URL
	svc.httpClient = server.Client()
	order := &domain.PaymentOrder{
		RazorpayOrderID: "order_live_123", AmountPaise: 250000, Currency: "INR",
	}
	if err := svc.verifyRazorpayPayment(context.Background(), order, "pay_123"); err != nil {
		t.Fatalf("captured matching payment should pass: %v", err)
	}

	response = `{"order_id":"order_live_123","amount":250000,"currency":"INR","status":"authorized"}`
	if err := svc.verifyRazorpayPayment(context.Background(), order, "pay_123"); err != nil {
		t.Fatalf("authorized payment should be captured and re-verified: %v", err)
	}
	if !captureCalled {
		t.Fatal("authorized payment must be captured through Razorpay")
	}

	response = `{"order_id":"order_other","amount":250000,"currency":"INR","status":"captured"}`
	if err := svc.verifyRazorpayPayment(context.Background(), order, "pay_123"); err == nil {
		t.Fatal("payment for a different order must be rejected")
	}
}

func TestCreateRazorpayRefundPersistsGatewayReferenceAndStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/payments/pay_123/refund" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var payload struct {
			Amount int64 `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Amount != 250000 {
			t.Fatalf("unexpected refund amount: %d", payload.Amount)
		}
		_, _ = w.Write([]byte(`{"id":"rfnd_gateway_123","status":"pending"}`))
	}))
	defer server.Close()

	svc := NewService(nil, &config.Config{
		RazorpayKeyID: "rzp_live_key", RazorpayKeySecret: "live-secret",
	}, nil, nil, nil)
	svc.gatewayBaseURL = server.URL
	svc.httpClient = server.Client()
	refundID, status, err := svc.createRazorpayRefund(context.Background(),
		&domain.PaymentTransaction{RazorpayPaymentID: "pay_123"},
		&domain.RefundRequest{ID: "refund-request", RequestedAmountPaise: 250000},
	)
	if err != nil {
		t.Fatal(err)
	}
	if refundID != "rfnd_gateway_123" || status != "pending" || strings.HasPrefix(refundID, "rfnd_test_") {
		t.Fatalf("unexpected refund result: id=%q status=%q", refundID, status)
	}
}

func TestRefundWebhookCompletesProcessingRefundAndRetriesFailures(t *testing.T) {
	ctx := context.Background()
	store := database.NewMemStore()
	order := domain.PaymentOrder{ID: "order-id", Status: domain.PayCaptured}
	if _, err := store.CreatePaymentOrder(ctx, order); err != nil {
		t.Fatal(err)
	}
	tx := domain.PaymentTransaction{ID: "payment-tx-id", OrderID: order.ID}
	if _, err := store.CreatePaymentTransaction(ctx, tx); err != nil {
		t.Fatal(err)
	}
	refundID := "rfnd_gateway_123"
	refundReq := domain.RefundRequest{
		ID: "refund-request-id", TransactionID: tx.ID, OrderID: order.ID, Status: "PENDING",
	}
	if _, err := store.CreateRefundRequest(ctx, refundReq); err != nil {
		t.Fatal(err)
	}
	svc := NewService(store, &config.Config{AppEnv: "production", RazorpayWebhookSecret: "webhook-secret"}, nil, nil, audit.NewService(store))
	body, err := json.Marshal(map[string]any{
		"event": "refund.processed",
		"payload": map[string]any{"refund": map[string]any{"entity": map[string]any{
			"id": refundID, "payment_id": "pay_gateway_123", "status": "processed",
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	signature := ComputeSignature(string(body), "webhook-secret")

	if err := svc.ProcessWebhook(ctx, body, signature, "evt_retryable", "", ""); err == nil {
		t.Fatal("webhook without a stored refund should fail so Razorpay retries")
	}
	if _, err := store.UpdateRefundRequestStatus(ctx, refundReq.ID, "PROCESSING", "admin-id", "approved", &domain.RefundTransaction{
		ID: "refund-tx-id", RefundRequestID: refundReq.ID, TransactionID: tx.ID, RazorpayRefundID: refundID,
		AmountPaise: 100, Status: "PENDING",
	}); err != nil {
		t.Fatal(err)
	}

	if err := svc.ProcessWebhook(ctx, body, signature, "evt_retryable", "", ""); err != nil {
		t.Fatalf("retry should complete after refund record exists: %v", err)
	}
	updatedRefund, err := store.GetRefundRequestByRazorpayID(ctx, refundID)
	if err != nil || updatedRefund.Status != "PROCESSED" {
		t.Fatalf("expected refund to be processed, got refund=%+v err=%v", updatedRefund, err)
	}
	updatedOrder, err := store.GetPaymentOrderByID(ctx, order.ID)
	if err != nil || updatedOrder.Status != domain.PayRefunded {
		t.Fatalf("expected payment order to be refunded, got order=%+v err=%v", updatedOrder, err)
	}
}
