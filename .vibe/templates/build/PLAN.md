<!-- PLAN template (complex work): the approach and sequencing from GOAL to a reviewable change. -->
# PLAN — <short title>

> Goal: see `GOAL.md` in this build folder.

## Approach

<The strategy in a few sentences. The shape of the solution — detail lives in DESIGN.md.>

## Sequencing

<Ordered steps. Mark which can run in parallel and which are dependent.>
1. <step>
2. <step>

## Guard satisfaction

<For each in-play guard category from `.vibe/GUARDS.md`, state how this plan satisfies it.>
| Guard category | How this plan satisfies it |
|----------------|----------------------------|
| Auth & permissions | <...> |
| Data integrity | <...> |
| Idempotency | <...> |
| External contracts | <...> |
| Retries & timeouts | <...> |
| Observability & failure handling | <...> |
| Privacy & secret handling | <...> |
| Stack guards | <...> |

## Affected areas

- Backend: <files / "none">
- Frontend: <files / "none">
- Contract / `.claude/context/`: <files / "none">

## Open questions / risks

- <question or risk — resolve before implementing, or escalate to `architect`>
