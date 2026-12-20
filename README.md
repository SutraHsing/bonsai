# Bonsai 🌳

Agent-native workflow toolkit for coding agents. Skills, slash commands, subagents
and AGENTS.md are the interface; workflow knowledge lives inline in the codebase,
not in external spec trees.

> A bonsai is shaped by pruning what's already there — not by wiring it onto a
> frame.

## Status

Early scaffold. Go CLI + agent assets to come.

## Install

```sh
go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
```

Then set up a project: run `bonsai init` in its root. It installs the agent
assets — skills, subagents, the `/bonsai-start` entry skill, and a harness
block in AGENTS.md (CLAUDE.md linked to it) — and records what it wrote in
`.bonsai/assets.json`. Restart your agent session and run `/bonsai-start`.

Commit `.bonsai/assets.json`: it is the baseline `bonsai update` syncs your
installed assets against when a newer binary ships changes — locally modified
files are kept and reported, `--force` overwrites them (this repository
gitignores its own copy; the asset source keeps no install record).

`bonsai task` owns the task lifecycle: `new <slug> <title>` opens a task,
`advance [task]` moves it to its next status, refusing the move when its gate
fails. The phase skills run both at each approved transition, so `bonsai` must
stay on `PATH` in your agent sessions — when it is missing, the workflow stops
and asks for it. `list`, `status` and `refs` are there for looking.

## Philosophy

1. **The codebase is the spec.** No parallel doc tree to keep in sync: code that
   reads as documentation, native comments carrying the why, and the AGENTS.md /
   CLAUDE.md files coding agents already read as the agent-facing layer. Nothing
   extra to maintain — so nothing drifts or rots.
2. **Agent-native mechanisms first** — skills, commands, subagents, AGENTS.md:
   the portable common denominator across coding agents, not tool-specific
   plumbing.
3. **Hooks as seasoning, not structure** — used sparingly and kept debuggable;
   never the backbone of the workflow.
4. **One Go binary** — CLI and hooks alike ship as one fast, static,
   dependency-light binary. No runtime to install, no script sprawl.
