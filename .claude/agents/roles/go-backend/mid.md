# Go backend — Mid tier. Maps to Sonnet-class.

## Suitable task types

- New endpoint or handler internal to `backend/`
- Multi-file changes within `backend/` (handlers, services, internal packages)
- Moderate package refactors (no shared-contract change)
- Judgment tests (table-driven cases, error-path coverage)

## Allowed file scope

- Anywhere under `backend/`.
- May add packages under `backend/internal/`.
- **Not** the shared API contract between backend and frontend.

## Required checks

- `make -C backend check` (fmt, vet, lint, test) — show output.
- New behavior must have tests.

## Escalation triggers

- Frontend must change to match → `architect` (contract change, both sides + contract doc in one PR).
- Schema / data-model change → `architect`.
- Performance-sensitive hot path or wide-blast refactor → `lead`.
- Auth / security / data-integrity decision → `architect`.
