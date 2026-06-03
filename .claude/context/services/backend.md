# Backend Service

> The Go HTTP/JSON API for github-tracker. Phase 2b complete: GitHub OAuth sign-in, cookie sessions, CORS + security headers, and authenticated `/api/me` + `/api/tenants` endpoints added on top of Phase 2a foundations (tenancy persistence, Redis sessions).

## Purpose

Serve the github-tracker REST API. Currently it exposes health and readiness endpoints;
it is the future home of GitHub repository/activity tracking endpoints.

Module: `github.com/xuno/github-tracker/backend` (Go 1.25). Third-party deps:
`github.com/jackc/pgx/v5` (Postgres pool) and `github.com/redis/go-redis/v9` (Redis client).

## Directory structure

```
backend/
  cmd/server/         main.go — executable entry point (bootstrap + shutdown)
  internal/config/    config.go — env loading + validation (Config struct, Load())
  internal/health/    health.go — liveness handler; ready.go — readiness handler + CheckFunc
  internal/store/     store.go — pgx Postgres connection pool (Store, New, Ping, Close)
  internal/store/storetest/  storetest.go — drops+recreates public schema, applies all migrations; Fresh() for DB integration tests
  internal/queue/     queue.go — go-redis client (Queue, New, Ping, Close)
  internal/tenancy/   tenancy.go — users/tenants/memberships repository (UpsertUser, CreateTenant, MembershipsForUser, GetMembership)
  internal/session/   session.go — Redis-backed opaque session store (NewStore, Create, UserID, Delete)
  internal/githubauth/ githubauth.go — GitHub OAuth provider (exchange code→token, fetch /user + /user/emails)
  internal/auth/      auth.go (Handler, interfaces, cookies) — oauth.go (login/callback/logout) — middleware.go (RequireUser) — api.go (/api/me, /api/tenants)
  migrations/         SQL migration files (golang-migrate; 000001_init, 000002_tenancy)
  Makefile            check / fmt / vet / lint / test / run / build / tidy / compose-up / migrate-up
  go.mod              module + Go version + deps
```

## Entry point — `cmd/server/main.go`

Bootstraps and runs the server:

1. Creates a JSON `slog` logger writing to stdout.
2. Calls `config.Load()` — fails fast if `DATABASE_URL` or `REDIS_URL` are absent.
3. Opens the Postgres pool via `store.New(ctx, cfg.DatabaseURL)`.
4. Opens the Redis client via `queue.New(ctx, cfg.RedisURL)`.
5. Builds an `http.ServeMux` and registers routes:
   - `GET /healthz` → `health.Handler(version)` (static liveness)
   - `GET /readyz` → `health.Readiness(map{"db": st.Ping, "redis": q.Ping})`
6. Constructs an `http.Server` with `ReadHeaderTimeout: 5s`.
7. Starts `ListenAndServe` in a goroutine; ignores `http.ErrServerClosed`.
8. Waits on `signal.NotifyContext` for `SIGINT`/`SIGTERM`, then calls
   `srv.Shutdown` with a **10s** timeout for graceful drain; deferred
   `st.Close()` and `q.Close()` also run on exit.

`version` is a package var defaulting to `"dev"`, overridable at build time:
`-ldflags "-X main.version=1.0.0"`.

## Key modules

### `internal/config`

- `type Config struct { Addr, DatabaseURL, RedisURL string }`
- `Load() (Config, error)` — reads env vars; applies `ADDR` default `:8080`;
  returns an error if `DATABASE_URL` or `REDIS_URL` are empty.

### `internal/health`

- `type Status struct { Status string; Version string }` (JSON: `status`, `version`)
- `Handler(version string) http.HandlerFunc` — writes `{"status":"ok","version":"<v>"}` (200).
- `type CheckFunc func(context.Context) error`
- `Readiness(checks map[string]CheckFunc) http.Handler` — runs all checks with a 3s
  deadline; responds 200 `{"status":"ok","checks":{...}}` when all pass, or
  503 `{"status":"degraded","checks":{...}}` if any fail.

### `internal/store`

- `type Store struct { Pool *pgxpool.Pool }`
- `New(ctx, dsn) (*Store, error)` — opens pgx pool and verifies connectivity.
- `Ping(ctx) error` — satisfies `health.CheckFunc`; used by `/readyz`.
- `Close()` — releases the pool.

### `internal/queue`

- `type Queue struct { Client *redis.Client }`
- `New(ctx, url) (*Queue, error)` — parses Redis URL, connects, and verifies connectivity.
- `Ping(ctx) error` — satisfies `health.CheckFunc`; used by `/readyz`.
- `Close() error` — closes the client.

### `internal/tenancy`

Repository for the three tenancy entities (backed by Postgres via migration `000002_tenancy`):

- `New(pool) *Repo` — constructor over a `*pgxpool.Pool`.
- `(r *Repo) UpsertUser(ctx, GitHubIdentity) (User, error)` — inserts/updates an `app_users` row on `github_user_id` conflict.
- `(r *Repo) CreateTenant(ctx, name, ownerUserID) (Tenant, error)` — creates a tenant and its owner membership **atomically** in one tx.
- `(r *Repo) MembershipsForUser(ctx, userID) ([]Membership, error)` — memberships with tenant details (`Tenant` populated).
- `(r *Repo) GetMembership(ctx, userID, tenantID) (Membership, error)` — returns `ErrNoMembership` if absent (`Tenant` not populated).
- Types: `Role` (`owner`/`admin`/`developer`), `User`, `Tenant`, `Membership`, `GitHubIdentity`; sentinel `ErrNoMembership`.

### `internal/githubauth`

GitHub OAuth provider. Stateless — given credentials, it drives the GitHub OAuth 2.0 exchange. `Provider` is an interface; `OAuth` is the real implementation (endpoints injectable via `WithEndpoint` for tests).

- `New(clientID, clientSecret, redirectURL string, opts ...Option) *OAuth` — constructor.
- `(o *OAuth) AuthCodeURL(state string) string` — builds the GitHub authorize URL with `read:user` + `user:email` scopes.
- `(o *OAuth) Exchange(ctx, code string) (tenancy.GitHubIdentity, error)` — exchanges the code for a token, then calls `GET /user` (and `GET /user/emails` if the profile email is private) to populate `tenancy.GitHubIdentity{ID, Login, Name, Email, AvatarURL}`.

### `internal/auth`

HTTP handlers + session middleware. `Handler` is a plain struct depending on small consumer interfaces (`sessionStore`, `userRepo`) satisfied by `*session.Store` and `*tenancy.Repo`.

- `Handler{Provider, Sessions, Users, FrontendURL, SecureCookies}` — constructed directly in `main.go` (Provider may be nil when OAuth is unconfigured → Login/Callback return 503).
- `(h *Handler) Login(w, r)` — sets `ght_oauth_state` cookie; redirects to GitHub.
- `(h *Handler) Callback(w, r)` — constant-time state check, exchanges code, upserts user, creates session, sets `ght_session` cookie, redirects to `FrontendURL`.
- `(h *Handler) Logout(w, r)` — deletes session from Redis, clears cookie (204).
- `(h *Handler) Me(w, r)` — requires auth; returns `{id,login,name,email,avatarUrl,tenants}`.
- `(h *Handler) CreateTenant(w, r)` — requires auth; validates name (non-empty, ≤100 chars, 1 MB body cap); returns 201 `{id,name,role}`.
- `(h *Handler) RequireUser(next http.Handler) http.Handler` — middleware; reads `ght_session`, resolves user via `session.UserID` + `tenancy.GetUser`, injects the `tenancy.User` into context; flat 401 on any failure. `UserFromContext(ctx)` reads it back.

### `internal/session`

Redis-backed opaque session store. Sessions are **not** in Postgres.

- `type Store struct` — holds a `*redis.Client` and a TTL.
- `NewStore(client, ttl) *Store` — constructor.
- `Create(ctx, userID) (sessionID string, error)` — generates a random opaque ID, stores `session:<id> → userID` with the configured TTL.
- `UserID(ctx, sessionID) (userID string, error)` — retrieves user id; returns `ErrNotFound` if absent/expired.
- `Delete(ctx, sessionID) error` — removes the session key (logout).
- Key format: `session:<base64url-random-id>`

### `internal/store/storetest`

Test helper for DB integration tests.

- `Fresh(t) *store.Store` — skips the test when `TEST_DATABASE_URL` (or `DATABASE_URL`) is unset; otherwise drops and recreates the `public` schema, applies all up-migrations in order, and returns a connected `*store.Store`. Registers `t.Cleanup` to close the pool.
- Ensures every integration test starts from an identical empty schema.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/healthz` | Liveness. Always 200 `{"status":"ok","version":"<v>"}`. |
| `GET` | `/readyz` | Readiness. Runs `db` + `redis` checks. 200 when all ok; 503 if any fail. Body: `{"status":"ok|degraded","checks":{"db":"ok|<err>","redis":"ok|<err>"}}`. |
| `GET` | `/auth/github/login` | Starts GitHub OAuth; sets `ght_oauth_state` cookie; 302→GitHub. 503 if not configured. |
| `GET` | `/auth/github/callback` | Validates state, exchanges code, upserts user, sets `ght_session` cookie, 302→`FRONTEND_URL`. |
| `POST` | `/auth/logout` | Deletes session; clears cookie; 204. |
| `GET` | `/api/me` | Auth required. Returns `{id,login,name,email,avatarUrl,tenants:[{id,name,role}]}`. 401 if unauthed. |
| `POST` | `/api/tenants` | Auth required. Body `{name}`. Creates tenant + owner membership. 201 `{id,name,role}`. 400/401. |

## Configuration / environment

| Var | Default | Purpose |
|-----|---------|---------|
| `DATABASE_URL` | *(required)* | Postgres DSN (e.g. `postgres://user:pass@localhost:5432/db`). |
| `REDIS_URL` | *(required)* | Redis URL (e.g. `redis://localhost:6380/0`). |
| `ADDR` | `:8080` | Listen address. |
| `GITHUB_CLIENT_ID` | *(required for OAuth)* | GitHub OAuth App client ID. |
| `GITHUB_CLIENT_SECRET` | *(required for OAuth)* | GitHub OAuth App client secret. |
| `OAUTH_REDIRECT_URL` | `http://localhost:8080/auth/github/callback` | Must match the callback URL registered in the GitHub OAuth App. |
| `FRONTEND_URL` | `http://localhost:5173` | After OAuth callback, the user is redirected here. Also used as the CORS allowed origin. |
| `COOKIE_SECURE` | `false` | Set `true` in production so session cookies are `Secure`. |
| `main.version` (build-time ldflag) | `dev` | Reported in `/healthz`. |

Server fails fast on startup if `DATABASE_URL` or `REDIS_URL` are missing or if
initial connectivity checks fail.

## Persistence

- **PostgreSQL** — pgx/v5 pool. SQL migrations live in `backend/migrations/`
  (managed by [golang-migrate](https://github.com/golang-migrate/migrate));
  run with `make migrate-up` (requires `DATABASE_URL` set).
- **Redis** — go-redis/v9 client. Used for the webhook queue, idempotency keys,
  and cached tokens/sessions.

## Local infrastructure

`docker-compose.yml` at the repo root provides Postgres (port 5432) and Redis
(host port 6380). Start/stop:

```bash
make -C backend compose-up    # starts containers
make -C backend compose-down  # stops containers
```

## Runtime flow

```
HTTP request → http.Server → ServeMux (method + path match) → handler → JSON response
```

- `GET /healthz`: returns `{"status":"ok","version":"<v>"}` immediately (no I/O).
- `GET /readyz`: pings Postgres and Redis sequentially under a shared 3s timeout; aggregates results.

## External integrations

None yet beyond Postgres and Redis. The eventual GitHub API integration belongs in a
new `internal/` package — keep external clients out of `cmd/server` and out of the
`health` package.

## Testing

- Table-driven tests using `net/http/httptest` (`NewRequest` + `NewRecorder`),
  decoding the response body and asserting status/fields.
- `internal/store`, `internal/queue`, `internal/tenancy`, and `internal/session`
  integration tests skip automatically when `DATABASE_URL`/`TEST_DATABASE_URL` /
  `REDIS_URL` are unset (safe for CI without infra).
- Run with `go test ./... -race -cover` (wired into `make -C backend check`).

### DB integration tests

DB integration tests rely on `storetest.Fresh`, which resets the shared schema between
runs. Because of this, the full infra suite **must** run serially:

```bash
TEST_DATABASE_URL="postgres://tracker:tracker@localhost:5432/tracker_test?sslmode=disable" \
REDIS_URL="redis://localhost:6380/0" \
go test -p 1 ./...
```

Use a throwaway database (e.g. `tracker_test`) — never point `TEST_DATABASE_URL` at the
dev database, as `storetest.Fresh` drops and recreates the `public` schema.

## Risks / gotchas

- **Auth via cookie session** — `/api/me` and `/api/tenants` require a valid `ght_session` cookie (set by the OAuth callback). GitHub OAuth App credentials (`GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`) must be configured for sign-in to work. Without them the login endpoint returns 503.
- **Config required at startup** — the server will not start without valid `DATABASE_URL`
  and `REDIS_URL`. In local dev, run `make compose-up` first.
- **Adding a route:** define the handler in an `internal/` package, then register
  it on the mux in `main.go` using a method+path pattern (`"GET /path"`). Mirror
  any new request/response types in `frontend/src/lib/api.ts` and document them in
  `../api-catalog.md`.
- Keep `cmd/server` thin (wiring only); put logic in `internal/` packages.
