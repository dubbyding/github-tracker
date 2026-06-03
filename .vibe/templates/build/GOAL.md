<!-- GOAL template (complex work): crystallize intent before any plan or code. Fill every section. -->
# GOAL — <short title>

> Source user story (from PM, `.claude/agents/roles/project-manager.md`):
> _As a <user>, I want <capability>, so that <value>._

## Intent

<One paragraph: what this change is for, in plain language. Why now.>

## Success metrics

<How we know it worked. Observable, testable signals — not "it feels done".>
- <metric / acceptance signal>
- <metric / acceptance signal>

## Scope — in

<Exactly what this change will do.>
- <in-scope item>

## Scope — out

<Explicitly what this change will NOT do. Cut ambiguity here.>
- <out-of-scope item>

## Boundaries

<Constraints the work must respect.>
- Impacted side: backend | frontend | both _(if `both`, an API contract change is implied — see GUARDS "External contracts")_
- Guard categories in play (from `.vibe/GUARDS.md`): <list>
- Auth stance (if any endpoint exposes data): <state it>
- Standards that apply: `docs/standards/<...>.md`

## Definition of done

- [ ] Acceptance criteria above are met
- [ ] Guards in `.vibe/GUARDS.md` walked and satisfied
- [ ] `make -C backend check` passes (if backend touched) — output shown
- [ ] `npm --prefix frontend run check` passes (if frontend touched) — output shown
- [ ] Independent review (`code-reviewer` / `verifier`) approved — not self-approved
- [ ] `.claude/context/` updated if a durable fact changed (e.g. `api-catalog.md`)
