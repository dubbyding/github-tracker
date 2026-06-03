<!-- Task tracker for build v1, per .vibe/templates/build/TASKS.md. Status: planned (ready to execute). -->
# Build v1 — Tasks

Status legend: ☐ todo · ◐ in progress · ☑ done

## T1 — Define the contract ☐
- **Outcome:** `GET /api/repos` + `Repo` shape documented in `.claude/context/api-catalog.md`.
- **Risk:** low (docs); sets the source of truth.
- **Acceptance:** catalog shows method, path, auth stance (open, read-only), 200 `[]Repo`, item `{id, owner, name, url}`.
- **Rollback:** revert the catalog edit.
- **Affected:** `.claude/context/api-catalog.md` (contract).
- **Tier:** architect · **Reviewer:** separate pass.

## T2 — Backend endpoint ☐
- **Outcome:** `internal/repos` package + `GET /api/repos` wired in `main.go`, returns empty `[]Repo`.
- **Risk:** low-med; new route + types.
- **Acceptance:** handler returns `200` `[]`; table-driven test passes; `make -C backend check` green.
- **Rollback:** remove package + mux registration.
- **Affected:** `backend/internal/repos/*`, `backend/cmd/server/main.go` (backend).
- **Tier:** mid · **Reviewer:** separate pass.

## T3 — Frontend list view ☐
- **Outcome:** `getRepos()` + `Repo` type in `src/lib/api.ts`; `RepoList` component; wired into `App.tsx`.
- **Risk:** low-med; new UI + client method.
- **Acceptance:** renders items or empty state; Vitest (success + empty) passes; `npm --prefix frontend run check` green.
- **Rollback:** remove component + client method; revert `App.tsx`.
- **Affected:** `frontend/src/lib/api.ts`, `frontend/src/RepoList.tsx`, `frontend/src/App.tsx` (frontend).
- **Tier:** mid · **Reviewer:** separate pass.

## T4 — Cross-contract review ☐
- **Outcome:** Go `Repo` ↔ TS `Repo` ↔ api-catalog confirmed in parity; `REVIEW.md` filled.
- **Risk:** the integration risk for this build.
- **Acceptance:** reviewer (separate pass / other harness) signs off against `USER_STORY.md`, `.vibe/GUARDS.md`, `.claude/standards/`.
- **Affected:** review artifacts.
- **Tier:** reviewer · **Reviewer:** N/A (this is the review).
