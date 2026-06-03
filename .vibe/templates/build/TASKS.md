<!-- TASKS template (complex work): atomic, individually reviewable tasks. One concern each. -->
# TASKS — <short title>

> Plan: see `PLAN.md`. Each task is atomic, smallest-diff, and individually reviewable.

## Task <N> — <short title>

- **Outcome:** <what is true after this task — the observable result>
- **Risk:** <what could break; guard categories touched>
- **Acceptance checks:** <how this specific task is proven done>
  - [ ] <check>
  - [ ] <check>
- **Rollback notes:** <how to undo this task cleanly if it goes wrong>
- **Affected files / side:** <paths> — backend | frontend | both
- **Assigned role tier:** junior | mid | lead | architect _(per `.claude/agents/routing.md`)_
- **Assigned reviewer:** <code-reviewer | verifier | security-reviewer, per `.claude/agents/review-routing.md`>

---

## Task <N+1> — <short title>

- **Outcome:** <...>
- **Risk:** <...>
- **Acceptance checks:**
  - [ ] <...>
- **Rollback notes:** <...>
- **Affected files / side:** <...> — backend | frontend | both
- **Assigned role tier:** junior | mid | lead | architect
- **Assigned reviewer:** <...>
