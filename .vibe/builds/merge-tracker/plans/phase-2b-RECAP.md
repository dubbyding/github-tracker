<!-- Recap of Phase 2b (GitHub OAuth sign-in) execution. -->
# Phase 2b — GitHub OAuth Sign-in — RECAP

Branch: `feat/phase-2b-oauth` · Status: **build complete, reviewed (APPROVED + security review), green**

## What shipped
- Config: optional `GITHUB_CLIENT_ID/SECRET`, `OAUTH_REDIRECT_URL`, `FRONTEND_URL`, `COOKIE_SECURE` + `OAuthConfigured()`.
- `internal/tenancy.GetUser` (+ `ErrUserNotFound`).
- `internal/githubauth` — `Provider` interface + `OAuth` impl (x/oauth2; endpoints injectable; tested vs httptest fake GitHub incl. private-email fallback + error paths).
- `internal/auth` — `Handler` over consumer interfaces (`sessionStore`/`userRepo`): `Login` (CSRF state), `Callback` (constant-time state check → exchange → upsert → session cookie → redirect), `Logout`, `RequireUser` middleware, `Me`, `CreateTenant`. Fully fake-tested (no infra).
- `main.go` — wired provider/sessions/users/handler; routes; **CORS** scoped to `FrontendURL` (credentials), security headers, `SecureCookies` from config; boots without OAuth (503/401).
- Frontend — `api.ts` (`getMe`/`loginUrl`/`logout`/`createTenant`, `credentials:include`); `App.tsx` sign-in shell (signed-out → "Sign in with GitHub"; signed-in → user + companies + sign out); Vitest.
- Docs: api-catalog, services/backend, README.

## Verification (evidence)
- `make -C backend check` green; infra suite `go test -p 1 ./...` green; `npm --prefix frontend run check` green (2/2).
- Boot smoke (no creds): login→503, me→401, healthz ok, `X-Content-Type-Options` present, CORS echoes only the configured origin (evil origin → none), graceful shutdown.
- Whole-phase review traced the full sign-in path end-to-end: **no backend↔frontend mismatch** (cookie names, JSON fields, CORS origin, route methods all align). Dedicated security review: LOW risk, 0 critical/high.

## Security hardening applied (from review)
Constant-time OAuth state compare (`crypto/subtle`); 1 MB request-body cap; tenant-name length limit (100); CORS scoped to `FrontendURL` (never `*`); security headers; `SecureCookies` configurable (`COOKIE_SECURE`, default false for local http — **prod must set true**); cookies HttpOnly + SameSite=Lax; tokens/secrets never logged.

## Review follow-ups
- Fixed in-phase: doc inaccuracies (tenant limit 120→100; corrected `internal/auth`/`githubauth` signatures + file names in services/backend.md).
- Accepted LOW: `len(name)` is byte length (fine for ASCII company names); `frontend getHealth()` kept for a future status page.

## ⚠️ Not yet done — manual live smoke (needs YOUR GitHub OAuth App)
1. https://github.com/settings/developers → New OAuth App: Homepage `http://localhost:5173`, Callback `http://localhost:8080/auth/github/callback`.
2. Export `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` (+ `DATABASE_URL`, `REDIS_URL`); `make -C backend run`; `npm --prefix frontend run dev`.
3. Visit `http://localhost:5173` → "Sign in with GitHub" → authorize → land signed in; create a company; confirm it shows. (If the session doesn't persist over http, leave `COOKIE_SECURE` unset/false.)

## Watch for Phase 3 (flag, not fix)
1. **Role enforcement**: any authed user can create unlimited tenants. Add `RequireRole`/per-tenant authz middleware (the `GetMembership` seam exists).
2. **Rate limiting** on `/auth/github/login` + `/callback` (proxy or middleware).
3. **Pagination** for `MembershipsForUser` / `/api/me` if a user joins many tenants.
4. **Session vs membership change**: middleware re-loads the user each request but not tenant membership; role changes apply on next membership check, not instantly.
5. Phase 3 proper = **Members & invitations** (invite-by-email signed link → accept → membership; role enforcement).

## Next
Phase 3 — Members & invitations. Write `plans/phase-3-invitations.md` against this auth layer.
