<!-- Recap of Phase 1 (Foundation) execution. -->
# Phase 1 — Foundation — RECAP

Branch: `feat/phase-1-foundation` · Status: **complete, reviewed (APPROVED), green**

## What shipped
- `docker-compose.yml` (Postgres 16 + Redis 7; Redis on host port **6380** to avoid a 6379 collision).
- `internal/config` — env load + validation (requires `DATABASE_URL`, `REDIS_URL`; `ADDR` default `:8080`).
- `internal/store` — pgx pool wrapper (`New`/`Ping`/`Close`).
- `internal/queue` — go-redis wrapper (`New`/`Ping`/`Close`).
- `internal/health` — added `CheckFunc` + `Readiness` handler (200 all-ok / 503 if any fail).
- `cmd/server/main.go` — `run() error` lifecycle: config → store → queue → `/healthz` + `/readyz` → graceful shutdown.
- `migrations/000001_init` (pgcrypto) + golang-migrate Makefile targets (`migrate-up/down`, `compose-up/down`).
- `.claude/context/services/backend.md` updated to match.

## Verification (evidence)
- `make -C backend check`: gofmt/vet clean, all tests pass (`-race -cover`); store/queue integration tests skip without infra.
- Live: `/healthz` → `{"status":"ok","version":"dev"}`; `/readyz` → `{"checks":{"db":"ok","redis":"ok"},"status":"ok"}`.
- Graceful SIGTERM exits 0 ("server stopped").
- `make migrate-up` applies + `migrate-down` rolls back cleanly.

## Decisions / deviations
- Adopted **go 1.25** (a transitive dep, `x/text`, requires >1.23); aligned standard docs.
- `main.go` refactored to `run() error` (over the plan's inline `os.Exit`) so deferred Close always runs.

## Deferred follow-ups (from final review — do NOT scope-creep into Phase 1)
1. **/readyz info-leak (MEDIUM):** raw pgx/redis error strings are returned in the body. Before any auth-gated/network-exposed routes (Phase 2+), return a generic `"unavailable"` and log the real error via slog.
2. **Test migration helper:** Phase 2 integration tests will need to create tables — add a `testutil` that opens a test DB + runs migrations.
3. **Pool config:** expose `MaxConns`/idle settings via config when load matters (not yet).
4. **pgcrypto (LOW):** unnecessary on PG13+ for `gen_random_uuid()`; kept for compatibility, harmless.

## Next
Phase 2 — Auth & tenancy (GitHub OAuth sign-in, sessions, `tenant`/`app_user`/`membership` + roles). Write `plans/phase-2-auth-tenancy.md` against the now-existing foundation.
