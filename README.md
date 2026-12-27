# Bonsai 🌳

A meticulous, agent-native workflow toolkit for coding agents.

> A bonsai is shaped by careful, deliberate pruning — not by leaving it
> overgrown and untended.

Where vibe coding spells everything out in a long, unmanaged conversation and
hopes the agent finishes from what remains in memory, Bonsai writes the
essentials down first and runs the agent against that record.

## Workflow

A task moves through four phases; the `status` in its `task.json` names the
active one. Each phase is a skill that drives the session and delegates the
heavy lifting to subagents.

```text
    /bonsai-start ──── establishes the session task, routes on its status
          │
          ▼  status: planning
    /bonsai-plan ───── interviews you, brainstorms, writes the task docs and refs
          │
          ├──────────────▶ bonsai-doc-reviewer
          │
          ▼  status: coding
    /bonsai-code ───── assembles context, delegates
          │
          ├──────────────▶ bonsai-coder
          │
          ▼  status: reviewing
    /bonsai-review ─── runs the review pass, adjudicates findings with you
          │
          ├──────────────▶ bonsai-reviewer
          │
          ▼  status: finishing
    /bonsai-finish ─── lands the commits, archives the task
          │
          ▼  status: finished
```

Subagents, each dispatched only where the task's process line says so: 
`bonsai-doc-reviewer` reviews the task docs; 
`bonsai-coder` writes the code; 
`bonsai-reviewer` audits and fixes the diff (or a self-check replaces it).

### Task artifacts

Task artifacts live in `.bonsai/tasks/<MM-DD-slug>/` while the task runs; once
`finished`, the directory moves to `.bonsai/tasks/archive/{YYYY-MM}/`.

- `task.json` — written by `bonsai task`: status, title, base commit, branch,
  worktree.
- `prd.md` — written by `/bonsai-plan` for every task: goal, non-goals, the
  current state and facts, decisions and reasons, acceptance criteria; its
  first line is the process line.
- `design.md` — written by `/bonsai-plan` when a decision or a contract is
  worth its own record, or a string or format has to be exact: the decision,
  rejected alternatives, contracts.
- `implement.md` — written by `/bonsai-plan` when order is a constraint or a
  step is hard to undo: ordered checklist, Verification, Rollback, Dispatcher
  notes.
- A task that needs neither is planned with `prd.md` alone.
- `refs` — fenced `ref` blocks beside the prose in the task docs: repo paths
  (and optional `#fragment` anchors) the coder builds against and the reviewer
  checks.

## Install

The command is `bonsai`. Install it with Go:

```sh
go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
```

Or install it with npm:

```sh
npm install --global bonsai-do
```

Or download a prebuilt archive from the
[latest release](https://github.com/SutraHsing/bonsai/releases/latest).

Then run `bonsai init` in your project's root and choose the coding-agent
platforms to install for — Claude Code, OpenCode, Codex, ZCode, and
MiniMax Code.

Restart your agent session and run `/bonsai-start`.

## Philosophy

1. **The codebase is the spec.** No parallel doc tree to keep in sync: code that
   reads as documentation, native comments carrying the why, and the AGENTS.md /
   CLAUDE.md files coding agents already read as the agent-facing layer. Nothing
   extra to maintain — so nothing drifts or rots.
2. **Agent-native mechanisms first** — skills, subagents, AGENTS.md:
   the portable common denominator across coding agents, not tool-specific
   plumbing.
3. **Hooks as seasoning, not structure** — used sparingly and kept debuggable;
   never the backbone of the workflow.
4. **One Go binary** — CLI and hooks alike ship as one fast, static,
   dependency-light binary. No runtime to install, no script sprawl.
5. **Fewer constraints as models grow** — Bonsai records what a model cannot
   know by itself: the goal, the facts and the decisions behind a change. What
   it tells the model about how to work stays down to the few rules the model
   still needs, and as models improve those are the rules it drops.

## License

MIT. See [LICENSE](LICENSE) and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
