# Bonsai — Agent Guide

Bonsai is an agent-native workflow toolkit (Go CLI + agent assets). It is shaped by light intervention: skills / subagents / AGENTS.md are the interface, and workflow knowledge is kept in the codebase rather than in documents outside it.

## Conventions

- Keep dependencies minimal; stdlib first.
- Documentation is kept in the code: in comments and in this file. The reasons behind a design and the alternatives set aside are kept under `docs/` ([index.md](docs/index.md)), hand-reviewed; read them before changing a skill, an agent definition or the hook. When code and a note disagree, the code is right: the false note is fixed or deleted in the same change.
- A skill under `.agents/skills/` ships only when its `SKILL.md` frontmatter has `bonsai-distribute: true`; untagged skills stay in this repository. `readable-code` is untagged and still reaches new installs: `bonsai init` writes it once from `internal/assets/starter/`, and `bonsai update` leaves it alone.
- Keep hooks few, small and event-driven; prefer the agent's native mechanisms.
- Match the surrounding code style; comment density follows the code, not a template.
- Write everything in plain prose, replies and files alike: full sentences, one meaning each, meant exactly as written — no metaphor, no figure of speech, no compressed statement.
- `sh scripts/verify.sh` runs the checks for the whole project, and CI runs the same script. Run it before you say a change is done.
- CLAUDE.md is a symlink to AGENTS.md: one guide, whichever your harness loads.
- Tasks work in a git worktree, one per task, beside the main checkout: `../<repo>-worktrees/<task dir>`, `<repo>` being the checkout's directory name, on a branch named by the slug and created from an updated `main`. Sessions and bonsai commands stay in the main checkout, which stays on `main`; the code lives in the worktree.

## Skills

- `planning` (`bonsai-plan`), interview skill: `none`
- `coding` (self-coding or `bonsai-coder`) and `reviewing` (self-check or `bonsai-reviewer`), skills: `readable-code`, `use-modern-go`, `writing-for-agents`

# Bonsai Workflow Instructions

Work that changes this project is managed by a Bonsai task.
A task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status is its lifecycle: planning → coding → reviewing → finishing → finished.
Task files live in `.bonsai/tasks/<dir>/`; `task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
`bonsai task list` shows unfinished tasks.
When `bonsai` is missing, stop and ask the user.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
With no session task, ask whether to start one to track the work; start one only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.
