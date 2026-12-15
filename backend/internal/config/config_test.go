package config

import "testing"

func setProductionConfig(t *testing.T, keyID string) {
	t.Helper()
	values := map[string]string{
		"APP_ENV":                 "production",
		"DATABASE_URL":            "postgres://example",
		"SESSION_SECRET":          "a-valid-session-secret-with-over-32-characters",
		"CSRF_SECRET":             "a-valid-csrf-secret-with-over-32-characters",
		"COOKIE_SECURE":           "true",
		"FRONTEND_ORIGIN":         "https://app.example",
		"RAZORPAY_KEY_ID":         keyID,
		"RAZORPAY_KEY_SECRET":     "live-secret",
		"RAZORPAY_WEBHOOK_SECRET": "webhook-secret",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestProductionRequiresLiveRazorpayCredentials(t *testing.T) {
	setProductionConfig(t, "rzp_live_key")
	if _, err := Load(); err != nil {
		t.Fatalf("valid production configuration was rejected: %v", err)
	}

	setProductionConfig(t, "rzp_test_key")
	if _, err := Load(); err == nil {
		t.Fatal("production must reject Razorpay test keys")
	}
}

func TestProductionRequiresDedicatedWebhookSecret(t *testing.T) {
	setProductionConfig(t, "rzp_live_key")
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("production must require a dedicated webhook secret")
	}

	setProductionConfig(t, "rzp_live_key")
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "live-secret")
	if _, err := Load(); err == nil {
		t.Fatal("production webhook secret must be distinct from the API secret")
	}
}
