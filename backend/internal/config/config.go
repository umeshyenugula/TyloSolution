package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds validated runtime configuration for TyloSolution.
type Config struct {
	AppEnv           string
	AppName          string
	AppURL           string
	APIURL           string
	FrontendOrigin   string
	Port             string
	DatabaseURL      string
	TestDatabaseURL  string
	AllowInMemoryDev bool

	SessionSecret      string
	CSRFSecret         string
	CookieSecure       bool
	CookieSameSite     string
	SessionTTL         time.Duration
	SessionIdleTimeout time.Duration

	EmailProvider string
	ResendAPIKey  string
	EmailFrom     string

	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string

	StorageLocalRoot string

	PublicVerifyBaseURL string
	FrontendDistDir     string
	MaxUploadBytes      int64
}

// Load reads environment variables and validates security invariants.
func Load() (*Config, error) {
	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	appURL := strings.TrimRight(getEnv("APP_URL", "http://localhost:8080"), "/")
	cfg := &Config{
		AppEnv:           appEnv,
		AppName:          getEnv("APP_NAME", "TyloSolution"),
		AppURL:           appURL,
		APIURL:           strings.TrimRight(getEnv("API_URL", appURL), "/"),
		FrontendOrigin:   strings.TrimRight(getEnv("FRONTEND_ORIGIN", appURL), "/"),
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		TestDatabaseURL:  os.Getenv("TEST_DATABASE_URL"),
		AllowInMemoryDev: getBool("ALLOW_IN_MEMORY_DEV", false),

		SessionSecret:      getEnv("SESSION_SECRET", "dev-only-session-secret-change-in-production-32chars"),
		CSRFSecret:         getEnv("CSRF_SECRET", "dev-only-csrf-secret-change-in-production-32chars"),
		CookieSecure:       getBool("COOKIE_SECURE", appEnv == "production" || appEnv == "staging"),
		CookieSameSite:     getEnv("COOKIE_SAME_SITE", "Lax"),
		SessionTTL:         time.Duration(getInt("SESSION_TTL_HOURS", 168)) * time.Hour,
		SessionIdleTimeout: time.Duration(getInt("SESSION_IDLE_MINUTES", 120)) * time.Minute,

		EmailProvider: strings.ToLower(getEnv("EMAIL_PROVIDER", func() string {
			if strings.TrimSpace(os.Getenv("RESEND_API_KEY")) != "" {
				return "resend"
			}
			return "log"
		}())),
		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		EmailFrom:    getEnv("EMAIL_FROM", "TyloSolution <noreply@tylosolution.org>"),

		RazorpayKeyID:         strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID")),
		RazorpayKeySecret:     strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET")),
		RazorpayWebhookSecret: strings.TrimSpace(os.Getenv("RAZORPAY_WEBHOOK_SECRET")),

		StorageLocalRoot: getEnv("STORAGE_LOCAL_ROOT", "./storage_data"),

		PublicVerifyBaseURL: strings.TrimRight(getEnv("PUBLIC_VERIFY_BASE_URL", appURL+"/verify"), "/"),
		FrontendDistDir:     strings.TrimSpace(os.Getenv("FRONTEND_DIST_DIR")),
		MaxUploadBytes:      int64(getInt("MAX_UPLOAD_MB", 10)) * 1024 * 1024,
	}

	if appEnv == "production" || appEnv == "staging" {
		if cfg.DatabaseURL == "" {
			return nil, fmt.Errorf("DATABASE_URL is required in %s environment", appEnv)
		}
		if len(cfg.SessionSecret) < 32 || strings.Contains(cfg.SessionSecret, "dev-only") || strings.Contains(cfg.SessionSecret, "replace-with") {
			return nil, fmt.Errorf("secure SESSION_SECRET (>=32 chars) is required in %s", appEnv)
		}
		if len(cfg.CSRFSecret) < 32 || strings.Contains(cfg.CSRFSecret, "dev-only") || strings.Contains(cfg.CSRFSecret, "replace-with") {
			return nil, fmt.Errorf("secure CSRF_SECRET (>=32 chars) is required in %s", appEnv)
		}
		if !cfg.CookieSecure {
			return nil, fmt.Errorf("COOKIE_SECURE must be true in %s", appEnv)
		}
		if cfg.FrontendOrigin == "*" {
			return nil, fmt.Errorf("wildcard FRONTEND_ORIGIN is forbidden in %s", appEnv)
		}
		if cfg.RazorpayKeyID == "" || cfg.RazorpayKeySecret == "" || cfg.RazorpayWebhookSecret == "" {
			return nil, fmt.Errorf("RAZORPAY_KEY_ID, RAZORPAY_KEY_SECRET, and RAZORPAY_WEBHOOK_SECRET are required in %s", appEnv)
		}
		if strings.Contains(strings.ToLower(cfg.RazorpayKeyID), "replace") ||
			strings.Contains(strings.ToLower(cfg.RazorpayKeySecret), "replace") ||
			strings.Contains(strings.ToLower(cfg.RazorpayWebhookSecret), "replace") {
			return nil, fmt.Errorf("placeholder Razorpay credentials are forbidden in %s", appEnv)
		}
		if cfg.RazorpayWebhookSecret == cfg.RazorpayKeySecret {
			return nil, fmt.Errorf("RAZORPAY_WEBHOOK_SECRET must be distinct from RAZORPAY_KEY_SECRET")
		}
		if appEnv == "production" && !strings.HasPrefix(cfg.RazorpayKeyID, "rzp_live_") {
			return nil, fmt.Errorf("production requires a live RAZORPAY_KEY_ID")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			return parsed
		}
	}
	return fallback
}
