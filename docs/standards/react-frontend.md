# React Frontend Standard

Target: **React 18 + TypeScript**, Vite build. App lives in `frontend/`.

## Layout

```
frontend/
  src/
    components/   reusable presentational components
    features/     feature-scoped UI + logic
    lib/          api client, helpers, hooks
    App.tsx, main.tsx
  package.json, tsconfig.json
  .eslintrc.cjs, .prettierrc
```

## Rules

- **TypeScript strict**. No `any` without an inline `// reason:` comment. No `@ts-ignore` without justification.
- **Function components + hooks only.** No class components.
- **Format**: Prettier (enforced by guard hook). **Lint**: ESLint must be clean.
- **State**: local `useState`/`useReducer`; lift only when shared. No global store until justified.
- **Effects**: `useEffect` only for real side effects; correct dependency arrays; clean up subscriptions.
- **Props typed** explicitly. Avoid prop drilling > 2 levels — use composition or context.
- **API access** goes through `src/lib/api`. Components never `fetch` inline.
- **Accessibility**: semantic HTML, labels, keyboard nav. No `div` buttons.
- **No secrets** in client code. Only `VITE_`-prefixed public env vars.

## Testing

- Vitest + React Testing Library. Test behavior, not implementation.
- Cover key user flows and conditional rendering.

## Commands

```
npm --prefix frontend run check    # lint + typecheck + test (run before "done")
npm --prefix frontend run dev      # dev server
```
