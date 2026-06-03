<!-- How the .vibe execution system works: lifecycle, artifacts, guards, and role interplay for github-tracker. -->
# VIBE — the github-tracker execution layer

`.vibe/` is the **execution layer** that sits on top of the fact base (`.claude/context/`),
the standards (`.claude/standards/`, `docs/standards/`), and the roles (`.claude/agents/roles/`).
Where those layers say *what is true* and *how we work*, `.vibe/` says *how a single
piece of work moves from idea to shipped, reviewed change*.

## Philosophy

- **A request is not a task.** Every change starts as a PM-authored user story with
  scope and acceptance criteria. No implementation begins without it.
- **Smallest viable diff.** One concern per change. Scope is decided up front and
  cut down, never grown mid-flight.
- **Authoring and review are separate passes.** The implementer never approves their
  own work. A reviewer checks it against the story, guards, and standards.
- **Evidence over assertion.** "Done" means `make -C backend check` and
  `npm --prefix frontend run check` were run and shown to pass — not assumed.
- **Guards are non-negotiable.** Safety checks in `GUARDS.md` apply to every change.
- **Stay in lane.** Backend is Go only, frontend is React + TS only. Crossing the
  backend↔frontend boundary requires an explicit API contract update on both sides.

## The lifecycle

```
PM user story  →  goal  →  plan  →  tasks  →  implement  →  independent review  →  recap
   (.agents)      GOAL     PLAN    TASKS      (executor)      (code-reviewer)      RECAP
```

1. **PM user story** — the Project Manager (`.claude/agents/roles/project-manager.md`) turns
   a raw request into a user story, business value, acceptance criteria, impacted side
   (backend / frontend / both), risk notes, a recommended tier, and a reviewer path.
   If the request is too vague to write acceptance criteria, the PM asks first.
2. **Goal** — `GOAL.md` crystallizes intent, success metrics, scope in / out, the
   boundaries the work must respect, and the explicit definition of done.
3. **Plan** — `PLAN.md` (and `DESIGN.md` for non-trivial shape) lays out the approach,
   the order of work, and how each `GUARDS.md` category is satisfied.
4. **Tasks** — `TASKS.md` breaks the plan into atomic, individually reviewable tasks,
   each with an outcome, risk, acceptance checks, rollback notes, affected files/side,
   an assigned role tier, and an assigned reviewer.
5. **Implement** — the implementer (`executor`) does the work, one task at a time,
   smallest diff first, matching codebase patterns and the relevant `docs/standards/*`.
6. **Independent review** — a separate reviewer pass (`code-reviewer` / `verifier`)
   checks the change against the user story, the guards, the standards, regressions,
   missing tests, and contract/rollout risk (`REVIEW.md`). Never self-approved.
7. **Recap** — `RECAP.md` records what shipped, what changed vs. the plan, follow-ups,
   and any new durable facts to fold back into `.claude/context/`.

`SHIP.md` is the pre-merge gate between review and recap: a final checklist confirming
checks pass, guards are satisfied, and rollout is safe.

## The artifacts

Complex work uses the full set in `templates/build/`; light work uses the trimmed set
in `templates/lite/`. Copy the relevant template into a new folder under `.vibe/builds/`
(one folder per unit of work) and fill it in.

| Artifact | Purpose |
|----------|---------|
| `GOAL.md` | Intent, success metrics, scope in/out, boundaries, definition of done. |
| `PLAN.md` | Approach, sequencing, guard satisfaction, open questions. |
| `TASKS.md` | Atomic tasks with outcome, risk, acceptance, rollback, files, tier, reviewer. |
| `DESIGN.md` | Technical shape: data flow, interfaces, API contract impact, alternatives. |
| `TEST_PLAN.md` | What proves the change works: unit, integration, manual, edge cases. |
| `REVIEW.md` | The independent reviewer's findings against story, guards, standards. |
| `SHIP.md` | Pre-merge gate: checks pass, guards satisfied, rollout/rollback ready. |
| `RECAP.md` | What shipped, deltas from plan, follow-ups, facts to fold into `.claude/context/`. |

## How guards fit the flow

`GUARDS.md` is consulted **three times**:

- **At GOAL/PLAN time** — the relevant guard categories are named and the plan states
  how each is satisfied (e.g. "new endpoint → auth stance declared", "contract change →
  both sides + catalog in same change").
- **At implement time** — the implementer treats guards as hard constraints, not
  suggestions. A guard that can't be met is a blocker to escalate, not to skip.
- **At review time** — the reviewer walks the guard checklist explicitly in `REVIEW.md`.
  An unaddressed guard fails the review.

## How the roles interact

Roles live in `.claude/agents/roles/`. The three that drive this lifecycle:

- **PM** — owns the user story, scope, and handoff package. Does not write code or pick
  file paths. Hands off to the implementer with a tier and reviewer recommendation.
- **Implementer** (`executor`) — owns the diff. Reads the standard first, implements the
  smallest change that satisfies the acceptance criteria and the guards, runs the checks,
  and hands a working change to review. Never self-approves.
- **Reviewer** (`code-reviewer` / `verifier`) — owns the approval pass. Evaluates the
  change against the user story, guards, and standards in a fresh context, flags
  regressions, missing tests, and contract/rollout risk, and either approves or sends
  it back. The review pass is always separate from the authoring pass.

Tier and reviewer routing are decided by the PM per `.claude/agents/routing.md` and
`.claude/agents/review-routing.md`.
