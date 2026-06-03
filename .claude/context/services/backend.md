# Backend Service

> The Go HTTP/JSON API for github-tracker. Currently a health-check scaffold.

## Purpose

Serve the github-tracker REST API. Today it exposes a single health endpoint;
it is the future home of GitHub repository/activity tracking endpoints.

Module: `github.com/xuno/github-tracker/backend` (Go 1.23, stdlib only — no
third-party deps in `go.mod`).

## Directory structure

```
backend/
  cmd/server/         main.go — executable entry point (bootstrap + shutdown)
  internal/health/    health.go, health_test.go — health reporting package
  Makefile            check / fmt / vet / lint / test / run / build / tidy
  go.mod              module + Go version
```

## Entry point — `cmd/server/main.go`

Bootstraps and runs the server:

1. Creates a JSON `slog` logger writing to stdout.
2. Reads `ADDR` env var (default `:8080`) via a local `envOr` helper.
3. Builds an `http.ServeMux` and registers routes with method-aware patterns,
   e.g. `mux.Handle("GET /healthz", health.Handler(version))`.
4. Constructs an `http.Server` with `ReadHeaderTimeout: 5s`.
5. Starts `ListenAndServe` in a goroutine; ignores `http.ErrServerClosed`,
   exits(1) on any other listen error.
6. Waits on `signal.NotifyContext` for `SIGINT`/`SIGTERM`, then calls
   `srv.Shutdown` with a **10s** timeout for graceful drain.

`version` is a package var defaulting to `"dev"`, overridable at build time:
`-ldflags "-X main.version=1.0.0"`.

## Key modules

### `internal/health`

- `type Status struct { Status string `json:"status"`; Version string `json:"version"` }`
- `Handler(version string) http.HandlerFunc` — returns a handler that sets
  `Content-Type: application/json` and encodes `Status{Status: "ok", Version: version}`.
- Stateless; no dependencies beyond `encoding/json` and `net/http`.

## Runtime flow

```
HTTP request → http.Server → ServeMux (method + path match) → handler → JSON response
```

For `GET /healthz`: mux routes to `health.Handler`, which writes
`{"status":"ok","version":"<version>"}` with HTTP 200.

## Configuration / environment

| Var | Default | Purpose |
|-----|---------|---------|
| `ADDR` | `:8080` | Listen address. |
| `main.version` (build-time ldflag, not env) | `dev` | Reported in `/healthz`. |

No secrets in code; configuration is via env vars.

## External integrations

None yet. The eventual GitHub API integration (for repo/activity tracking)
belongs in a new `internal/` package when added — keep external clients out of
`cmd/server` and out of the `health` package.

## Testing

- Table-driven tests using `net/http/httptest` (`NewRequest` + `NewRecorder`),
  decoding the response body and asserting status/fields. See `health_test.go`.
- Run with `go test ./... -race -cover` (wired into `make -C backend check`).

## Risks / gotchas

- **No auth** on any route yet. Add authn/authz before exposing non-public data.
- **No persistence** yet — the service is fully stateless.
- **Adding a route:** define the handler in an `internal/` package, then register
  it on the mux in `main.go` using a method+path pattern (`"GET /path"`). Mirror
  any new request/response types in `frontend/src/lib/api.ts` and document them in
  `../api-catalog.md`.
- Keep `cmd/server` thin (wiring only); put logic in `internal/` packages.
