<!-- Post-build recap for v1. Filled after review passes, per .vibe/templates/build/RECAP.md. -->
# Build v1 — Recap

> Fill after review passes.

## What shipped
- _e.g._ `GET /api/repos` (empty stub) + frontend `RepoList`.

## Decisions
- Data source stubbed (empty) — persistence deferred.

## Deviations from plan
- _none yet_

## Follow-ups
- Persist tracked repos.
- Add/remove repo endpoints.
- Real GitHub API sync (rate limits, tokens → see GUARDS).

## Workflow check (Phase 12)
- [ ] Agent found the right docs quickly (`.claude/context/`, `.claude/standards/`).
- [ ] Root vs service rules distinguished.
- [ ] Correct tier chosen via `.claude/agents/routing.md`.
- [ ] Review routed to a separate pass.
- [ ] Guards applied. Build artifacts updated.
