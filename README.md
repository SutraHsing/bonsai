# Bonsai 🌳

Delicate agent-native flow toolkit for coding agents.

> A bonsai is shaped by pruning carefully, not by leaving it wildy.

Note essentials down from your context and run the agent by it as your expectations.

## Workflow

A task moves through four phases; the `status` in its `task.json` names the
active one. Each phase is a skill that drives the session and delegates the
heavy reading and writing to subagents.

```text
    /bonsai-start ──── establishes the session task
          │
          ▼  status: planning
    /bonsai-plan ───── interviews you, brainstorms, writes down the task artifacts and refs
          │
          ├── optional ──▶ bonsai-doc-reviewer
          │
          ▼  status: coding
    /bonsai-code ───── assembles context, delegates
          │
          ├───────────────▶ bonsai-coder
          │
          ▼  status: reviewing
    /bonsai-review ─── runs the review pass, adjudicates findings with you
          │
          ├── optional ──▶ bonsai-reviewer
          │
          ▼  status: finishing
    /bonsai-finish ─── lands the commits, archives the task
          │
          ▼  status: finished
```

### Task artifacts

Task artifacts live in `.bonsai/tasks/<MM-DD-slug>/` while the task runs.

- `task.json` — written by `bonsai task`: status, title, base commit, branch,
  worktree.
- `prd.md` — written by `/bonsai-plan`: goal, non-goals, acceptance criteria;
  its first line is the process line.
- `design.md` — written by `/bonsai-plan` when a boundary, contract, or
  trade-off needs it: chosen approach, rejected alternatives, contracts.
- `implement.md` — written by `/bonsai-plan`, worked through by `bonsai-coder`:
  ordered checklist, Verification, Rollback, Dispatcher notes.
- `refs` — fenced `ref` blocks beside the prose in the task docs: repo paths
  (and optional `#fragment` anchors) the coder builds against and the reviewer
  checks.

## Install

The command is `bonsai`. Install it with Go:

```sh
go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
```

Or install the npm package, `npm install --global bonsai-do`, or download a
prebuilt archive from the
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

## License

MIT. See [LICENSE](LICENSE) and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
