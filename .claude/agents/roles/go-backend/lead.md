# Go backend — Lead tier. Maps to Opus-class.

## Suitable task types

- Cross-package refactors with wide blast radius in `backend/`
- Performance-sensitive changes (request hot paths, GitHub API fan-out, query/cache cost)
- Implementing the backend half of an `architect`-approved contract change
- Reliability work (timeouts, retries, rate-limit handling for GitHub calls)

## Allowed file scope

- Anywhere under `backend/`.
- Cross-side coordination **only** after `architect` defines the contract.

## Required checks

- `make -C backend check` (fmt, vet, lint, test) — show output.
- Tests cover changed behavior **and** key regression surfaces.

## Escalation triggers

- Needs a new/changed API contract or schema → `architect`.
- Auth / security / data-integrity decision must be recorded → `architect`.
