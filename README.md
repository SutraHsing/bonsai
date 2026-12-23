# Bonsai 🌳

Agent-native workflow toolkit for coding agents. Skills, subagents and AGENTS.md
are the interface; workflow knowledge lives inline in the codebase,
not in external spec trees.

> A bonsai is shaped by pruning what's already there — not by wiring it onto a
> frame.

## Status

Unreleased. The Go CLI and the agent assets are in place; this
repository's own features are built through Bonsai tasks.

## Install

The command is `bonsai`. Install it one of three ways:

```sh
go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
```

```sh
npm install --global bonsai-do
```

Or download a prebuilt archive from the
[latest release](https://github.com/SutraHsing/bonsai/releases/latest):
Windows archives are zip, and `checksums.txt` lists every file's SHA-256.
`bonsai --version` reports the version the binary was built from — `dev` for
a local `go build` from a working tree.

Prebuilt binaries and the npm packages cover six platforms; npm installs the
matching `bonsai-do-<platform>` package alongside `bonsai-do`:

| OS | Architecture | npm platform package |
|---|---|---|
| macOS (`darwin`) | x86-64 (`x64`) | `bonsai-do-darwin-x64` |
| macOS (`darwin`) | ARM64 (`arm64`) | `bonsai-do-darwin-arm64` |
| Linux (`linux`) | x86-64 (`x64`) | `bonsai-do-linux-x64` |
| Linux (`linux`) | ARM64 (`arm64`) | `bonsai-do-linux-arm64` |
| Windows (`win32`) | x86-64 (`x64`) | `bonsai-do-win32-x64` |
| Windows (`win32`) | ARM64 (`arm64`) | `bonsai-do-win32-arm64` |

On other platforms, `go install` builds from source.

Then set up a project: run `bonsai init` in its root. It interactively asks
which coding-agent platforms to install for — Claude Code (`claude`), OpenCode
(`opencode`), Codex (`codex`), ZCode (`zcode`), and MiniMax Code (`mcode`) —
and takes the choice non-interactively with `--platform` (comma-separated,
repeatable, or `all`):

```sh
bonsai init --platform opencode,codex
bonsai init --platform claude,opencode
bonsai init --platform mcode
bonsai init --platform all
```

It installs the agent assets — skills, subagents in each selected platform's
format, the `/bonsai-start` entry skill, and a harness block in AGENTS.md —
and records what it wrote in `.bonsai/assets.json`. When `claude` is among the
selected platforms, skills are also linked under `.claude/skills` and CLAUDE.md
is linked to AGENTS.md. When `claude`, `zcode`, or `mcode` is selected, a
SessionStart hook is registered in that platform's project config —
`.claude/settings.json`, `.zcode/config.json`, or `.minimax/hooks.json`: at
session start, resume, and compact it names the session's task, or points to
`/bonsai-start` when the session has no task.
Claude Code holds the hook until you accept the workspace trust prompt; review
it with `/hooks`. To switch the Claude Code hook off, delete its entry or set
`"disableAllHooks": true` in `.claude/settings.json`. ZCode asks you to trust
the workspace's hooks at the next session start — trust it once; to switch the
hook off, set `"enabled": false` on its entry in `.zcode/config.json`. MiniMax Code reads its project hook from `.minimax/hooks.json` and injects its plain-text output; turn the hook on once in MCode's Settings → Hooks → Project — editing the entry switches it off again.
OpenCode has no hook config of its own — its hooks are plugins — so for
`opencode` the same line comes from the plugin `bonsai init` installs at
`.opencode/plugins/bonsai.js`. OpenCode loads it by itself; it runs before the
first request of each turn and names the session's task or points to
`/bonsai-start`. To switch it off, add `"-bonsai.session-start"` to `plugins` in
`.opencode/opencode.json` (or in whichever `opencode.json(c)` you already keep).

For `mcode`, `bonsai init` also installs three custom agents — `bonsai-coder`,
`bonsai-doc-reviewer`, and `bonsai-reviewer` — as
`~/.minimax/agents/<name>/agent.md`. MCode reads custom agents only from its
user-level data directory, so these files live outside the project: the
default is `~/.minimax/agents/`, overridden by `MINIMAX_DATA_DIR`, then
`MAVIS_DATA_DIR`. The manifest still records them as `.minimax/agents/...`;
`bonsai update` reinstalls a missing agent on a fresh machine, reports a
conflict when one was modified (`--force` overwrites), and stops tracking the
agents when `mcode` is deselected — it leaves the files in place. Because they
live in one user-level directory, the agents are shared by every Bonsai project
on the machine; to remove them for good, delete
`~/.minimax/agents/bonsai-*` by hand. Restart MCode sessions to load new or
updated agents.

Restart your agent session and run `/bonsai-start`.

Commit `.bonsai/assets.json` and the two license files beside it, and when
`claude` or `mcode` is selected `.claude/settings.json` or
`.minimax/hooks.json`: the manifest is the baseline `bonsai update` syncs your
installed assets against when a newer binary ships changes — locally modified
files are kept and reported, `--force` overwrites them (this repository
gitignores its own manifest; the asset source keeps no install record).

`bonsai task` owns the task lifecycle: `new <slug> <title>` opens a task,
`advance [task]` moves it to its next status, refusing the move when its gate
fails; moving it to `finished` also moves the task directory into
`.bonsai/tasks/archive/{YYYY-MM}/`. A convention that keeps a task's code in a
linked git worktree passes its directory — `advance --worktree <dir> [task]` —
and the skills work there. The skills run these commands for you; when
`bonsai` is missing, they stop and ask for it. `bind <task>` ties the session
to a task so the hook can name it; `list`, `status` and `refs` are there for
looking.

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

MIT. `bonsai init` installs this license as `.bonsai/LICENSE`, with
`THIRD_PARTY_LICENSES.md` beside it — the notice for the one third-party skill
it ships, Matt Pocock's `writing-for-agents` (MIT). Commit both with the
manifest: they carry the notices for the assets a project installs.
