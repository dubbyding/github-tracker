<!-- SHIP template (complex work): the pre-merge gate. Everything below must be true before merging. -->
# SHIP — <short title>

> Final gate between review and recap. Do not merge until every box is checked.

## Pre-merge checklist

- [ ] `GOAL.md` definition of done fully met
- [ ] `make -C backend check` passes — output shown _(if backend touched)_
- [ ] `npm --prefix frontend run check` passes — output shown _(if frontend touched)_
- [ ] All `.vibe/GUARDS.md` categories satisfied
- [ ] Independent review in `REVIEW.md` = **Approve** (not self-approved)
- [ ] Contract change (if any) complete on both sides + `.claude/context/api-catalog.md`
- [ ] No secrets / `.env` committed; no tokens logged
- [ ] Diff is small and one-concern; no leftover debug code (`fmt.Println`, `console.log`, TODO/HACK)

## Commit / PR

- Conventional Commit type: feat | fix | chore | refactor | test | docs
- Summary line: <...>
- Branch: <...>

## Rollout & rollback

- Rollout notes: <how this goes live; any flags/config>
- Rollback plan: <how to revert cleanly if it misbehaves>
