package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/httpx"
)

const (
	SessionCookieName = "tylo_session"
	CSRFCookieName    = "tylo_csrf"
	CSRFHeaderName    = "X-CSRF-Token"
)

// SecurityHeaders attaches strict HTTP security headers to every response.
func SecurityHeaders() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
			w.Header().Set("Cross-Origin-Resource-Policy", "same-site")
			if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// CORS enforces explicit origin allowlisting with credentials support.
func CORS(cfg *config.Config) func(http.Handler) http.Handler {
	var allowedList []string
	for _, part := range strings.Split(cfg.FrontendOrigin, ",") {
		clean := strings.TrimRight(strings.TrimSpace(part), "/")
		if clean != "" {
			allowedList = append(allowedList, clean)
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimRight(r.Header.Get("Origin"), "/")
			isAllowed := false
			for _, a := range allowedList {
				if origin == a {
					isAllowed = true
					break
				}
			}
			if !isAllowed && cfg.AppEnv == "development" && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
				isAllowed = true
			}
			if origin != "" && isAllowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, X-Request-Id")
				w.Header().Set("Access-Control-Expose-Headers", "X-CSRF-Token, X-Request-Id")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Set("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// CSRFProtection enforces double-submit cookie verification for cookie-authenticated state-changing requests.
func CSRFProtection() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			// Webhook endpoints use HMAC gateway signatures rather than browser cookies
			if strings.HasPrefix(r.URL.Path, "/api/v1/payments/webhooks/") {
				next.ServeHTTP(w, r)
				return
			}
			// Only enforce CSRF when a session cookie is present (state-changing authenticated actions)
			if _, err := r.Cookie(SessionCookieName); err != nil {
				next.ServeHTTP(w, r)
				return
			}
			csrfCookie, err := r.Cookie(CSRFCookieName)
			headerTok := r.Header.Get(CSRFHeaderName)
			if err != nil || csrfCookie.Value == "" || headerTok == "" || subtle.ConstantTimeCompare([]byte(csrfCookie.Value), []byte(headerTok)) != 1 {
				httpx.Error(w, http.StatusForbidden, "CSRF_VALIDATION_FAILED", "Invalid or missing CSRF token")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimiter provides sliding-window per-IP request throttling (especially for login/auth endpoints).
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
}

func (rl *RateLimiter) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := ClientIP(r) + ":" + r.URL.Path
			now := time.Now()
			cutoff := now.Add(-rl.window)

			rl.mu.Lock()
			if len(rl.buckets) > 5000 {
				for k, v := range rl.buckets {
					if len(v) == 0 || !v[len(v)-1].After(cutoff) {
						delete(rl.buckets, k)
					}
				}
			}
			list := rl.buckets[key]
			kept := list[:0]
			for _, ts := range list {
				if ts.After(cutoff) {
					kept = append(kept, ts)
				}
			}
			if len(kept) >= rl.limit {
				rl.buckets[key] = kept
				rl.mu.Unlock()
				httpx.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests; please wait and try again")
				return
			}
			kept = append(kept, now)
			rl.buckets[key] = kept
			rl.mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
