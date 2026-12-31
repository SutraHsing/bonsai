# Bonsai 🌳

A meticulous, agent-native workflow toolkit for coding agents.

> A bonsai is shaped by careful, deliberate pruning — not by leaving it
> overgrown and untended.

In vibe coding, everything the agent needs stays in a long conversation that nobody manages, and the agent is expected to finish from what is still in its context. Bonsai writes the essentials down first and runs the agent against that record.

## Workflow

A task moves through four phases; the `status` in its `task.json` names the
active one. Each phase is a skill that drives the session and delegates work to subagents.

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

## Skills

`bonsai init` installs the five workflow skills, plus `readable-code` with a
`## Skills` block in `AGENTS.md` that tells the agent when to use it:

```markdown
## Skills

- `planning` (`bonsai-plan`), interview skill: `none`
- `coding` (self-coding or `bonsai-coder`) and `reviewing` (self-check or `bonsai-reviewer`), skills: `readable-code`
```

The block and `readable-code` are yours: `bonsai update` does not touch them,
and `bonsai init` leaves an existing `## Skills` section or `readable-code` skill
as it is.
Replace `none` with an interview skill such as `grill-me`, add or remove skill
names, or delete a line. Keep the block above the `# Bonsai Workflow
Instructions` heading: everything from that heading to the end of the file
belongs to `bonsai update`.

## Extensions

Two optional side panels show the Bonsai task the current session is bound to:
one for [OpenChamber](extensions/openchamber/README.md) and one for
[ZCode](extensions/zcode/README.md). They are enhancements rather than part of
the workflow, and Bonsai works the same without them; each README has the
install steps.

## Philosophy

1. **The codebase is the spec.** No second set of documents to keep in sync: code that reads as documentation, comments that state the reason, and the AGENTS.md / CLAUDE.md files that coding agents already read. Nothing extra to maintain, so nothing falls out of date.
2. **Agent-native mechanisms first** — skills, subagents, AGENTS.md: the mechanisms every coding agent supports, not mechanisms tied to one tool.
3. **Few hooks** — a small number, each event-driven and runnable as one command by hand; none that the workflow depends on.
4. **One Go binary** — CLI and hooks alike ship as one fast, static, dependency-light binary. No runtime to install, and no separate scripts to maintain.
5. **Fewer constraints as models grow** — Bonsai records what a model cannot know by itself: the goal, the facts and the decisions behind a change. What it tells the model about how to work is only the few rules the model still needs, and as models improve, those are the rules it removes.

## License

MIT. See [LICENSE](LICENSE) and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
