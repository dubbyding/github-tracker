# Agentic Programming Guide — github-tracker

Monorepo. **Go** backend (`backend/`), **React + TypeScript** frontend (`frontend/`).
This file is the contract every coding agent follows in this repo.

## Repo layout

```
backend/    Go service — see docs/standards/go-backend.md
frontend/   React + TS app — see docs/standards/react-frontend.md
docs/standards/  Authoritative detailed coding standards (read before editing)
.claude/context/   Durable repo facts: topology, services, API catalog, data models
.claude/standards/ Structured language/framework standards index + precedence
.claude/agents/    Agent roles, model-tier routing, review routing, project skills
.vibe/      Execution system: VIBE.md lifecycle, GUARDS.md, build templates
.claude/    Project agent config, guards, sub-agent routing
```

## Source of Truth

Read in this order when you need facts or rules:

- **This file (`AGENTS.md`)** — repo-wide operating rules. Start here.
- **`.claude/context/repo-overview.md`** — overall structure; then `.claude/context/services/{backend,frontend}.md` for per-service detail.
- **`.claude/context/api-catalog.md`** — the single source of truth for the backend↔frontend HTTP contract.
- **`.claude/standards/`** — structured language/framework standards (link to `docs/standards/*` for full detail). Conflict order in `.claude/standards/PRECEDENCE.md`.
- **`.claude/agents/`** — role definitions, tier routing (`.claude/agents/routing.md`), review routing (`.claude/agents/review-routing.md`).
- **`.vibe/GUARDS.md`** — safety guards. **`.vibe/core/VIBE.md`** — the build lifecycle.

Implementation starts from a **PM-created user story** (`.claude/agents/roles/project-manager.md`), not straight from a raw request.

## Golden rules

1. **Read the relevant standard first** (`docs/standards/*`) before writing code.
2. **Stay in your lane.** Backend changes touch `backend/`; frontend changes touch `frontend/`. Cross-cutting changes need an explicit API contract update first.
3. **No secrets in code.** Use env vars; never commit `.env`.
4. **Tests + lint must pass** before claiming done. Guards enforce formatting automatically.
5. **Small, reviewable diffs.** One concern per change.

## Sub-agent routing

| Work | Agent |
|------|-------|
| Multi-file Go/React implementation | `executor` (`model=opus` for hard work) |
| Architecture / design decisions | `architect` |
| Codebase search / "where is X" | `explore` |
| Planning a feature | `planner` |
| Code review (separate pass) | `code-reviewer` |
| Security audit | `security-reviewer` |
| Verify done-ness | `verifier` |
| SDK/framework usage docs | `document-specialist` |

Authoring and review are **separate passes**. Never self-approve in the same context.

**Model tiers** (full rules in `.claude/agents/routing.md`):

| Tier | Model class | Use for |
|------|-------------|---------|
| junior | Haiku | single-file fixes, mechanical test/doc/config edits |
| mid | Sonnet | normal features, multi-file changes within one side |
| lead | Opus | larger refactors, cross-cutting, perf-sensitive work |
| architect | Opus | API-contract changes, data-model/schema, auth/security decisions |

Review routing (which harness/agent reviews) lives in `.claude/agents/review-routing.md`.

## Definition of done

- [ ] Code matches the standard for its stack
- [ ] `make -C backend check` passes (fmt, vet, lint, test)
- [ ] `npm --prefix frontend run check` passes (lint, typecheck, test)
- [ ] No new secrets / committed env files
- [ ] Diff reviewed by `code-reviewer` or `verifier`
