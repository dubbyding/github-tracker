<!-- Implementation plan for build v1, per .vibe/templates/build/PLAN.md. -->
# Build v1 — Plan

## Approach
Define the contract first (architect), then implement each side under it (mid), then review across the contract boundary.

## Rollout order
1. **Contract** — add `Repo` shape + `GET /api/repos` to `.claude/context/api-catalog.md`.
2. **Backend** — `internal/repos` package: `Repo` struct + `Handler` returning `[]Repo` (empty stub); register `GET /api/repos` on the mux in `cmd/server/main.go`. Table-driven test.
3. **Frontend** — add `Repo` type + `getRepos()` to `src/lib/api.ts`; a `RepoList` component rendering items or an empty state; wire into `App.tsx`. Vitest with mocked fetch (success + empty).
4. **Verify** — run both check suites.
5. **Review** — separate pass; confirm Go ↔ TS ↔ api-catalog parity.

## Contract-change note
This changes the shared API surface → backend, frontend, and `.claude/context/api-catalog.md` move together in one change (GUARDS: external contracts).

## Risks & mitigations
- Type drift → review step explicitly diffs Go struct vs TS interface vs catalog.
- Empty-state UX → covered by an acceptance criterion and a frontend test.
