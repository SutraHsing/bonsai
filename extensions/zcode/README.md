# Bonsai for ZCode

A side panel for ZCode that keeps the current session's Bonsai task in view: its phase, where its code lives, its task docs, and the project's other unfinished tasks. It updates as `task.json`, task docs, and session records change, and never binds, advances, archives, or writes.

## What the panel shows

Four cards, in order:

- **Task** — the bound task's directory and `status` badge, its title, and a track of the five phases, each shown with a mark and its name, in the order planning, coding, reviewing, finishing, finished: `✓` for a phase passed, `●` for the current one (shown emphasized), and `○` for the ones ahead, so a task in reviewing reads `✓ planning ✓ coding ● reviewing ○ finishing ○ finished`; the track wraps when the panel is narrow. The current phase's skill follows its name (for example `● reviewing · bonsai-review`). A status outside that sequence is shown as text, without the track.
- **Location** — `branch`, `worktree` (shown as `main checkout` when empty; its Copy button copies the resolved absolute path), and `base` as a short SHA — empty until the task enters `coding`.
- **Task docs** — the task docs that exist, in the order `prd.md`, `design.md`, `implement.md`, each with its project-relative path and a Copy button; click a name to expand a rendered Markdown preview; an http(s) link in it opens in ZCode's browser pane, and no other link does anything.
- **Unfinished tasks** — every unfinished task in the project, with the bound one highlighted. After the task name and status are platform badges for the coding agents bound to it, in the fixed order Claude Code, OpenCode, ZCode, MCode, WorkBuddy, and Unknown; a record without a platform prefix shows Unknown, and a platform with more than one bound session shows its count (for example `ZCode ×2`). Clicking a badge expands or folds the full session IDs of the sessions bound through that platform; the current session is marked `this session`, and each ID has a Copy button.

With no bound session (or a stale binding), the Task card shows a `/bonsai-start` hint. In a project without `.bonsai`, the panel shows a `bonsai init` hint.

## Install

Requires ZCode and the `bonsai` command on your PATH: the plugin's server runs `bonsai mcp` to read the project.

1. Open **Plugin Marketplace → Add → Add Plugin Marketplace** and add the absolute path of this directory (`extensions/zcode`).
2. In **Personal**, open the `bonsai-plugins` marketplace, select the **Bonsai** plugin (named `bonsai`), and click **Install**.
3. Open a project that has `.bonsai`, start a session, bind it with `/bonsai-start`, and open the **Bonsai** panel.

## Update

After this directory changes, refresh the `bonsai-plugins` marketplace in **Marketplace Sources**, then open the plugin in **Personal** and click **Update**.

## Development

Needs Node 20 or later, npm, and Go 1.25 or later: the launcher test builds the
`bonsai` binary to start through `server.mjs`.

```sh
npm ci
npm run build     # src/panel.html, src/panel.js, and the shared view → bonsai/panel.html
npm test          # launcher and manifest tests
```

`sh scripts/verify.sh` from the Bonsai repository root runs the same tests with the project's other checks. Rebuilding is deterministic; commit the built `bonsai/panel.html` with any source change.
