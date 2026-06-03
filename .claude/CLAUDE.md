# github-tracker — project agent instructions

Go backend + React frontend monorepo. **Read `AGENTS.md` and the matching `docs/standards/*` before editing code.**

## Stack guards (non-negotiable)

- Backend = **Go only**. No other backend language in `backend/`.
- Frontend = **React + TypeScript only**. No plain-JS components, no `any` without a written reason.
- Shared API contract changes require updating both sides + the contract doc in the same PR.

## Where things live

- **`AGENTS.md`** — repo-wide operating contract + Source of Truth index. Read first.
- **`.claude/context/`** — durable repo facts (topology, services, `api-catalog.md`, `data-models.md`).
- **`.claude/standards/`** — structured language/framework standards (+ `PRECEDENCE.md`); `docs/standards/*` holds the full detail.
- **`.claude/agents/`** — roles, tier routing (`routing.md`), review routing (`review-routing.md`), project skills.
- **`.vibe/`** — execution system: `core/VIBE.md` (lifecycle), `GUARDS.md` (safety), `templates/` (build + lite).

## Routing

- Implementation → `executor` (`model=opus` for complex/multi-file). Pick the tier per `.claude/agents/routing.md`.
- Search → `explore`. Plan → `planner`. Design → `architect`.
- Review/verify in a **separate pass** → `code-reviewer` / `verifier` (see `.claude/agents/review-routing.md`). Never self-approve.
- SDK/framework uncertainty → `document-specialist` (repo docs first).
- Non-trivial work starts from a PM user story (`.claude/agents/roles/project-manager.md`), then a `.vibe/builds/<id>/` from the templates.

## Operating aids

Layered on top of the repo's core docs — not a substitute for them:
- **claude-mem** — persists implementation decisions across sessions; consult before re-deriving prior work.
- **caveman** — token-saving compression for coordination; an optimization, not a docs replacement.
- **superpowers** — generic skill-driven workflows (planning, TDD, debugging). Let it handle broad workflow; keep `.claude/standards/` + `AGENTS.md` for repo-specific rules. On conflict, repo instructions win (see `.claude/standards/PRECEDENCE.md`).

## Verify before done

Run and show output:
- Backend: `make -C backend check`
- Frontend: `npm --prefix frontend run check`

If either fails, keep iterating. Evidence over assumptions.

## Standards

- `docs/standards/go-backend.md`
- `docs/standards/react-frontend.md`
- `docs/standards/agentic-workflow.md`
