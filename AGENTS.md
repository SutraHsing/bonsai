# Bonsai — Agent Guide

Bonsai is an agent-native workflow toolkit (Go CLI + agent assets). It is shaped by light intervention: skills / commands / subagents / AGENTS.md as the interface, and workflow knowledge kept inline in the codebase rather than in external spec trees.

## Conventions

- Keep dependencies minimal; stdlib first.
- Documentation lives inline: code comments and this file, not separate spec trees.
- Hooks are seasoning: a few, small, event-driven; native agent mechanisms come first.
- Match the surrounding code style; comment density follows the code, not a template.
- CLAUDE.md is a symlink to AGENTS.md: one guide, whichever your harness loads.

# Bonsai Harness Workflow Instructions

The coding agent on this project is harnessed by Bonsai.

A Bonsai task runs through four phase skills: `bonsai-plan` → `bonsai-code` → `bonsai-review` → `bonsai-finish`.

A task's status (in `.bonsai/tasks/*/task.json`: planning → coding → reviewing → finishing → finished) is its lifecycle.
`task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
When `bonsai` is missing, stop and tell the user; when the CLI rejects a move, fix what it names and rerun.
A session works on at most one unfinished task at a time; `/bonsai-start` establishes it,
by picking an existing unfinished task, or by starting a new one.
With no task, discuss the idea; offer to start a task at the end, only on a clear yes.
Every phase transition pauses for the user: summarize, present, and advance on approval.

Inline refs in the task docs (`{"ref": "path"}` lines beside the prose) anchor
subagent context to this file, to code and its comments, and to docs reached
by pointers — there is no separate spec tree.
