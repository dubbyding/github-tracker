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

### `GET /auth/github/login`

Initiates the GitHub OAuth flow.

- **Method / path:** `GET /auth/github/login`.
- **Auth:** none.
- **Request:** none.
- **Response — 302 Found:** redirects to `https://github.com/login/oauth/authorize` with `client_id`, `scope`, and a random `state` value stored in an `ght_oauth_state` HttpOnly cookie (CSRF protection).
- **Response — 503 Service Unavailable:** returned when `GITHUB_CLIENT_ID` / `GITHUB_CLIENT_SECRET` are not configured.

### `GET /auth/github/callback`

Handles the GitHub OAuth callback after the user grants access.

- **Method / path:** `GET /auth/github/callback`.
- **Auth:** none (validates CSRF via `ght_oauth_state` cookie + `state` query param).
- **Request:** query params `code` and `state` set by GitHub.
- **Response — 302 Found:** on success, clears `ght_oauth_state`, sets a `ght_session` HttpOnly cookie (session token), and redirects to `FRONTEND_URL` (default `http://localhost:5173`).
- **Errors:** 400 if `state` mismatches; 502 if the GitHub token exchange fails.

### `POST /auth/logout`

Ends the current session.

- **Method / path:** `POST /auth/logout`.
- **Auth:** session cookie (`ght_session`); no-ops gracefully if absent.
- **Request:** none.
- **Response — 204 No Content:** session deleted from Redis; `ght_session` cookie cleared.

### `GET /api/me`

Returns the authenticated user's profile and tenant memberships.

- **Method / path:** `GET /api/me`.
- **Auth:** `ght_session` HttpOnly cookie (set by OAuth callback). Enforced by `RequireUser` middleware.
- **Request:** none.
- **Response — 200 OK** (`Content-Type: application/json`):

  ```json
  {
    "id": "<uuid>",
    "login": "octocat",
    "name": "The Octocat",
    "email": "octocat@github.com",
    "avatarUrl": "https://avatars.githubusercontent.com/...",
    "tenants": [
      { "id": "<uuid>", "name": "Acme Corp", "role": "owner" }
    ]
  }
  ```

  | Field | Type | Notes |
  |-------|------|-------|
  | `id` | string (UUID) | App user ID. |
  | `login` | string | GitHub username. |
  | `name` | string | GitHub display name. |
  | `email` | string | Primary GitHub email. |
  | `avatarUrl` | string | GitHub avatar URL. |
  | `tenants` | array | All tenant memberships for this user. |
  | `tenants[].id` | string (UUID) | Tenant ID. |
  | `tenants[].name` | string | Tenant display name. |
  | `tenants[].role` | string | `owner` \| `admin` \| `developer`. |

- **Errors:** 401 if no valid session.

  Frontend types: `Me`, `MeTenant` (`frontend/src/lib/api.ts`).

### `POST /api/tenants`

Creates a new tenant (company) with the caller as the `owner`.

- **Method / path:** `POST /api/tenants`.
- **Auth:** `ght_session` HttpOnly cookie. Enforced by `RequireUser` middleware.
- **Request body** (`application/json`):

  ```json
  { "name": "Acme Corp" }
  ```

- **Response — 201 Created** (`Content-Type: application/json`):

  ```json
  { "id": "<uuid>", "name": "Acme Corp", "role": "owner" }
  ```

- **Errors:** 400 if `name` is empty or exceeds 100 characters (1 MB request-body cap); 401 if unauthenticated.

  Frontend type: `MeTenant` (`frontend/src/lib/api.ts`).

## Auth notes

- **Session cookie:** `ght_session` — HttpOnly, `SameSite=Lax`; `Secure` when `COOKIE_SECURE=true` (production). Backed by Redis with a configurable TTL.
- **CSRF cookie:** `ght_oauth_state` — HttpOnly, short-lived; used only during the OAuth redirect/callback round-trip.
- **CORS:** scoped to `FRONTEND_URL`. Credentials are allowed (`Access-Control-Allow-Credentials: true`) only for that origin. All other origins receive no CORS headers.
- **Security headers:** `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin` applied by middleware in `main.go`.

## How to add an endpoint

1. **Backend:** define the handler in an `internal/` package (return an
   `http.Handler`/`http.HandlerFunc`), then register it in
   `backend/cmd/server/main.go` on the mux with a method+path pattern, e.g.
   `mux.Handle("GET /repos", repos.Handler(...))`.
2. **Frontend:** add a typed function to `frontend/src/lib/api.ts` (reuse
   `getJSON<T>`), and define/mirror the request/response interface there.
3. **Contract:** document the new endpoint in this file (method, path, auth,
   request, response, errors) in the same PR.
