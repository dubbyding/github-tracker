# React Framework Standard

Editable framework standard for React 18 in this repo (frontend lives in `frontend/`).

> **Full detail:** [`docs/standards/react-frontend.md`](../../docs/standards/react-frontend.md). This file is the concise index — the linked doc is authoritative for anything not covered here.

## Component / module structure

- Function components + hooks only. **No class components.**
- `src/components/` reusable presentational; `src/features/` feature-scoped UI + logic; `src/lib/` client/helpers/hooks.
- Keep components small and single-responsibility. Compose rather than prop-drill (> 2 levels → context or composition).
- Props typed explicitly.

## State management guidance

- Local `useState`/`useReducer` first; lift state only when genuinely shared.
- No global store until justified in writing.
- `useEffect` only for real side effects, with correct dependency arrays and cleanup of subscriptions.

## Data fetching — MUST go through `src/lib/api.ts`

- All network access goes through the central client in `src/lib/api.ts`. **Never inline `fetch` in a component.**
- Components call typed API functions; the client owns base URL, headers, and error shaping.

## Validation patterns

- Validate/parse external data (API responses, user input) at the boundary before it enters component state.
- Treat API responses as untrusted shapes until narrowed to typed values.

## API boundary rules

- Request/response types mirror the shared API catalog/contract. Keep them in sync with the backend.
- Contract changes require updating both sides + the contract doc in the same PR (per root AGENTS.md).
- The frontend stays in its lane: cross the backend boundary only via the stated API contract.

## Testing patterns

- React Testing Library + Vitest. Test user-visible behavior.
- Mock the network at the `fetch` boundary; assert on rendered output and interactions, not internals.

## Common anti-patterns

- Inline `fetch`/`axios` in components instead of `src/lib/api.ts`.
- Class components.
- Premature global state / unnecessary context.
- `useEffect` for derived state, or missing/incorrect dependency arrays.
- Prop drilling beyond 2 levels.
- `div`-as-button and other non-semantic, inaccessible markup.
