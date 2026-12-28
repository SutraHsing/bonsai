# Bonsai 🌳

A meticulous, agent-native workflow toolkit for coding agents.

Bonsai gives a coding agent a task lifecycle to follow — planning, coding,
reviewing, finishing — written down in your repository and driven by skills,
subagents, and task docs instead of a long chat history.

## Install

Requires Node.js 18 or newer.

```sh
npm install --global bonsai-do
```

This installs the `bonsai` command with prebuilt binaries for macOS, Linux,
and Windows on arm64 and x64.

To install with Go or a prebuilt archive instead, see the
[installation section](https://github.com/SutraHsing/bonsai#install) of the
repository README.

## Quick start

Run `bonsai init` in your project's root and choose the coding-agent platforms
to install for — Claude Code, OpenCode, Codex, ZCode, and MiniMax Code. Restart
your agent session and run `/bonsai-start`.

## Commands

```text
bonsai init    install the workflow assets into the current directory
bonsai update  sync installed assets against .bonsai/assets.json
bonsai task    task lifecycle: new, list, status, advance, bind
bonsai hook    SessionStart hook: one line naming the session task, or no output
```

## Links

- [Repository](https://github.com/SutraHsing/bonsai)
- [Releases](https://github.com/SutraHsing/bonsai/releases)
- [License](https://github.com/SutraHsing/bonsai/blob/main/LICENSE)
- [Third-party licenses](https://github.com/SutraHsing/bonsai/blob/main/THIRD_PARTY_LICENSES.md)
