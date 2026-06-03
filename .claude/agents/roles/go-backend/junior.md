# Go backend — Junior tier. Maps to Haiku-class.

## Suitable task types

- Single-file fixes in `backend/`
- Mechanical test updates (assertion/fixture tweaks)
- Rename/extract refactors with no behavior change
- Low-risk config/docs edits (e.g. `backend/.env.example`, comments)

## Allowed file scope

- Inside `backend/` only.
- One file, or a tight obvious cluster.
- **No** changes to shared API request/response shapes.

## Required checks

- `make -C backend check` (fmt, vet, lint, test) — show output.

## Escalation triggers

- Change spreads across multiple packages → `mid`.
- Touches an HTTP handler's request/response contract → `architect`.
- Touches persistence/data model → `architect`.
- Any auth/secrets/data-integrity concern → `architect`.
