<!-- PM-created user story — the entry point for build v1. Authored per .claude/agents/roles/project-manager.md. -->
# Build v1 — User Story

**Title:** Expose the list of tracked GitHub repositories

## User Story
As a user of github-tracker, I want the app to show the list of GitHub repositories it is tracking so that I can see what the tool is watching.

## Business value
First real product slice beyond the health check: establishes the read path (backend list endpoint → central frontend client → UI) that all future tracking features build on.

## Acceptance criteria
1. Backend exposes `GET /api/repos` returning a JSON array of tracked repositories (initially empty: `[]`).
2. Each repo item has a stable shape: `{ id, owner, name, url }`.
3. Frontend renders the list via `src/lib/api.ts` (no inline fetch); shows an empty-state message when there are none.
4. The contract is documented in `.claude/context/api-catalog.md` and the TS type mirrors the Go response.
5. `make -C backend check` and `npm --prefix frontend run check` both pass.

## Impacted sides
Both — `backend/` (new endpoint + types) and `frontend/` (client method + list view). **Cross-side API contract change.**

## Risk notes
- New shared contract → both sides + api-catalog must change together (`.vibe/GUARDS.md` → external contracts).
- No persistence yet: serve from an in-memory/empty source; document that the data source is a stub.
- No auth on the endpoint yet — state the auth stance explicitly (currently open, read-only).

## Recommended implementation tier
**architect** (introduces a new backend↔frontend contract) for the contract + shape; **mid** implementers may carry the per-side code under that contract.

## Recommended review path
Separate pass — second harness if available, else a `code-reviewer` sub-agent. Reviewer checks contract parity (Go type ↔ TS type ↔ api-catalog) and empty-state handling.
