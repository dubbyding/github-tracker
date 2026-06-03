# Phase 1: Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stand up the backend's persistence + queue foundation — Postgres (pgx) and Redis (go-redis) wired through a config layer, with migration tooling and a `/readyz` endpoint that reports dependency health.

**Architecture:** A small `config` package loads/validates env. `store` wraps a pgx pool; `queue` wraps a go-redis client; each exposes `New`, `Ping`, `Close`. `main.go` loads config, opens both, and serves `/healthz` (static) + `/readyz` (live dependency check). Integration tests skip cleanly when infra env vars are unset, so `make check` stays green without Docker.

**Tech Stack:** Go 1.25, stdlib `net/http`/`log/slog`, `jackc/pgx/v5`, `redis/go-redis/v9`, `golang-migrate` (CLI, SQL files), docker-compose for local Postgres 16 + Redis 7.

---

## File structure (this phase)

- Create: `docker-compose.yml` — local Postgres + Redis
- Modify: `backend/.env.example` — add `DATABASE_URL`, `REDIS_URL`
- Create: `backend/internal/config/config.go` + `config_test.go` — env loading
- Create: `backend/internal/store/store.go` + `store_test.go` — pgx pool
- Create: `backend/internal/queue/queue.go` + `queue_test.go` — redis client
- Create: `backend/internal/health/ready.go` + `ready_test.go` — readiness handler
- Modify: `backend/cmd/server/main.go` — wire config, store, queue, `/readyz`
- Create: `backend/migrations/000001_init.up.sql` / `.down.sql`
- Modify: `backend/Makefile` — `migrate-up/down`, `compose-up/down`

---

## Task 1: Local infra (docker-compose) + env example

**Files:**
- Create: `docker-compose.yml`
- Modify: `backend/.env.example`

- [ ] **Step 1: Write `docker-compose.yml`** (repo root)

```yaml
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_USER: tracker
      POSTGRES_PASSWORD: tracker
      POSTGRES_DB: tracker
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U tracker"]
      interval: 5s
      timeout: 3s
      retries: 5

  redis:
    image: redis:7
    # Host port 6380 avoids colliding with other local redis on 6379.
    ports:
      - "6380:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

volumes:
  pgdata:
```

- [ ] **Step 2: Append to `backend/.env.example`**

```bash
# Postgres (local docker-compose default)
DATABASE_URL=postgres://tracker:tracker@localhost:5432/tracker?sslmode=disable
# Redis (local docker-compose default)
REDIS_URL=redis://localhost:6380/0
```

- [ ] **Step 3: Start infra and verify**

Run: `docker compose up -d && docker compose ps`
Expected: both `postgres` and `redis` show `healthy`.

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml backend/.env.example
git commit -m "chore: add local postgres+redis compose and env example"
```

---

## Task 2: Add dependencies

**Files:**
- Modify: `backend/go.mod`, `backend/go.sum`

- [ ] **Step 1: Add modules** (from `backend/`)

Run:
```bash
cd backend
go get github.com/jackc/pgx/v5@latest
go get github.com/redis/go-redis/v9@latest
go mod tidy
```
Expected: `go.mod` now lists `github.com/jackc/pgx/v5` and `github.com/redis/go-redis/v9`.

- [ ] **Step 2: Verify build still compiles**

Run: `go build ./...`
Expected: no output, exit 0.

- [ ] **Step 3: Commit**

```bash
git add backend/go.mod backend/go.sum
git commit -m "chore: add pgx and go-redis dependencies"
```

---

## Task 3: `config` package

**Files:**
- Create: `backend/internal/config/config.go`
- Test: `backend/internal/config/config_test.go`

- [ ] **Step 1: Write the failing test**

```go
package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantErr     bool
		wantAddr    string
		wantDB      string
	}{
		{
			name:    "all set",
			env:     map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y", "ADDR": ":9000"},
			wantAddr: ":9000",
			wantDB:   "postgres://x",
		},
		{
			name:     "default addr",
			env:      map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y"},
			wantAddr: ":8080",
			wantDB:   "postgres://x",
		},
		{
			name:    "missing database url",
			env:     map[string]string{"REDIS_URL": "redis://y"},
			wantErr: true,
		},
		{
			name:    "missing redis url",
			env:     map[string]string{"DATABASE_URL": "postgres://x"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "")
			t.Setenv("REDIS_URL", "")
			t.Setenv("ADDR", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", got.Addr, tt.wantAddr)
			}
			if got.DatabaseURL != tt.wantDB {
				t.Errorf("DatabaseURL = %q, want %q", got.DatabaseURL, tt.wantDB)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/config/...`
Expected: FAIL — `undefined: Load`.

- [ ] **Step 3: Write minimal implementation**

```go
// Package config loads and validates process configuration from the environment.
package config

import (
	"fmt"
	"os"
)

// Config holds all runtime configuration for the server.
type Config struct {
	Addr        string
	DatabaseURL string
	RedisURL    string
}

// Load reads configuration from the environment, applying defaults and
// validating required values.
func Load() (Config, error) {
	c := Config{
		Addr:        envOr("ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: DATABASE_URL is required")
	}
	if c.RedisURL == "" {
		return Config{}, fmt.Errorf("config: REDIS_URL is required")
	}
	return c, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test ./internal/config/...`
Expected: PASS (ok).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/config/
git commit -m "feat: add config package with env loading and validation"
```

---

## Task 4: `store` package (pgx pool)

**Files:**
- Create: `backend/internal/store/store.go`
- Test: `backend/internal/store/store_test.go`

- [ ] **Step 1: Write the implementation**

```go
// Package store owns the PostgreSQL connection pool.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps a pgx connection pool.
type Store struct {
	Pool *pgxpool.Pool
}

// New opens a connection pool against dsn and verifies connectivity.
func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	return &Store{Pool: pool}, nil
}

// Ping verifies the database is reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.Pool.Ping(ctx)
}

// Close releases all pooled connections.
func (s *Store) Close() {
	s.Pool.Close()
}
```

- [ ] **Step 2: Write the integration test (skips without infra)**

```go
package store

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewAndPing(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s, err := New(ctx, dsn)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer s.Close()

	if err := s.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestNewBadDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := New(ctx, "postgres://bad:bad@127.0.0.1:1/none?sslmode=disable&connect_timeout=1"); err == nil {
		t.Fatal("expected error for unreachable database, got nil")
	}
}
```

- [ ] **Step 3: Run tests**

Run (no infra): `cd backend && go test ./internal/store/...`
Expected: PASS — `TestNewAndPing` skipped, `TestNewBadDSN` passes.

Run (with infra): `cd backend && DATABASE_URL="postgres://tracker:tracker@localhost:5432/tracker?sslmode=disable" go test ./internal/store/...`
Expected: PASS — both run.

- [ ] **Step 4: Commit**

```bash
git add backend/internal/store/
git commit -m "feat: add store package wrapping pgx pool"
```

---

## Task 5: `queue` package (redis client)

**Files:**
- Create: `backend/internal/queue/queue.go`
- Test: `backend/internal/queue/queue_test.go`

- [ ] **Step 1: Write the implementation**

```go
// Package queue owns the Redis client used for the webhook queue, idempotency
// keys, and cached tokens/sessions.
package queue

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Queue wraps a Redis client.
type Queue struct {
	Client *redis.Client
}

// New parses a redis URL, connects, and verifies connectivity.
func New(ctx context.Context, url string) (*Queue, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("queue: parse url: %w", err)
	}
	client := redis.NewClient(opt)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("queue: ping: %w", err)
	}
	return &Queue{Client: client}, nil
}

// Ping verifies Redis is reachable.
func (q *Queue) Ping(ctx context.Context) error {
	return q.Client.Ping(ctx).Err()
}

// Close releases the client.
func (q *Queue) Close() error {
	return q.Client.Close()
}
```

- [ ] **Step 2: Write the integration test (skips without infra)**

```go
package queue

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewAndPing(t *testing.T) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL not set; skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q, err := New(ctx, url)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer q.Close()

	if err := q.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestNewBadURL(t *testing.T) {
	ctx := context.Background()
	if _, err := New(ctx, "not-a-redis-url"); err == nil {
		t.Fatal("expected parse error, got nil")
	}
}
```

- [ ] **Step 3: Run tests**

Run (no infra): `cd backend && go test ./internal/queue/...`
Expected: PASS — `TestNewAndPing` skipped, `TestNewBadURL` passes.

- [ ] **Step 4: Commit**

```bash
git add backend/internal/queue/
git commit -m "feat: add queue package wrapping redis client"
```

---

## Task 6: Readiness handler

**Files:**
- Create: `backend/internal/health/ready.go`
- Test: `backend/internal/health/ready_test.go`

- [ ] **Step 1: Write the failing test**

```go
package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadiness(t *testing.T) {
	tests := []struct {
		name       string
		checks     map[string]CheckFunc
		wantStatus int
		wantBody   map[string]string
	}{
		{
			name: "all ok",
			checks: map[string]CheckFunc{
				"db":    func(context.Context) error { return nil },
				"redis": func(context.Context) error { return nil },
			},
			wantStatus: http.StatusOK,
			wantBody:   map[string]string{"db": "ok", "redis": "ok"},
		},
		{
			name: "one failing",
			checks: map[string]CheckFunc{
				"db":    func(context.Context) error { return nil },
				"redis": func(context.Context) error { return errors.New("down") },
			},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   map[string]string{"db": "ok", "redis": "down"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			Readiness(tt.checks).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var body struct {
				Checks map[string]string `json:"checks"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			for k, want := range tt.wantBody {
				if body.Checks[k] != want {
					t.Errorf("checks[%q] = %q, want %q", k, body.Checks[k], want)
				}
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/health/... -run TestReadiness`
Expected: FAIL — `undefined: CheckFunc` / `undefined: Readiness`.

- [ ] **Step 3: Write minimal implementation**

```go
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// CheckFunc reports whether a dependency is healthy.
type CheckFunc func(context.Context) error

// Readiness returns a handler that runs every check and reports per-dependency
// status. It responds 200 only when all checks pass, otherwise 503.
func Readiness(checks map[string]CheckFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		results := make(map[string]string, len(checks))
		ok := true
		for name, check := range checks {
			if err := check(ctx); err != nil {
				results[name] = err.Error()
				ok = false
			} else {
				results[name] = "ok"
			}
		}

		status := "ok"
		code := http.StatusOK
		if !ok {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": status,
			"checks": results,
		})
	})
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test ./internal/health/...`
Expected: PASS (existing health tests + new readiness tests).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/health/ready.go backend/internal/health/ready_test.go
git commit -m "feat: add readiness handler reporting dependency health"
```

---

## Task 7: Wire config + store + queue + /readyz into main.go

**Files:**
- Modify: `backend/cmd/server/main.go`

- [ ] **Step 1: Replace `main.go` with the wired version**

```go
// Command server starts the github-tracker HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xuno/github-tracker/backend/internal/config"
	"github.com/xuno/github-tracker/backend/internal/health"
	"github.com/xuno/github-tracker/backend/internal/queue"
	"github.com/xuno/github-tracker/backend/internal/store"
)

// version is overridable at build time: -ldflags "-X main.version=1.0.0".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("store init failed", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	q, err := queue.New(ctx, cfg.RedisURL)
	if err != nil {
		logger.Error("queue init failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = q.Close() }()

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", health.Handler(version))
	mux.Handle("GET /readyz", health.Readiness(map[string]health.CheckFunc{
		"db":    st.Ping,
		"redis": q.Ping,
	}))

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("server starting", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
	logger.Info("server stopped")
}
```

Note: `st.Ping` and `q.Ping` satisfy `health.CheckFunc` (`func(context.Context) error`) directly.

- [ ] **Step 2: Verify it builds**

Run: `cd backend && go build ./...`
Expected: exit 0.

- [ ] **Step 3: Smoke test against live infra**

Run:
```bash
cd backend
export DATABASE_URL="postgres://tracker:tracker@localhost:5432/tracker?sslmode=disable"
export REDIS_URL="redis://localhost:6380/0"
go run ./cmd/server &
sleep 1
curl -s localhost:8080/healthz; echo
curl -s localhost:8080/readyz; echo
kill %1
```
Expected: `/healthz` → `{"status":"ok","version":"dev"}`; `/readyz` → `{"checks":{"db":"ok","redis":"ok"},"status":"ok"}`.

- [ ] **Step 4: Commit**

```bash
git add backend/cmd/server/main.go
git commit -m "feat: wire config, store, queue, and /readyz into server"
```

---

## Task 8: Migration tooling + initial migration

**Files:**
- Create: `backend/migrations/000001_init.up.sql`
- Create: `backend/migrations/000001_init.down.sql`
- Modify: `backend/Makefile`

- [ ] **Step 1: Write the initial migration**

`backend/migrations/000001_init.up.sql`:
```sql
-- Enable gen_random_uuid() for UUID primary keys used by later phases.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
```

`backend/migrations/000001_init.down.sql`:
```sql
DROP EXTENSION IF EXISTS pgcrypto;
```

- [ ] **Step 2: Add Makefile targets**

Append to `backend/Makefile`:
```make
.PHONY: compose-up compose-down migrate-up migrate-down

compose-up:
	docker compose -f ../docker-compose.yml up -d

compose-down:
	docker compose -f ../docker-compose.yml down

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1
```

Also add `compose-up compose-down migrate-up migrate-down` to the existing top `.PHONY` line if you prefer a single declaration (optional).

- [ ] **Step 3: Run the migration**

Run (requires `golang-migrate` CLI — see Prereqs):
```bash
cd backend
export DATABASE_URL="postgres://tracker:tracker@localhost:5432/tracker?sslmode=disable"
make migrate-up
```
Expected: `1/u init` applied; psql `\dx` shows the `pgcrypto` extension.

- [ ] **Step 4: Commit**

```bash
git add backend/migrations/ backend/Makefile
git commit -m "chore: add golang-migrate tooling and initial pgcrypto migration"
```

---

## Task 9: Verify the whole phase + update context docs

**Files:**
- Modify: `.claude/context/services/backend.md` (note new packages + /readyz)

- [ ] **Step 1: Run the full backend check**

Run: `cd backend && make check`
Expected: gofmt clean, vet clean, golangci-lint clean (or skipped), all tests PASS (integration ones skip without env, or pass with infra up).

- [ ] **Step 2: Update backend context doc**

In `.claude/context/services/backend.md`, under directory structure / key modules, add: `internal/config` (env), `internal/store` (pgx pool), `internal/queue` (redis), and the `/readyz` endpoint (dependency health). Update env vars to include `DATABASE_URL`, `REDIS_URL`. Note migrations live in `backend/migrations/`.

- [ ] **Step 3: Commit**

```bash
git add .claude/context/services/backend.md
git commit -m "docs: record config/store/queue packages and /readyz in backend context"
```

---

## Prerequisites for execution

- **Docker** (or local Postgres 16 + Redis 7). Start with `docker compose up -d`.
- **Go toolchain** on PATH: `export PATH="/usr/local/go/bin:$PATH"`.
- **golang-migrate CLI**: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest` (binary lands in `$(go env GOPATH)/bin`; ensure it's on PATH).

## Definition of done (Phase 1)

- `make -C backend check` green (with `PATH` including Go).
- `docker compose up -d`, then `go run ./cmd/server` serves `/healthz` and `/readyz` (both `ok`).
- `make migrate-up` applies `000001_init`.
- Commits are small and conventional; `.claude/context/services/backend.md` updated.
- Reviewed in a separate pass before Phase 2.
