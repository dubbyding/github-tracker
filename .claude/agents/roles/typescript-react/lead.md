# TypeScript/React frontend — Lead tier. Maps to Opus-class.

## Suitable task types

- Cross-feature refactors with wide blast radius in `frontend/`
- Performance-sensitive changes (render cost, large lists of repos/activity, data fetching/caching)
- Implementing the frontend half of an `architect`-approved contract change
- Shared client infrastructure (API client, error/loading conventions, routing)

## Allowed file scope

- Anywhere under `frontend/`.
- Cross-side coordination **only** after `architect` defines the contract.

## Required checks

- `npm --prefix frontend run check` (lint, typecheck, test) — show output.
- Tests cover changed behavior **and** key regression surfaces.
- React + TypeScript only; no `any` without a written reason.

## Escalation triggers

- Needs a new/changed backend response shape or contract → `architect`.
- Auth / token / data-integrity decision must be recorded → `architect`.
