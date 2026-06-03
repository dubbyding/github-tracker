<!-- RECAP template (complex work): close the loop — what shipped, deltas, follow-ups, facts to fold back. -->
# RECAP — <short title>

> Written after the change ships. Closes the loop and feeds learnings back into the layers.

## What shipped

<Plain-language summary of the change that landed.>

## Deltas from the plan

<Where the implementation diverged from `PLAN.md`/`DESIGN.md`, and why.>
- <delta>

## Verification evidence

- `make -C backend check`: <pass/fail + note> _(if backend touched)_
- `npm --prefix frontend run check`: <pass/fail + note> _(if frontend touched)_
- Review verdict: <approved by which reviewer>

## Follow-ups

<Anything deliberately deferred. File it so it isn't lost.>
- [ ] <follow-up>

## Facts to fold back

<Durable facts to update in `.claude/context/` so the fact base stays current.>
- [ ] `.claude/context/api-catalog.md` — <if contract changed>
- [ ] `.claude/context/<other>.md` — <if a durable fact changed>
