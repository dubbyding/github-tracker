# TypeScript/React frontend — Junior tier. Maps to Haiku-class.

## Suitable task types

- Single-file fixes in `frontend/src/`
- Mechanical test updates (snapshot/assertion bumps)
- Rename/extract refactors with no behavior change
- Low-risk config/docs edits (e.g. `frontend/.env.example`, comments)

## Allowed file scope

- Inside `frontend/` only.
- One component/module, or a tight obvious cluster.
- **No** changes to the shape of data fetched from the backend.

## Required checks

- `npm --prefix frontend run check` (lint, typecheck, test) — show output.
- React + TypeScript only. No plain-JS components. No `any` without a written reason.

## Escalation triggers

- Change spreads across multiple components/modules → `mid`.
- Needs a new/changed backend response shape → `architect`.
- Any auth/token-handling concern → `architect`.
