# Agentic Workflow Standard

How agents operate in this repo. Applies to every task.

## Loop

1. **Understand** — read `AGENTS.md` + the stack standard. Use `explore` to locate code, don't guess paths.
2. **Plan** — for anything multi-file, draft a short plan (`planner` for big work).
3. **Implement** — `executor`. Smallest diff that solves the task. One concern per change.
4. **Guard** — formatting hooks run automatically on save. Don't fight them.
5. **Verify** — run the stack `check` target, show output. Failures block "done".
6. **Review** — separate pass: `code-reviewer` or `verifier`. No self-approval.

## Rules

- **Evidence over assertion.** "Tests pass" requires showing the run.
- **Parallel** independent tasks; **sequence** dependent ones.
- **Stay in lane** — backend vs frontend boundary is firm; cross it only via a stated API contract.
- **Docs before SDKs** — unsure about a library? `document-specialist` first.
- **No silent scope creep.** New scope → say so.

## Commit protocol

- Conventional Commits (`feat:`, `fix:`, `chore:`, `refactor:`, `test:`, `docs:`).
- Commit only when asked. Branch off default first if needed.
- Never commit secrets or `.env`.
