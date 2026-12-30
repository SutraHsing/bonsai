# Bonsai for OpenChamber

A read-only rail panel for OpenChamber that keeps the current session's Bonsai
task in view: its phase, where its code lives, its task docs, and the project's
other unfinished tasks. It updates as `task.json`, task docs, and session
records change, and never binds, advances, archives, or writes.

## What the panel shows

Four cards, in order:

- **Task** — the bound task's directory and `status` badge, its title, and a
  track of the five phases, each shown with a mark and its name, in the order
  planning, coding, reviewing, finishing, finished: `✓` for a phase passed,
  `●` for the current one (shown emphasized), and `○` for the ones ahead, so a
  task in reviewing reads `✓ planning ✓ coding ● reviewing ○ finishing ○
  finished`; the track wraps when the panel is narrow. The current phase's
  skill follows its name (for example `● reviewing · bonsai-review`). A status
  outside that sequence is shown as text, without the track.
- **Location** — `branch`, `worktree` (shown as `main checkout` when empty; its
  Copy button copies the resolved absolute path), and `base` as a short SHA —
  empty until the task enters `coding`.
- **Task docs** — the task docs that exist, in the order `prd.md`,
  `design.md`, `implement.md`, each with its project-relative path and a Copy
  button below the name; click a name to expand a rendered Markdown preview in
  the panel (raw HTML stays text, and only http(s) links open through the
  host).
- **Unfinished tasks** — every unfinished task in the project, with the bound
  one highlighted. After the task name and status are platform badges for the
  coding agents bound to it, in the fixed order Claude Code, OpenCode, ZCode,
  MCode, WorkBuddy, and Unknown; a record without a platform prefix shows
  Unknown, and a platform with more than one bound session shows its count (for
  example `ZCode ×2`).

Hovering or focusing a platform badge shows the full session ID of every
session bound through that platform, one per line; clicking the badge expands
or folds those IDs under the task. Each ID has a Copy button, and the current
session is marked `this session`. Expanded lists stay open across automatic
refreshes while their platform remains, close when the project or session
changes, and start collapsed after the panel page reloads.

With no bound session (or a stale binding), the Task card shows a
`/bonsai-start` hint. In a project without `.bonsai`, the panel shows a
`bonsai init` hint.

## Install

Requires OpenChamber Desktop 2.7.3 or later and the `bonsai` command on your
PATH: the extension's service runs `bonsai mcp` to read the project. The built
files are committed, so no build is needed.

1. Open **Settings → Extensions** and add the absolute path of this directory.
2. Approve the local service when asked; the approval names `bonsai`, the one
   program the service runs.
3. Open a project that has `.bonsai`, start a session, bind it with
   `/bonsai-start`, and open the **Bonsai** panel in the right rail.

A folder install runs in place and gets no update notices; reload the panel
after rebuilding. An installation that predates the `bonsai` program in the
manifest asks for the approval once more, because the approval's list changed.

## Development

Needs Node 20 or later, npm, and Go 1.25 or later: the tests build the `bonsai`
binary to run the service against it.

```sh
npm ci
npm run build     # src/panel.js → panel/main.js, src/service.js → service/main.js, shared view → panel/main.css
npm test          # service and manifest tests
```

`sh scripts/verify.sh` from the Bonsai repository root runs the same tests with
the project's other checks. Rebuilding is deterministic; commit the outputs
with any source change:

```sh
rm -f panel/main.js panel/main.css service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js panel/main.css service/main.js
```

## Permissions

The page asks for no capability of its own — no `files`, `sessions`, or
`filesystem` grant. Approving the extension approves its local service, which
runs with your user's access: it starts `bonsai mcp` to read files under the
project's `.bonsai` and listens on `127.0.0.1` for the host. The manifest lists
`bonsai` under the service's `permissions.exec`, so the approval dialog names
it.
