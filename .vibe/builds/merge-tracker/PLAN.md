<!-- Phased roadmap for the merge-tracker build. Detailed per-phase plans live in ./plans/. -->
# Merge-Propagation Tracker — Plan (phased roadmap)

Spec: `./DESIGN.md` · Story: `./USER_STORY.md` · Goal: `./GOAL.md`
Detailed plans: `./plans/phase-N-*.md` (written just-in-time, one phase ahead)

## Why phased

The vertical slice spans several subsystems. Each phase below produces working,
independently-testable software and is a separate detailed plan. We execute a phase,
verify it green, then write the next phase's plan against the code that now exists.

## Locked tech choices (architect tier)

| Concern | Choice | Justification |
|---------|--------|---------------|
| HTTP router | stdlib `net/http` `ServeMux` (method patterns) | already in use; no dep needed |
| Logging | stdlib `log/slog` | already in use |
| Postgres driver | `github.com/jackc/pgx/v5` (+ `pgxpool`) | standard, performant, no ORM |
| Migrations | `github.com/golang-migrate/migrate/v4` + SQL files | explicit, reviewable SQL |
| Redis | `github.com/redis/go-redis/v9` | queue + cache + sessions |
| GitHub OAuth | `golang.org/x/oauth2` (+ GitHub endpoint) | standard |
| GitHub App auth | `github.com/bradleyfalzon/ghinstallation/v2` + `github.com/google/go-github/v66` | installation tokens + API client |
| JWT (App) | handled by ghinstallation | — |
| Local infra | `docker-compose` (postgres + redis) | reproducible dev/test |

All deps justified per `.claude/standards/languages/go.md` (stdlib-first; deps earn their place).

## Phases

| # | Phase | Delivers (working + testable) | Plan |
|---|-------|-------------------------------|------|
| 1 | **Foundation** | docker-compose (pg+redis), config pkg, pgx pool, redis client, migration tooling, `/readyz` reporting dependency health | `plans/phase-1-foundation.md` |
| 2 | **Auth & tenancy** | GitHub OAuth sign-in, sessions (Redis), `tenant`/`app_user`/`membership` + roles, signup creates owner | `plans/phase-2-auth-tenancy.md` |
| 3 | **Members & invitations** | invite-by-email (copyable signed link), accept→membership, role enforcement middleware | `plans/phase-3-invitations.md` |
| 4 | **GitHub App + repos + projects** | install link to tenant, list repos, projects linking repos | `plans/phase-4-github-projects.md` |
| 5 | **Flow config** | env branches (one terminal) + edges, DAG validation, CRUD API + editor | `plans/phase-5-flow.md` |
| 6 | **Ingestion** | webhook handler (sig verify) → Redis queue → worker → idempotent `merge_event` | `plans/phase-6-ingestion.md` |
| 7 | **Propagation engine** | contents/`propagation_state`, where-is / going-next / out-of-order, project aggregation, query API | `plans/phase-7-engine.md` |
| 8 | **Dashboard** | onboarding + flow editor + propagation matrix + project view (React) | `plans/phase-8-dashboard.md` |

Dependencies: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 (mostly linear; 5 and 6 can overlap once 4 lands).

## Cross-cutting rules (every phase)

- TDD: failing test → minimal code → green → commit (small commits).
- Each cross-side contract change updates backend + `frontend/src/lib/api.ts` + `.claude/context/api-catalog.md` together (`.vibe/GUARDS.md`).
- Every query scoped by `tenant_id`; secrets never logged.
- Phase done = `make -C backend check` (+ `npm --prefix frontend run check` for FE phases) green, reviewed in a separate pass (security review for phases 2,3,4,6).
- Update `.claude/context/data-models.md` + `api-catalog.md` as tables/endpoints land.

## Prerequisites (one-time, before Phase 1 execution)

- Docker available locally (for postgres + redis), OR local Postgres 16 + Redis 7.
- Go toolchain on PATH (`/usr/local/go/bin`).
- Phase 4 also needs a registered GitHub App (App ID, private key, webhook secret, OAuth client id/secret) — gathered just before Phase 4.
