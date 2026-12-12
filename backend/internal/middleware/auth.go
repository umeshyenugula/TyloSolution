package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/tylosolution/platform/internal/auth"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/httpx"
)

// Authenticate validates the HttpOnly session cookie against server-side auth_sessions.
func Authenticate(store database.Store, cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(SessionCookieName)
			if err != nil || c.Value == "" {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}

			sess, err := store.GetSessionByTokenHash(r.Context(), auth.HashToken(c.Value))
			if err != nil || sess.RevokedAt != nil {
				httpx.Error(w, http.StatusUnauthorized, "SESSION_INVALID", "Session is invalid or revoked")
				return
			}

			now := time.Now().UTC()
			if now.After(sess.ExpiresAt) || now.Sub(sess.LastActivityAt) > cfg.SessionIdleTimeout {
				_ = store.RevokeSession(r.Context(), sess.ID)
				httpx.Error(w, http.StatusUnauthorized, "SESSION_EXPIRED", "Session has expired")
				return
			}

			user, err := store.GetUserByID(r.Context(), sess.UserID)
			if err != nil || user.AccountStatus != domain.AccountActive {
				httpx.Error(w, http.StatusUnauthorized, "ACCOUNT_INACTIVE", "Account is not active")
				return
			}

			if now.Sub(sess.LastActivityAt) > 2*time.Minute {
				_ = store.TouchSession(r.Context(), sess.ID, now)
			}
			w.Header().Set("Cache-Control", "no-store")

			ctx := context.WithValue(r.Context(), CtxUser, user)
			ctx = context.WithValue(ctx, CtxSession, sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole enforces strict backend role isolation.
func RequireRole(allowed ...domain.Role) func(http.Handler) http.Handler {
	allowedSet := make(map[domain.Role]bool, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := CurrentUser(r.Context())
			if user == nil {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}
			if !allowedSet[user.Role] {
				httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this resource")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func CurrentUser(ctx context.Context) *domain.User {
	if u, ok := ctx.Value(CtxUser).(*domain.User); ok {
		return u
	}
	return nil
}

func CurrentSession(ctx context.Context) *domain.AuthSession {
	if s, ok := ctx.Value(CtxSession).(*domain.AuthSession); ok {
		return s
	}
	return nil
}
