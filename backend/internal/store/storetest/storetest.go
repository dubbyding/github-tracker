// Package storetest provides a freshly-migrated database for integration tests.
package storetest

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/xuno/github-tracker/backend/internal/store"
)

// Fresh returns a Store backed by a clean, fully-migrated database: it drops and
// recreates the public schema, then applies every up-migration in order, so each
// test starts from an identical empty schema. It skips the test when no database
// is configured (TEST_DATABASE_URL, falling back to DATABASE_URL).
//
// WARNING: Fresh wipes the target database's public schema. Point it at a
// throwaway/local database via TEST_DATABASE_URL.
func Fresh(t *testing.T) *store.Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL/DATABASE_URL not set; skipping DB integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	st, err := store.New(ctx, dsn)
	if err != nil {
		t.Fatalf("storetest: connect: %v", err)
	}
	t.Cleanup(st.Close)

	if _, err := st.Pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatalf("storetest: reset schema: %v", err)
	}
	for _, f := range upMigrations(t) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("storetest: read %s: %v", f, err)
		}
		if _, err := st.Pool.Exec(ctx, string(b)); err != nil {
			t.Fatalf("storetest: apply %s: %v", filepath.Base(f), err)
		}
	}
	return st
}

// upMigrations returns the absolute paths of all *.up.sql files, sorted.
func upMigrations(t *testing.T) []string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	// backend/internal/store/storetest/storetest.go -> backend/migrations
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("storetest: read migrations dir: %v", err)
	}
	var ups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			ups = append(ups, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(ups)
	return ups
}
