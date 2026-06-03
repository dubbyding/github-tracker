<!-- Goal for the merge-tracker build, derived from USER_STORY.md + DESIGN.md. -->
# Merge-Propagation Tracker — Goal

## Intent
Ship the vertical slice: connect repos via the GitHub App, ingest merged-PR webhooks,
let users define per-repo branch flows, and visualize per-ticket propagation across
environments — aggregated to project level.

## Success metrics
- A merged PR in a tracked repo appears as propagation on the dashboard without manual steps.
- "What's going live next" correctly lists items in an upstream env but not its downstream.
- Project view marks a ticket live only when terminal in all its repos.
- Both check suites green; auth/webhook/secret handling passes a security review.

## Scope — in
GitHub OAuth signup + tenancy (Owner/Admin/Developer roles, email invitations) ·
GitHub App install linked to tenant · projects linking repos · per-repo flow config
(DAG) · PR-merge webhook ingestion (verified, queued, idempotent) · propagation engine
+ project aggregation · dashboard (flow graph, per-repo matrix, project view) ·
Postgres + Redis introduced to the backend.

## Scope — out
Push-fallback flagging · drift/staleness · Slack/email · historical backfill · advanced
RBAC/analytics. (See DESIGN §11 for the follow-up spec map.)

## Boundaries
- Backend Go only; frontend React + TS only.
- PR-merge is the authoritative signal; tracking starts at install (no backfill).
- Every cross-side contract change updates both sides + `.claude/context/api-catalog.md` together.

## Definition of done
- All acceptance criteria in `USER_STORY.md` met.
- `.claude/context/` (data-models, api-catalog) updated to reflect the new model + endpoints.
- `make -C backend check` and `npm --prefix frontend run check` pass.
- Reviewed in a separate pass (incl. security review); `REVIEW.md` + `RECAP.md` filled.
