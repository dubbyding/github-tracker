# `.claude/agents/skills/` — project-specific skills for github-tracker.

Home for skills that are **specific to this repo** and not already covered by the global
toolchain. Add one only when a custom, repo-aware version is genuinely needed.

## Good candidates

- **Repo code-review checklist** — github-tracker's must-check list (stack guards, contract
  doc updated for `side: both`, GitHub API rate-limit/error handling, no committed secrets).
- **Release checklist** — steps to cut a release of the backend + frontend together.
- **Migration validation** — how to validate a schema / data-model change once persistence exists.
- **Integration-test setup** — bringing up backend + frontend together for end-to-end checks.

## Do NOT add here

- Generic skills already provided by the global toolchain (planning, generic review,
  generic search, commit helpers). Reference those instead of re-implementing them.
- Anything that duplicates `docs/standards/*` — link to the standard, don't fork it.

## Convention

- One folder or file per skill, named for what it does (e.g. `release-checklist.md`).
- Each skill starts with a one-line description of when to use it.
- Keep it concrete to github-tracker; defer generic behavior to the global toolchain.
