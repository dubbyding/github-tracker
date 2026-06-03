# Tier routing — pick junior / mid / lead / architect for a PM user story.

Routing inputs (from the PM handoff):

- **# files changed** — single vs. several vs. wide blast radius.
- **Side** — backend-only, frontend-only, or cross-side (both).
- **Contract / data-model impact** — does it touch the shared API contract or persistence schema?
- **Security / data-integrity risk** — auth, tokens, secrets, correctness of stored data.
- **Ambiguity** — can the PM write firm acceptance criteria, or is scope unclear?

## Decision table

| Signal | junior | mid | lead | architect |
|--------|:------:|:---:|:----:|:---------:|
| Files changed | 1 (or tight cluster) | several, one side | many / wide blast | n/a (specs, doesn't code) |
| Side | one stack | one stack | one stack, or both *after* contract set | cross-side contract owner |
| API contract / data-model impact | none | none | none (builds to approved contract) | **yes** |
| Security / data-integrity decision | none | none | none (implements decision) | **yes** |
| Behavior change | mechanical only | normal feature/judgment | performance / large refactor | direction-setting |
| Ambiguity | none | low | low–moderate | resolves design ambiguity |

## Rules

1. **Any** contract, schema, or security/data-integrity *decision* → `architect` first. The architect then routes implementation down-tier.
2. **Cross-side (`both`)** always implies a contract touch → start at `architect`. Per repo rule, the contract change updates **both sides + the contract doc in the same PR**.
3. Stay-in-lane: a non-architect tier works **one stack only**.
4. When two tiers seem to fit, pick the **higher** tier if any contract/security/integrity signal is present; otherwise the **lower** to keep diffs small.
5. High ambiguity that blocks firm acceptance criteria → back to the **PM** before any tier starts.

## Stack-specific tier files

- Go backend: `.claude/agents/roles/go-backend/{junior,mid,lead}.md`
- TypeScript/React: `.claude/agents/roles/typescript-react/{junior,mid,lead}.md`
