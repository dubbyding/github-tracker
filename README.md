# github-tracker

Multi-tenant visibility into **which branch has been merged where**. Teams define their
branch flow (e.g. `feature → dev → qa → staging → main`, or fan-out like `feature → dev`
and `feature → qa` separately); the tracker watches GitHub merge events and shows, per
ticket/feature branch, how far it has propagated across environments — so developers can
see what's merged where and decide what's safe to promote or what's going live next.

> **Status:** early build. Phase 1 (foundation) is complete and verified. The product
> feature set is being built phase-by-phase — see [Roadmap](#roadmap).

## How it works

- Each environment is a long-lived branch; a tracked unit is a feature/ticket branch (e.g. `XDKB-123`).
- Companies connect via a **GitHub App** (one installation = one tenant); webhooks are auto-provisioned.
- Merged PRs (`pull_request`, authoritative) drive a **propagation engine** that records, per
  feature branch, which environment branches contain it.
- A **project** links one or more repos so a ticket is "live" only when it reaches `main` in
  every repo it touched.

Full design: [`.vibe/builds/merge-tracker/DESIGN.md`](.vibe/builds/merge-tracker/DESIGN.md).

## Stack

| Layer | Tech |
|-------|------|
| Backend | Go 1.25 — stdlib `net/http`, `log/slog`, `pgx` (Postgres), `go-redis` |
| Frontend | React 18 + TypeScript + Vite (Vitest for tests) |
| Data | PostgreSQL (source of truth) + Redis (webhook queue, idempotency, sessions) |
| Migrations | `golang-migrate` (SQL files in `backend/migrations/`) |
| Local infra | docker-compose (Postgres + Redis) |

## Repo layout

```
backend/    Go service        — see docs/standards/go-backend.md
frontend/   React + TS app     — see docs/standards/react-frontend.md
docs/standards/   Detailed coding standards (read before editing)
.claude/    Agentic context, standards, agent roles, project config
.vibe/      Execution system: build lifecycle, guards, plans, recaps
docker-compose.yml   Local Postgres + Redis
```

This repo follows an agentic workflow — start with [`AGENTS.md`](AGENTS.md) for the operating
contract and source-of-truth index.

## Prerequisites

- Go 1.25+ (`/usr/local/go/bin` on PATH)
- Node 18+ (Node 22 recommended)
- Docker (for local Postgres + Redis)
- `golang-migrate` CLI: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`

## Local development

```bash
# 1. Start infra (Postgres :5432, Redis :6380)
docker compose up -d

# 2. Apply migrations
cd backend
export DATABASE_URL="postgres://tracker:tracker@localhost:5432/tracker?sslmode=disable"
make migrate-up

# 3. Run the backend (serves :8080)
export REDIS_URL="redis://localhost:6380/0"
make run
#   GET /healthz  -> {"status":"ok","version":"dev"}
#   GET /readyz   -> {"status":"ok","checks":{"db":"ok","redis":"ok"}}

# 4. Run the frontend (Vite dev server)
npm --prefix frontend install
npm --prefix frontend run dev
```

Copy `backend/.env.example` for the expected environment variables. Never commit real `.env` files.

### GitHub OAuth (required for sign-in)

Sign-in uses GitHub OAuth. Create an OAuth App at <https://github.com/settings/developers> and set the callback URL to `http://localhost:8080/auth/github/callback`, then export:

```bash
export GITHUB_CLIENT_ID=your_client_id
export GITHUB_CLIENT_SECRET=your_client_secret
# Optional — only override if you change ports:
export OAUTH_REDIRECT_URL=http://localhost:8080/auth/github/callback
export FRONTEND_URL=http://localhost:5173
# Production only:
# export COOKIE_SECURE=true
```

| Var | Default | Purpose |
|-----|---------|---------|
| `GITHUB_CLIENT_ID` | *(required for OAuth)* | OAuth App client ID. |
| `GITHUB_CLIENT_SECRET` | *(required for OAuth)* | OAuth App client secret. |
| `OAUTH_REDIRECT_URL` | `http://localhost:8080/auth/github/callback` | Must match the callback registered in GitHub. |
| `FRONTEND_URL` | `http://localhost:5173` | CORS allowed origin; redirect target after OAuth. |
| `COOKIE_SECURE` | `false` | Set `true` in production (requires HTTPS). |

Without OAuth credentials the backend starts normally but `/auth/github/login` returns 503.

## Checks (run before claiming work done)

```bash
make -C backend check          # gofmt, go vet, golangci-lint, go test -race -cover
npm --prefix frontend run check # eslint, tsc --noEmit, vitest
```

## Docker

Both apps ship as multi-stage images:

```bash
# Backend -> distroless static, :8080
docker build -t github-tracker-backend ./backend --build-arg VERSION=$(git rev-parse --short HEAD)

# Frontend -> nginx static, :80 (API base URL baked at build time)
docker build -t github-tracker-frontend ./frontend --build-arg VITE_API_BASE_URL=https://api.example.com
```

The backend image needs `DATABASE_URL` and `REDIS_URL` at runtime.

Or run the whole stack (apps + infra) via compose — the apps live behind an `app` profile:

```bash
docker compose --profile app up -d --build
#   backend  -> http://localhost:8080
#   frontend -> http://localhost:8081
# Apply migrations once the DB is up: (cd backend && make migrate-up)
```

Plain `docker compose up -d` (no profile) starts infra only.

## Roadmap

Vertical-slice phases (each is an independently testable plan under `.vibe/builds/merge-tracker/plans/`):

1. **Foundation** — Postgres + Redis, config, `/readyz`, migrations ✅
2. **Auth & tenancy** — GitHub OAuth sign-in, sessions, tenants + roles ✅
3. Members & invitations — invite by email, role enforcement
4. GitHub App + repos + projects
5. Flow config — environment branches + edges (DAG)
6. Ingestion — webhook → queue → idempotent merge events
7. Propagation engine — where-is / going-next / out-of-order + project aggregation
8. Dashboard — onboarding, flow editor, propagation matrix

## License

[MIT](LICENSE) © 2026 Raj Maharjan.
