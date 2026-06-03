<!-- GOAL template (light work): trimmed intent + done definition for small, low-risk changes. -->
# GOAL (lite) — <short title>

> User story: _As a <user>, I want <capability>, so that <value>._

## Intent

<One or two sentences: what and why.>

## Scope

- In: <what this change does>
- Out: <what it deliberately does not do>
- Impacted side: backend | frontend | both _(if `both`, see GUARDS "External contracts")_

## Done definition

- [ ] Acceptance met: <observable signal>
- [ ] Relevant `.vibe/GUARDS.md` items satisfied
- [ ] `make -C backend check` / `npm --prefix frontend run check` passes (touched side) — output shown
- [ ] Independent review approved (not self-approved)
