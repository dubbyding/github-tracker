# TypeScript/React frontend — Mid tier. Maps to Sonnet-class.

## Suitable task types

- New component, view, or hook internal to `frontend/`
- Multi-file changes within `frontend/src/` (components, hooks, API client wiring)
- Moderate refactors (restructure a feature folder, no contract change)
- Judgment tests (interaction/state coverage, edge cases)

## Allowed file scope

- Anywhere under `frontend/`.
- Consumes the existing backend contract; **does not** redefine it.

## Required checks

- `npm --prefix frontend run check` (lint, typecheck, test) — show output.
- New behavior must have tests. React + TypeScript only; no `any` without a written reason.

## Escalation triggers

- Backend must change to match → `architect` (contract change, both sides + contract doc in one PR).
- Performance-sensitive rendering or large cross-feature refactor → `lead`.
- Auth / token / data-integrity decision → `architect`.
