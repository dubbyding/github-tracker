<!-- Safety guards for github-tracker, derived from this repo's real risks. Walk every category before a change is "done". -->
# GUARDS — safety checklist for github-tracker changes

Hard constraints on every change. Consulted at plan time, enforced at implement time,
and walked explicitly by the reviewer in `REVIEW.md`. An unaddressed guard fails review.

Each item is a check: it must be answered, not skipped. "N/A" is a valid answer only
when the change genuinely does not touch that area — and the reviewer confirms it.

## Auth & permissions

> Current state: there is **no authentication or authorization** in the codebase yet.

- [ ] Any new endpoint that exposes data **explicitly states its auth stance** in
      `GOAL.md`/`DESIGN.md` (e.g. "public, no auth — health-check style" or
      "MUST require auth — blocked until auth lands").
- [ ] No endpoint silently exposes data that should be protected. If auth is missing
      and the data is sensitive, the change is blocked, not shipped open.
- [ ] No "temporary" open endpoint is added without a written follow-up to gate it.

## Data integrity

> Current state: there is **no persistence** yet (`.claude/context/data-models.md`).

- [ ] Inputs are validated before use; malformed input is rejected with a clear error,
      not silently coerced.
- [ ] When persistence lands, writes are consistent and partial failures cannot leave
      half-written state. Document the integrity assumption in `DESIGN.md`.
- [ ] No data is dropped, truncated, or reshaped without it being stated in the contract.

## Idempotency

- [ ] Operations that can be retried (client retry, GitHub webhook redelivery, future
      job reruns) are **safe to run more than once** — no duplicate side effects.
- [ ] Where idempotency is not possible, it is called out explicitly with the risk noted.

## External contracts (backend ↔ frontend)

> The REST/JSON contract is the single source of truth in `.claude/context/api-catalog.md`.

- [ ] Any change to a request/response shape updates **both sides in the same change**:
      the Go handler **and** `frontend/src/lib/api.ts`.
- [ ] The same change updates **`.claude/context/api-catalog.md`** — the catalog never lags the code.
- [ ] Field renames/removals are treated as breaking; the impact on the other side is stated.
- [ ] Base-URL / address config (`VITE_API_BASE_URL`, `ADDR`) is not hardcoded around.

## Retries & timeouts

- [ ] HTTP server keeps its `ReadHeaderTimeout` (and other server timeouts) set — never
      removed to "make something work".
- [ ] **Future GitHub API calls** use an explicit per-request timeout (`context.WithTimeout`
      or a configured `http.Client.Timeout`). No unbounded outbound calls.
- [ ] GitHub API **rate limits** are respected: handle `403`/`429` + `Retry-After`, back off,
      and never hot-loop a remote API.

## Observability & failure handling

- [ ] Logging uses **`slog` structured logging** — no `fmt.Println` / `log.Print` for app events.
- [ ] **No swallowed errors.** Every error is handled, returned, or logged with context;
      none are silently dropped (`_ = err`) without a written reason.
- [ ] Failures surface a useful, non-leaky message; internal detail is not exposed to clients.
- [ ] Log lines carry enough context (operation, identifiers) to debug without re-running.

## Privacy & secret handling

- [ ] **Never commit `.env`** (it is git-ignored and read-denied) or any secret value.
- [ ] **Never log tokens, credentials, or GitHub access tokens** — not even truncated.
- [ ] Secrets come from environment variables only; no secret literals in code or tests.
- [ ] Error messages and logs do not echo request headers / auth material.

## Stack guards

- [ ] **Backend is Go only.** No other backend language anywhere under `backend/`.
- [ ] **Frontend is React + TypeScript only.** No plain-JS components.
- [ ] **No `any`** in TypeScript without a written reason in the diff.
- [ ] Change stays in its lane; crossing the backend↔frontend boundary is done only via a
      stated API contract update (see *External contracts*).
- [ ] **Every check passes before "done":** `make -C backend check`
      (gofmt, `go vet`, golangci-lint, `go test -race -cover`) **and**
      `npm --prefix frontend run check` (lint, typecheck, test). Output is shown, not assumed.
