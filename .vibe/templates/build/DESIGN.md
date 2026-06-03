<!-- DESIGN template (complex work): the technical shape. Fill when the change has non-trivial structure. -->
# DESIGN — <short title>

> Goal: see `GOAL.md`. Plan: see `PLAN.md`.

## Overview

<The technical shape in a paragraph. What the code does and how the pieces fit.>

## Data flow

<How data moves: request → handler → response, or component → api client → backend.>

## Interfaces / signatures

<Key function signatures, types, component props, or endpoints introduced or changed.>
```
<signature / type / endpoint sketch>
```

## API contract impact

<If this touches the backend↔frontend boundary, describe the request/response shapes.>
- Endpoint(s): <method + path>
- Request shape: <...>
- Response shape: <...>
- Both sides updated in the same change? <yes/no> — Go handler + `frontend/src/lib/api.ts`
- `.claude/context/api-catalog.md` updated? <yes/no>

## Error & failure handling

<Error paths, status codes, slog log points. No swallowed errors; no leaked secrets.>

## Timeouts / retries / rate limits

<Server timeouts kept; outbound GitHub calls bounded; rate-limit handling if applicable.>

## Alternatives considered

<Options weighed and why this one. Keep it short — this prevents re-litigation later.>
