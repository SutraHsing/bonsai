# Bonsai — Agent Guide

Bonsai is an agent-native workflow toolkit (Go CLI + agent assets). It is shaped by light intervention: skills / subagents / AGENTS.md as the interface, and workflow knowledge kept inline in the codebase rather than in external spec trees.

## Conventions

- Keep dependencies minimal; stdlib first.
- Documentation lives inline: code comments and this file. The reasons behind a design and the alternatives set aside are kept under `docs/` ([index.md](docs/index.md)), hand-reviewed; read them before changing a skill, an agent definition or the hook. Code wins over any note: a false one is fixed or deleted in the same change.
- A skill under `.agents/skills/` ships only when its `SKILL.md` frontmatter has `bonsai-distribute: true`; untagged skills stay in this repository.
- Hooks are seasoning: a few, small, event-driven; native agent mechanisms come first.
- Match the surrounding code style; comment density follows the code, not a template.
- `sh scripts/verify.sh` runs the checks for the whole project, and CI runs the same script. Run it before you say a change is done.
- CLAUDE.md is a symlink to AGENTS.md: one guide, whichever your harness loads.
- Tasks work in a git worktree, one per task, beside the main checkout: `../<repo>-worktrees/<task dir>`, `<repo>` being the checkout's directory name, on a branch named by the slug and cut from an updated `main`. Sessions and bonsai commands stay in the main checkout, which stays on `main`; the code lives in the worktree.

# Bonsai Workflow Instructions

Work that changes this project is managed by a Bonsai task.
A task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status is its lifecycle: planning → coding → reviewing → finishing → finished.
Task files live in `.bonsai/tasks/<dir>/`; `task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
`bonsai task list` shows unfinished tasks.
When `bonsai` is missing, stop and ask the user.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
Questions and read-only work need no task. Before editing the project, offer to start a task; start one only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.
