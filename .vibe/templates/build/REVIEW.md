<!-- REVIEW template (complex work): the independent reviewer's pass. Separate from authoring — never self-approve. -->
# REVIEW — <short title>

> Reviewer: <code-reviewer | verifier | security-reviewer>. This is a **separate pass**
> from the author. Evaluate the change against the story, guards, and standards.

## User story alignment

- [ ] The change satisfies the user story and acceptance criteria in `GOAL.md`
- Notes: <...>

## Guards walk (`.vibe/GUARDS.md`)

<Walk every in-play category. State pass/fail and evidence.>
- [ ] Auth & permissions — <finding>
- [ ] Data integrity — <finding>
- [ ] Idempotency — <finding>
- [ ] External contracts (both sides + `api-catalog.md`) — <finding>
- [ ] Retries & timeouts — <finding>
- [ ] Observability & failure handling (slog, no swallowed errors) — <finding>
- [ ] Privacy & secret handling (no `.env`, no logged tokens) — <finding>
- [ ] Stack guards (Go-only / React+TS-only / no `any` / checks pass) — <finding>

## Standards conformance

- [ ] Matches `docs/standards/<...>.md` for the touched stack
- Notes: <...>

## Regressions

- [ ] No existing behavior broken; no adjacent scope creep
- Notes: <...>

## Missing tests

- [ ] Coverage matches `TEST_PLAN.md`; gaps called out
- Notes: <...>

## Contract / rollout risk

- [ ] Contract change (if any) is complete on both sides + catalog
- [ ] Rollout/rollback is safe; auth stance for any exposed endpoint is acceptable
- Notes: <...>

## Verdict

- [ ] **Approve** — checks shown passing, guards satisfied
- [ ] **Changes requested** — see findings above
