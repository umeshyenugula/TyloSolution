package logger

import (
	"log/slog"
	"os"
	"strings"
)

// New creates a structured JSON logger configured for the current environment.
func New(env string) *slog.Logger {
	level := slog.LevelInfo
	if strings.EqualFold(env, "development") || strings.EqualFold(env, "testing") {
		level = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			key := strings.ToLower(a.Key)
			if strings.Contains(key, "password") ||
				strings.Contains(key, "secret") ||
				strings.Contains(key, "token") ||
				strings.Contains(key, "signature") ||
				strings.Contains(key, "cookie") {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}
