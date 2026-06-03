<!-- PM-created user story for the merge-tracker build. Entry point per .claude/agents/roles/project-manager.md. -->
# Merge-Propagation Tracker — User Story

**Title:** See where every ticket has been merged across the branch flow

## User story
As a developer at a company using github-tracker, I want to connect my GitHub repos,
define my branch flow (e.g. `feature → dev → qa → staging → main`), and see — per
ticket/feature branch — which environments it has reached, so I can decide what to
promote and know what is about to go live.

## Business value
The core product slice: turns raw GitHub merge activity into branch-flow visibility
across one or many repos in a project. Everything else (alerts, notifications,
backfill) builds on this engine.

## Acceptance criteria
1. A user can sign up with GitHub OAuth, which creates their company (tenant) with them as `owner`.
2. An owner/admin can invite developers by email; the invitee accepts via link, signs in with GitHub, and joins the tenant with the assigned role (owner/admin/developer).
3. An owner/admin can install the GitHub App and link it to their tenant; the tenant's repos become listable. Role-based access is enforced and users only see their tenant's data.
4. A user can create a project and link one or more repos to it.
5. A user can define a repo's flow: environment branches (one marked terminal/live) + `from→to` edges, validated as a DAG.
6. Merged PRs arrive via webhook (signature-verified, idempotent) and produce normalized merge events.
7. The dashboard shows, per repo, which env branches contain each feature_key, plus "what's going live next" per edge.
8. The project view marks a feature_key "live" only when it has reached the terminal node in every repo it touched.
9. `make -C backend check` and `npm --prefix frontend run check` both pass.

## Impacted sides
Both — `backend/` (GitHub App, webhooks, engine, API, migrations) and `frontend/`
(onboarding, flow editor, dashboard). Multiple new cross-side API contracts.

## Risk notes
- Secrets: GitHub App private key + webhook secret — never logged/committed (GUARDS).
- Multi-tenant isolation: every query scoped by tenant; authz on dashboard endpoints.
- Ingestion completeness: PR-only this slice; direct pushes deferred (documented).
- New persistence (Postgres + Redis) introduced to a scaffold that currently has neither.

## Recommended implementation tier
**architect** for the data model, GitHub App auth, webhook security, and the propagation
engine (new contracts + security-sensitive). **mid** implementers for per-side feature
code under those contracts. Review in a **separate pass** (`code-reviewer` / second harness),
plus a `security-reviewer` pass for the auth + webhook + secret handling.

## Recommended review path
Separate-pass review per `.claude/agents/review-routing.md`; security-reviewer for
App auth, signature verification, secret handling, and tenant isolation.
