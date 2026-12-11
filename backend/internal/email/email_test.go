package email

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/logger"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestResendEmailDispatchAndSharpTemplate(t *testing.T) {
	var capturedURL string
	var capturedAuth string
	var capturedBody map[string]any

	cfg := &config.Config{
		AppEnv:        "testing",
		EmailProvider: "resend",
		ResendAPIKey:  "re_test_api_key_123",
		EmailFrom:     "TyloSolution <noreply@tylosolution.org>",
	}
	adapter := NewAdapter(cfg, logger.New("testing"))
	adapter.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			capturedURL = r.URL.String()
			capturedAuth = r.Header.Get("Authorization")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &capturedBody)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{"id":"email_123"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := adapter.SendTemplate("student@example.com", "Verify Account", Template{
		Category:    "Account Verification",
		Heading:     "Verify Your TyloSolution Account",
		Greeting:    "Hello <script>Aarav</script>,",
		Intro:       "Click the button below to confirm your email.",
		Details:     [][2]string{{"Role", "Student"}, {"Status", "Pending Verification"}},
		ActionLabel: "Verify Email Address",
		ActionURL:   "https://tylosolution.vercel.app/verify-email?token=abc123",
		Note:        "This link expires in 24 hours.",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if capturedURL != "https://api.resend.com/emails" {
		t.Fatalf("unexpected Resend endpoint: %s", capturedURL)
	}
	if capturedAuth != "Bearer re_test_api_key_123" {
		t.Fatalf("unexpected Authorization header: %s", capturedAuth)
	}
	htmlStr, _ := capturedBody["html"].(string)
	if !strings.Contains(htmlStr, "border-radius:0px") || !strings.Contains(htmlStr, "TyloSolution") {
		t.Fatalf("expected sharp-edged TyloSolution HTML template, got %s", htmlStr)
	}
	if strings.Contains(htmlStr, "<script>") {
		t.Fatalf("expected HTML escaping on greeting, got %s", htmlStr)
	}
}

func TestResendMissingKeyAndErrorStatus(t *testing.T) {
	cfg := &config.Config{AppEnv: "testing", EmailProvider: "resend", ResendAPIKey: ""}
	adapter := NewAdapter(cfg, logger.New("testing"))
	if err := adapter.Send("a@b.com", "Sub", "Body"); err == nil || !strings.Contains(err.Error(), "RESEND_API_KEY") {
		t.Fatalf("expected missing RESEND_API_KEY error, got %v", err)
	}

	cfg.ResendAPIKey = "re_invalid"
	adapter.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusUnauthorized,
				Body:       io.NopCloser(bytes.NewBufferString(`{"message":"Invalid API key"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	if err := adapter.Send("a@b.com", "Sub", "Body"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected 401 error from resend, got %v", err)
	}
}
