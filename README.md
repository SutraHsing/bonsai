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

The command is `bonsai`. Install it with Go:

```sh
go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
```

Or install the npm package, `npm install --global bonsai-do`, or download a
prebuilt archive from the
[latest release](https://github.com/SutraHsing/bonsai/releases/latest).

Then run `bonsai init` in your project's root and choose the coding-agent
platforms to install for — Claude Code (`claude`), OpenCode (`opencode`), Codex
(`codex`), ZCode (`zcode`), and MiniMax Code (`mcode`).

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

MIT. `bonsai init` installs this license as `.bonsai/LICENSE`, with
`THIRD_PARTY_LICENSES.md` beside it — the notice for the one third-party skill
it ships, Matt Pocock's `writing-for-agents` (MIT). Commit both with the
manifest: they carry the notices for the assets a project installs.
