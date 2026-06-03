<!-- TEST_PLAN template (complex work): what proves the change works before it ships. -->
# TEST_PLAN — <short title>

> Goal: see `GOAL.md`. Every success metric should map to a test or check below.

## What we are proving

<The behaviors that must hold for this change to be correct.>

## Unit / component tests

- [ ] <test — backend `go test` / frontend Vitest>
- [ ] <test>

## Integration tests

- [ ] <cross-component or backend↔frontend contract test>

## Manual verification

<Steps a human (or reviewer) runs to confirm behavior in a running app.>
1. <step → expected result>

## Edge cases & failure paths

- [ ] <malformed input rejected cleanly>
- [ ] <timeout / rate-limit / error path behaves correctly>
- [ ] <idempotency: re-running is safe>

## Required checks (must pass, output shown)

- [ ] `make -C backend check` _(if backend touched)_
- [ ] `npm --prefix frontend run check` _(if frontend touched)_
