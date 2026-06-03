# API Catalog

> The HTTP API contract between the github-tracker backend and frontend. This is
> the single source of truth for the cross-side contract.

All endpoints are REST/JSON over HTTP. The frontend reaches them via
`frontend/src/lib/api.ts` using `VITE_API_BASE_URL` (default
`http://localhost:8080`); the backend serves them from `ADDR` (default `:8080`).

Any change to a request or response shape here **must** update both the backend
handler and `frontend/src/lib/api.ts` in the same PR.

## Endpoints

### `GET /healthz`

Service health check.

- **Method / path:** `GET /healthz` (registered on the mux as `"GET /healthz"`).
- **Auth:** none.
- **Request:** none (no path params, query, or body).
- **Response — 200 OK** (`Content-Type: application/json`):

  ```json
  { "status": "ok", "version": "<build version>" }
  ```

  | Field | Type | Notes |
  |-------|------|-------|
  | `status` | string | Always `"ok"` when the handler runs. |
  | `version` | string | Build-time `main.version` (default `"dev"`). |

- **Errors:** the handler itself defines no error responses. Standard
  `net/http` behavior applies (e.g. 404 for unmatched paths, 405 for a wrong
  method on a matched path).

  Backend type: `health.Status` (`backend/internal/health/health.go`).
  Frontend type: `Health` (`frontend/src/lib/api.ts`).

## How to add an endpoint

1. **Backend:** define the handler in an `internal/` package (return an
   `http.Handler`/`http.HandlerFunc`), then register it in
   `backend/cmd/server/main.go` on the mux with a method+path pattern, e.g.
   `mux.Handle("GET /repos", repos.Handler(...))`.
2. **Frontend:** add a typed function to `frontend/src/lib/api.ts` (reuse
   `getJSON<T>`), and define/mirror the request/response interface there.
3. **Contract:** document the new endpoint in this file (method, path, auth,
   request, response, errors) in the same PR.
