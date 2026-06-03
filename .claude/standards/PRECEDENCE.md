# Standards Precedence

Conflict-resolution order when two rules disagree. **Higher number loses to lower number** — apply the lowest-numbered applicable rule.

When two sources conflict, follow this order (1 wins):

1. **Task-specific constraints** — explicit instructions in the current task/prompt. These override everything below.
2. **Local service `AGENTS.md`** — a service-scoped `AGENTS.md` (e.g. a future `backend/AGENTS.md` or `frontend/AGENTS.md`). None exist yet; when added, they win over the root file for their subtree.
3. **Root `AGENTS.md`** — repo-wide operating contract at [`AGENTS.md`](../AGENTS.md): golden rules, lane boundaries, routing, definition of done.
4. **Framework standard** — the matching file in [`.claude/standards/frameworks/`](./frameworks/), e.g. [`react.md`](./frameworks/react.md). Framework rules override language rules where they overlap (e.g. React's "no inline fetch").
5. **Language standard** — the matching file in [`.claude/standards/languages/`](./languages/): [`go.md`](./languages/go.md), [`typescript.md`](./languages/typescript.md). Baseline per-language defaults.
6. **Generic external workflows** — general agentic guidance and conventions ([`docs/standards/agentic-workflow.md`](../docs/standards/agentic-workflow.md)) and any non-repo defaults. Lowest priority; yields to anything repo-specific above.

## Notes

- The `docs/standards/*` files are the **authoritative full detail** behind levels 4–5; each `.claude/standards/` file links to its counterpart. When `.claude/standards/` summary and `docs/standards/` detail disagree, treat it as a bug and reconcile — they are meant to be consistent.
- These standards are **editable project defaults**, not universal law. Override deliberately via a higher-precedence level, and say so (no silent scope creep).
