<!-- Local, mechanical operating config for Claude Code in this repo. Keep it terse; architecture lives in AGENTS.md / .claude/context/. -->
# Local operating config — github-tracker

## Commands

| Action | Command |
|--------|---------|
| Backend full check | `make -C backend check` (gofmt, vet, golangci-lint, test -race -cover) |
| Backend run | `make -C backend run` (serves `:8080`, override with `ADDR`) |
| Backend build | `make -C backend build` |
| Frontend full check | `npm --prefix frontend run check` (lint, typecheck, test) |
| Frontend dev | `npm --prefix frontend run dev` |

Run the relevant check(s) before claiming any task done.

## Default model-tier mapping

- junior → Haiku-class · mid → Sonnet-class · lead/architect → Opus-class.
- Choose the tier with `.claude/agents/routing.md`; escalate on contract/schema/security risk.

## Reviewer harness preference

1. Coding in Claude Code → prefer a second harness (Codex / Gemini CLI) for review if available.
2. No second harness → spawn a separate `code-reviewer` / `verifier` sub-agent.
3. Never self-approve in the same active context. Full rules: `.claude/agents/review-routing.md`.

## Boundaries / reminders

- `.env*` is git-ignored and read-denied (see `settings.json`). Never commit or print secrets/tokens.
- Backend = Go only; frontend = React + TS only; backend↔frontend contract changes touch both sides + `.claude/context/api-catalog.md` together.
- A `PostToolUse` guard auto-runs `gofmt` (Go) and `prettier` (TS/JS/JSON/CSS) on edited files.
