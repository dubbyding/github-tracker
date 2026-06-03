# TypeScript Language Standard

Editable coding standard for TypeScript in this repo (frontend lives in `frontend/`, React 18 + Vite).

> **Full detail:** [`docs/standards/react-frontend.md`](../../docs/standards/react-frontend.md). This file is the concise index — the linked doc is authoritative for anything not covered here.

## Naming

- `camelCase` for variables/functions, `PascalCase` for types, components, and React components.
- `UPPER_SNAKE_CASE` for module-level constants.
- File names match their default export (`PascalCase.tsx` for components, `camelCase.ts` for modules).

## Structure

- `src/components/` — reusable presentational components.
- `src/features/` — feature-scoped UI + logic.
- `src/lib/` — api client, helpers, hooks.
- Keep modules single-purpose; co-locate tests as `*.test.ts(x)`.

## Error handling

- `try/catch` around fallible async calls; surface user-facing errors via UI state, not silent failures.
- Narrow `unknown` in catch blocks before use; never assume `error` is an `Error`.
- Centralize API/network error shaping in `src/lib/api.ts`, not per-component.

## No `any` without a written reason

- `any` requires an inline `// reason:` comment explaining why. Prefer `unknown` + narrowing.
- No `@ts-ignore`/`@ts-expect-error` without an adjacent justification comment.

## Strict TypeScript

- `strict` mode on. No implicit `any`, no unchecked index access leaking.
- Type props and public function signatures explicitly. Avoid non-null assertions (`!`) except where provably safe.

## Testing (Vitest)

- Vitest + React Testing Library. Test behavior, not implementation details.
- Cover key flows and conditional rendering. Mock network at the `fetch` boundary.

## Dependency rules

- Prefer the platform and existing utilities before adding a dependency; justify new ones.
- Only `VITE_`-prefixed env vars reach client code. No secrets in the bundle.

## Forbidden patterns

- `any` or `@ts-ignore` without a written reason.
- Class components (function components + hooks only).
- Inline `fetch` in components — go through `src/lib/api.ts`.
- Unformatted/unlinted code — Prettier and ESLint must be clean.
- Secrets or non-`VITE_` env access in client code.
