# Frontend Service

> The React + TypeScript browser UI for github-tracker. Renders backend health.

## Purpose

Provide the github-tracker web UI. Today it fetches and displays backend health
on load; it is the future home of repository/activity tracking views.

Stack: React 18, Vite 5, TypeScript 5, Vitest 2 + Testing Library. ESLint (flat
config) + Prettier. No runtime deps beyond `react` / `react-dom`.

## Directory structure

```
frontend/
  src/
    main.tsx          React bootstrap (mounts <App/> into #root)
    App.tsx           Root component
    App.test.tsx      Component test (fetch mocked)
    lib/api.ts        Central API client — the ONLY place that calls fetch
    test/setup.ts     Vitest setup (jest-dom matchers)
    vite-env.d.ts     Vite/import.meta env typings
  vite.config.ts      Vite + Vitest config (jsdom, globals, setup file)
  package.json        scripts + deps
```

## Entry points

- **`main.tsx`** — gets `#root`, throws if missing, renders `<App/>` inside
  `<StrictMode>` via `createRoot`.
- **`App.tsx`** — root component; on mount calls `getHealth()` and renders the
  status, a loading state, or an error alert.

## Key modules

### `lib/api.ts` — central client

- `BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'`.
- `interface Health { status: string; version: string }` — mirrors the backend
  `health.Status` JSON contract.
- Private `getJSON<T>(path)` — wraps `fetch`, throws
  `request failed: <status> <statusText>` on non-OK responses.
- `getHealth(): Promise<Health>` — `GET /healthz`.

**Rule:** every component reaches the backend through this module. Never call
`fetch` inline in a component.

## Runtime flow

```
mount (main.tsx) → <App/> useEffect → getHealth() → api.ts fetch GET /healthz
  → setHealth(...) → render status   (or setError(...) → render role="alert")
```

`App` uses an `active` flag in its effect cleanup to avoid setting state after
unmount.

## Configuration / environment

| Var | Default | Purpose |
|-----|---------|---------|
| `VITE_API_BASE_URL` | `http://localhost:8080` | Backend base URL. Must match backend `ADDR`. |

Vite only exposes `VITE_`-prefixed env vars to the client. No secrets in
frontend env — these values ship to the browser.

## Testing

- Vitest in `jsdom`, globals enabled, setup file `src/test/setup.ts` loading
  `@testing-library/jest-dom/vitest` matchers (see `vite.config.ts`).
- Component tests render with `@testing-library/react` and mock the network with
  `vi.spyOn(globalThis, 'fetch')` returning a `Response`; `vi.restoreAllMocks()`
  in `afterEach`. See `App.test.tsx` for the success and unreachable-backend cases.
- Run via `npm --prefix frontend run test` (or full `check`: lint + typecheck + test).

## Risks / gotchas

- **Never inline `fetch`** in components — extend `lib/api.ts` with a typed
  function and reuse it.
- **No `any`** without a written reason (project guard). Prefer precise types and
  `unknown` for caught errors.
- New endpoints: add the typed call to `lib/api.ts`, keep its types in sync with
  the backend handler, and update `../api-catalog.md` in the same PR.
- ESLint runs as a flat config; the TS compiler (`tsc --noEmit`) is responsible
  for catching undefined references, so `no-undef` is not relied on for TS files.
