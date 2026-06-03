# Review routing — who reviews the change, by preference order.

**Core rule: never self-approve in the same active context.** Authoring and review are separate passes. Prefer a *different harness* for the review when one is available; otherwise a separate sub-agent in the current harness.

## Preference order (by where the code was written)

1. **Coding in Claude Code** → prefer a **Codex** or **Gemini CLI** reviewer if available.
2. **Coding in Codex** → prefer a **Claude Code** or **Gemini** reviewer.
3. **Coding in Gemini** → prefer a **Codex** or **Claude Code** reviewer.
4. **No second harness available** → spawn a **separate `code-reviewer` / `verifier` sub-agent** in the current harness (fresh context, not the implementer's).

## Preferred vs. fallback

- **Preferred:** a different harness reviews — independent model, independent context.
- **Fallback:** same harness, but a distinct sub-agent with a clean context, reviewing per `.claude/agents/roles/reviewer.md`.
- **Never:** the implementing agent approving its own diff in the same context.

## What the reviewer checks

Per `.claude/agents/roles/reviewer.md`: against the user story, `.vibe/GUARDS.md`, `.claude/standards/`, for regressions (not just style), missing tests, and contract/rollout risk. The reviewer confirms the stack check output is shown and green:

- Backend: `make -C backend check`
- Frontend: `npm --prefix frontend run check`

This complements the AGENTS.md routing table, where review is a separate pass via `code-reviewer` / `security-reviewer` / `verifier`.
