<!-- Spec for the first real build: merge-propagation tracker (vertical slice). Brainstormed + approved 2026-06-03. -->
# DESIGN — Merge-Propagation Tracker (vertical slice)

Status: **approved design, pre-plan**
Build: `.vibe/builds/merge-tracker/`
Stack: Go backend + React/TS frontend · PostgreSQL + Redis · GitHub App

## 1. Problem & intent

Companies want visibility into **which branch has been merged where** across their
branch flow (e.g. `feature → dev → qa → staging → main`, or fan-out like
`feature → dev` and `feature → qa` separately). Developers define the flow; the
system observes GitHub merges and shows, per ticket/feature branch, how far it has
propagated — so they can decide what is safe to promote and see what is going live next.

No CI integration. The signal is **merges between branches**, observed via GitHub webhooks.

## 2. Scope (this slice)

End-to-end thin path, tenant-aware schema from day one:

- **Signup & tenancy** — sign up with GitHub OAuth creates a `tenant` (company) + the first `membership(role=owner)`. Either path works: a company owner signs up then invites developers, or a developer signs up (creating the company) and invites others.
- **Members & roles** — Owner / Admin / Developer. Owners & Admins can **invite developers by email**; the invitee accepts via link and signs in with GitHub to join the tenant.
- **GitHub App** — an owner/admin installs the App and **links the installation to their existing tenant**; webhooks auto-provisioned by the App.
- **Auth** — GitHub OAuth only (no passwords); session after sign-in. User identity also used to match merge authors.
- **Projects** — a project links one or more repos under a tenant.
- **Repos** — selected from an installation, optionally assigned to a project.
- **Flow config (per repo)** — declare environment branches (nodes) + allowed `from→to` edges (a DAG; linear or fan-out).
- **Ingestion** — `pull_request` (closed + `merged=true`) → normalized merge event. Signature-verified, queued (Redis), idempotent on delivery id.
- **Propagation engine** — per feature/ticket branch, compute which env branches contain it; expose where-is, what's-going-live-next, and basic out-of-order.
- **Project aggregation** — a ticket "goes live" only when it has reached `main` in **all** repos it touched within the project.
- **Dashboard** — flow graph + propagation matrix (per-repo) + project aggregate view.

### Out of scope (later specs)
- Push-fallback "untracked merge" flagging (raw `push` events). *(Recorded as a follow-up; PR is the authoritative signal this slice.)*
- Drift / staleness alerts; Slack / email notifications (need scheduler + outbound integration).
- Historical backfill of merges before install (we track from install forward).
- Advanced RBAC, analytics/reporting.

## 3. Key decisions (locked)

| Topic | Decision |
|-------|----------|
| Tracking signal | Merges between branches; environments ARE long-lived branches |
| Authoritative event | `pull_request` merged (head→base). `push` recorded later as fallback |
| Tenancy | `tenant` created at **signup**; first user is `owner` |
| Auth | GitHub OAuth only (no passwords) |
| Roles | Owner / Admin / Developer |
| Adding members | Invite by email → accept link → sign in with GitHub to join tenant |
| GitHub connection | GitHub App installed by owner/admin and **linked to existing tenant**; webhooks auto-provisioned |
| Persistence | PostgreSQL (source of truth) + Redis (queue, idempotency, token/session cache) |
| Project ↔ flow | Flow defined per repo; project aggregates across its repos |
| Feature identity | Ticket key via regex (default `[A-Z]+-\d+`), fallback to raw branch name; everything merged into an env branch is tracked |
| Backfill | None this slice — track from install forward |

## 4. Domain model (PostgreSQL)

- `tenant`(id, name, github_installation_id nullable unique, org_login nullable, created_at) — created at signup; installation linked later
- `app_user`(id, github_user_id unique, login, name, email) — created on first GitHub OAuth sign-in
- `membership`(user_id, tenant_id, role `owner|admin|developer`) — PK(user_id, tenant_id)
- `invitation`(id, tenant_id, email, role, token unique, invited_by, status `pending|accepted|revoked`, expires_at, created_at) — email invites; accepting creates a `membership`
- `project`(id, tenant_id, name) — links repos
- `repo`(id, tenant_id, project_id nullable, github_repo_id, full_name, tracked bool)
- `environment_branch`(id, repo_id, branch_name, display_name, is_terminal bool) — flow nodes; `is_terminal=true` marks the repo's live/"main" node used by project aggregation (exactly one per repo)
- `flow_edge`(id, repo_id, from_branch_id, to_branch_id) — flow edges (code flows from→to); DAG, no cycles
- `merge_event`(id, repo_id, delivery_id unique, pr_number, head_ref, base_ref, merge_sha, ticket_key nullable, merged_by, merged_at, source `pr|push`, raw jsonb)
- `propagation_state`(repo_id, feature_key, env_branch_id, present bool, first_seen_at, via_merge_event_id) — PK(repo_id, feature_key, env_branch_id) — core tracking table

`feature_key` = ticket key if the regex matches `head_ref`, else the raw `head_ref`.
The ticket regex is configurable per repo (default `[A-Z]+-\d+`).

## 5. Propagation engine

Each branch has **contents** = the set of `feature_key`s that have landed in it.

On a merge `head → base`:
```
contents(base) ∪= contents(head) ∪ { feature_key(head)  if head is a feature branch }
```
Persisted incrementally in `propagation_state` (one row per env branch a feature_key has reached).

Queries:
- **Where is feature X** → every env branch whose contents include X.
- **What's going live next** for edge `A → B` → `contents(A) − contents(B)`.
- **Out-of-order (basic)** → X present in a downstream env but missing from an upstream env it must pass through per the flow path.
- **Project aggregate** → for a feature_key, it is "live" when present in the `main`-role env branch of **every** repo in the project that it appears in.

Tracking starts empty at install; merges observed after install build up state. (Pre-install history is not reconstructed in this slice.)

## 6. Architecture (Go backend, extends current scaffold)

- `internal/github` — App auth (JWT from App private key → short-lived installation tokens cached in Redis); webhook HMAC-SHA256 signature verification.
- `internal/webhook` — HTTP handler: verify → enqueue raw delivery to Redis → respond `200` quickly.
- `internal/ingest` — worker: dequeue → parse merged PR → idempotent `merge_event` upsert (on `delivery_id`) → invoke engine.
- `internal/flow` — env-branch + edge CRUD; DAG validation (reject cycles).
- `internal/propagation` — contents/`propagation_state` engine + query functions + project aggregation.
- `internal/tenancy` — installations, projects, repos.
- `internal/auth` — GitHub OAuth sign-in; Redis-backed sessions.
- `internal/store` — pgx pool + SQL migrations.
- `internal/queue` — go-redis wrapper (delivery queue, idempotency keys, token/session cache).
- HTTP REST/JSON API for the dashboard, documented in `.claude/context/api-catalog.md`.

**Frontend (React + TS):** connect-GitHub onboarding → project & repo setup → simple flow editor → propagation dashboard (project aggregate + per-repo matrix). All network access through `src/lib/api.ts`.

## 7. Data flow

```
GitHub ──POST /webhooks/github──▶ verify sig ──▶ enqueue(delivery) ──▶ 200
                                                        │
Redis queue ──▶ ingest worker ──▶ upsert merge_event (idempotent) ──▶ engine.applyMerge(head, base)
                                                        │
                                          update propagation_state (+ project aggregate)
                                                        │
Dashboard GET endpoints ◀── read propagation_state / flow tables directly
```

## 8. Security & multi-tenancy

- App private key + webhook secret live in env / secret store, **never logged** (`.vibe/GUARDS.md` → secrets).
- Verify `X-Hub-Signature-256` before any processing.
- Every query scoped by `tenant_id`; dashboard endpoints check `membership` **and role** (Owner/Admin can configure projects, flows, repos, members; Developer is read + own actions).
- Installation tokens short-lived, fetched on demand, cached with TTL.
- OAuth `state` param; secure, HttpOnly session cookies.
- Invitations: single-use signed `token`, expiring; accepting binds the inviter-specified `email`/`role` to the new `membership`. Revocable.
- Backend↔frontend contract changes update both sides + `.claude/context/api-catalog.md` together (GUARDS → external contracts).

## 9. Testing strategy

- **Unit (table-driven Go):** signature verification, ticket-key extraction, engine set-accumulation, DAG validation, project aggregation.
- **Integration:** webhook → Redis queue → worker → Postgres (test DB + Redis); duplicate-delivery idempotency; tenant isolation.
- **Frontend (Vitest, mocked fetch):** api client methods, flow editor, dashboard rendering incl. empty state.
- Definition of done: `make -C backend check` and `npm --prefix frontend run check` green; reviewed in a separate pass.

## 10. Risks & open items

- **Ingestion completeness** — direct pushes bypass PRs this slice (deferred fallback). Acceptable: PR-based teams; documented limitation.
- **Env-vs-feature classification** — a branch is an env branch iff it's declared in `environment_branch`; everything else merged into one is a feature. Mis-declared flows produce wrong views → flow editor validates the DAG and shows the resolved graph.
- **"main" role** — project aggregation needs to know each repo's terminal/live env branch. Mark one `environment_branch` per repo as the live/terminal node (a role flag on the node).
- **Token/secret handling** — covered by GUARDS; verified in review.
- **Invite delivery** — this slice generates a copyable, signed invite link (owner shares it); a transactional email service is a fast-follow, not built here.
- **First-tenant vs join** — signup creates a new tenant by default; joining an existing tenant happens only via an invite link (no open "request to join"). Keeps the model unambiguous.

## 11. Follow-up specs (decomposition map)

1. Push-fallback ingestion + untracked-merge flagging.
2. Drift/staleness scheduler.
3. Slack/email notifications.
4. Historical backfill via GitHub API.
5. RBAC + analytics.
