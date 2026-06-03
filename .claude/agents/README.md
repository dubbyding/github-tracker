# `.claude/agents/` — roles, routing, and project skills for github-tracker.

This layer defines **who** does the work and at **what model tier**, then complements the
agent map already in the repo's top-level `AGENTS.md`.

## Structure

```
.claude/agents/
  roles/                     Role definitions (responsibilities + boundaries)
    project-manager.md       Request → user story → acceptance criteria → routing recommendation
    junior-implementer.md    Haiku-class: trivial, single-file, low-risk
    mid-implementer.md       Sonnet-class: normal features, one stack
    lead-engineer.md         Opus-class: cross-cutting, large/perf-sensitive
    architect.md             Opus-class: contracts, schemas, security/integrity, lasting decisions
    reviewer.md              Independent review pass (never the implementer)
    go-backend/              Per-tier Go backend roles: junior.md, mid.md, lead.md
    typescript-react/        Per-tier React+TS roles: junior.md, mid.md, lead.md
  routing.md                 Tier routing rules + decision table
  review-routing.md          Reviewer preference order (cross-harness first, never self-approve)
  skills/                    Project-specific skills home (see skills/README.md)
```

## How a request flows

1. **PM** (`roles/project-manager.md`) turns the request into a user story with acceptance
   criteria, impacted side, risk notes, a recommended tier, and a reviewer path.
   *Implementation never starts without a PM user story.*
2. **Routing** (`routing.md`) picks the tier — junior / mid / lead / architect — from
   #files, side (backend / frontend / both), contract or data-model impact,
   security/data-integrity risk, and ambiguity.
3. **Implementer** at the chosen tier executes, using the stack-specific tier file under
   `roles/go-backend/` or `roles/typescript-react/`, and shows the stack check output.
4. **Review** (`review-routing.md`) runs as a separate pass — a different harness when
   available, otherwise a separate `code-reviewer` / `verifier` sub-agent. Never self-approve.

## Relationship to `AGENTS.md`

`AGENTS.md` maps work to operational agents (`executor`, `architect`, `explore`, `planner`,
`code-reviewer`, `security-reviewer`, `verifier`, `document-specialist`). `.claude/agents/` adds the
**model-tier** layer (junior→Haiku, mid→Sonnet, lead/architect→Opus) and the PM-first,
review-after discipline on top of that table. They agree on the firm backend↔frontend
boundary and the "authoring and review are separate passes" rule.

## Model tiers

| Tier | Class |
|------|-------|
| junior | Haiku-class |
| mid | Sonnet-class |
| lead | Opus-class |
| architect | Opus-class |
