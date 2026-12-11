package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/tylosolution/platform/internal/database"
)

// TestPostgresMigrationsAndStore verifies SQL migrations and PgStore queries when TEST_DATABASE_URL is provided.
func TestPostgresMigrationsAndStore(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping live PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := database.ConnectPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	pg := database.NewPgStore(pool)
	tracks, err := pg.ListTracks(ctx, database.TrackFilter{})
	if err != nil {
		t.Fatalf("list tracks: %v", err)
	}
	if len(tracks) == 0 {
		t.Fatalf("expected seeded published internship tracks")
	}
}
