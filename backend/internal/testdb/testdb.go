// Package testdb gives a test its own Postgres database (ship's kit/pgtest).
// Gated on SHIP_TEST_DSN: `ship check` starts the compose db image and sets
// it; by hand, `docker compose up -d db` and
// SHIP_TEST_DSN=postgres://riptide:riptide@localhost:5432/riptide?sslmode=disable.
package testdb

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers "pgx" for pgtest
	"github.com/trick77/ship/kit/pgtest"
)

const driver = "pgx"

// DSN creates a fresh, unmigrated database, drops it at cleanup, and returns
// its DSN. Skips the test when SHIP_TEST_DSN is unset.
func DSN(t testing.TB) string {
	t.Helper()
	if os.Getenv(pgtest.EnvDSN) == "" && os.Getenv("RIPTIDE_TEST_DSN") != "" {
		// Skipping would pass every DB test without running one.
		t.Fatalf("RIPTIDE_TEST_DSN was renamed to SHIP_TEST_DSN: set that instead")
	}
	return pgtest.Empty(t, driver)
}

// Template is a database migrated once per test process by migrate; take a
// clone per test with its DSN method and Close it in TestMain. migrate is the
// caller's (store.Open, then Migrate): testdb cannot import store, whose own
// tests use it.
func Template(migrate func(ctx context.Context, dsn string) error) *pgtest.Template {
	return &pgtest.Template{Driver: driver, Migrate: migrate}
}

// Pool opens a plain pool on dsn for assertions, closed at cleanup.
func Pool(t testing.TB, dsn string) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 2 // parallel tests share one server's 100 connections (pgtest.MaxLive)
	p, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}
