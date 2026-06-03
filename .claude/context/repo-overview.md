# Repo Overview

> Topology and durable facts for github-tracker: a Go backend + React/TypeScript frontend monorepo.

## Product intent

github-tracker is intended to track GitHub repositories and their activity. The
current codebase is a **health-check scaffold only** — there are no persistent
data models or business APIs yet. Treat this layer as the fact base that AGENTS.md
points to; extend it as real features land.

## Topology

```
backend/          Go service (deployable 1)  — see services/backend.md
frontend/         React + TS app (deployable 2) — see services/frontend.md
docs/standards/   Authoritative coding standards (read before editing)
.claude/          Project agent config + guards
.claude/context/         This reference-docs layer (durable facts)
```

Two independently deployable units. Backend = **Go only**. Frontend =
**React + TypeScript only**. No other backend language in `backend/`, no plain-JS
components in `frontend/`.

## The two deployables

| Unit | Stack | Responsibility |
|------|-------|----------------|
| `backend/` | Go 1.23, stdlib `net/http` | HTTP/JSON API. Currently exposes `GET /healthz`. |
| `frontend/` | React 18 + Vite + TypeScript + Vitest | Browser UI. Calls the backend via a central client. |

Go module path: `github.com/xuno/github-tracker/backend`.

## Shared API contract boundary

The two sides communicate over **REST/JSON over HTTP**. The contract is a hard
boundary:

- Frontend resolves the backend base URL from `VITE_API_BASE_URL`
  (default `http://localhost:8080`).
- Backend binds to `ADDR` (default `:8080`).
- All cross-side request/response shapes are the single source of truth in
  [`api-catalog.md`](./api-catalog.md). Any contract change must update both
  sides (backend handler + `frontend/src/lib/api.ts`) in the same PR.

## Build / test / run

| Action | Backend | Frontend |
|--------|---------|----------|
| Run dev | `make -C backend run` | `npm --prefix frontend run dev` |
| Build | `make -C backend build` | `npm --prefix frontend run build` |
| Full check (run before "done") | `make -C backend check` | `npm --prefix frontend run check` |

`make -C backend check` = gofmt + `go vet` + golangci-lint + `go test -race -cover`.
`npm --prefix frontend run check` = ESLint + `tsc --noEmit` typecheck + Vitest.

## Standards

Authoritative coding standards live in `docs/standards/`:

- `docs/standards/go-backend.md`
- `docs/standards/react-frontend.md`
- `docs/standards/agentic-workflow.md`

## Index

- [services/backend.md](./services/backend.md) — Go service internals
- [services/frontend.md](./services/frontend.md) — React app internals
- [api-catalog.md](./api-catalog.md) — HTTP API contract (source of truth)
- [data-models.md](./data-models.md) — persistent data models (none yet)
