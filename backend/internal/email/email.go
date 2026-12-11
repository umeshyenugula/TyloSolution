package email

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/tylosolution/platform/internal/config"
)

// Sender delivers transactional emails (verification, invitations, password resets, offers, receipts, certificates).
type Sender interface {
	Send(to, subject, body string) error
	SendTemplate(to, subject string, tpl Template) error
}

// Adapter delivers transactional emails using the Resend REST API (with safe log fallback for offline dev/tests).
type Adapter struct {
	cfg           *config.Config
	log           *slog.Logger
	resendBaseURL string
	httpClient    *http.Client
}

func NewAdapter(cfg *config.Config, log *slog.Logger) *Adapter {
	return &Adapter{
		cfg:           cfg,
		log:           log,
		resendBaseURL: "https://api.resend.com",
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SendTemplate renders a sharp-edged classic HTML + plain-text email and dispatches it.
func (a *Adapter) SendTemplate(to, subject string, tpl Template) error {
	textBody, htmlBody := RenderTemplate(tpl)
	return a.dispatch(to, subject, textBody, htmlBody)
}

// Send dispatches a plain-text body wrapped cleanly in the standard sharp-edged template.
func (a *Adapter) Send(to, subject, body string) error {
	textBody, htmlBody := RenderTemplate(Template{
		Category: "Notification",
		Heading:  subject,
		Greeting: "Hello,",
		Intro:    body,
	})
	if textBody == "" {
		textBody = body
	}
	return a.dispatch(to, subject, body, htmlBody)
}

func (a *Adapter) dispatch(to, subject, textBody, htmlBody string) error {
	to = strings.TrimSpace(to)
	if to == "" {
		return errors.New("recipient email address is required")
	}

	provider := strings.ToLower(strings.TrimSpace(a.cfg.EmailProvider))
	if provider == "" && strings.TrimSpace(a.cfg.ResendAPIKey) != "" {
		provider = "resend"
	}

	if provider == "resend" {
		apiKey := strings.TrimSpace(a.cfg.ResendAPIKey)
		if apiKey == "" {
			return errors.New("RESEND_API_KEY is required when EMAIL_PROVIDER=resend")
		}
		fromAddr := strings.TrimSpace(a.cfg.EmailFrom)
		if fromAddr == "" {
			fromAddr = "TyloSolution <onboarding@resend.dev>"
		}
		payload, err := json.Marshal(map[string]any{
			"from":    fromAddr,
			"to":      []string{to},
			"subject": subject,
			"text":    textBody,
			"html":    htmlBody,
		})
		if err != nil {
			return err
		}
		endpoint := strings.TrimRight(a.resendBaseURL, "/") + "/emails"
		req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := a.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("resend request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 300 {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("resend api error (%d): %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
		}
		if a.log != nil {
			a.log.Info("transactional_email_dispatched", "provider", "resend", "to", to, "subject", subject)
		}
		return nil
	}

	// Offline development/test log mode (never logs plaintext tokens/bodies in staging or production).
	if a.log != nil {
		if a.cfg.AppEnv == "development" || a.cfg.AppEnv == "testing" {
			a.log.Info("transactional_email_dispatched", "provider", "log", "to", to, "subject", subject, "preview", textBody)
		} else {
			a.log.Info("transactional_email_dispatched", "provider", "log", "to", to, "subject", subject)
		}
	}
	return nil
}
