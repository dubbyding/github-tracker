<!-- Goal for build v1, derived from USER_STORY.md per .vibe/templates/build/GOAL.md. -->
# Build v1 — Goal

## Intent
Ship the first read-path slice: a tracked-repositories list, end to end (backend endpoint → api.ts client → UI).

## Success metrics
- `GET /api/repos` returns `200` with a JSON array matching `{ id, owner, name, url }`.
- Frontend renders the list (or empty state) sourced through `src/lib/api.ts`.
- Both check suites green.

## Scope — in
- One backend endpoint + response types.
- One frontend client method + one list view/component.
- Contract entry in `.claude/context/api-catalog.md`; matching TS type.

## Scope — out
- Persistence / database.
- Adding, removing, or syncing repos from the real GitHub API.
- Auth / per-user repo lists.

## Boundaries
- Backend Go only; frontend React + TS only.
- Data source is an explicit stub (empty list) this build.

## Definition of done
- All acceptance criteria in `USER_STORY.md` met.
- `.claude/context/api-catalog.md` updated; Go ↔ TS types in parity.
- `make -C backend check` and `npm --prefix frontend run check` pass.
- Reviewed in a separate pass; `REVIEW.md` and `RECAP.md` filled.
