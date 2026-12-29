# Bonsai for OpenChamber

A read-only rail panel for OpenChamber that keeps the current session's Bonsai
task in view: its phase, where its code lives, its task docs, and the project's
other unfinished tasks. It updates as `task.json`, task docs, and session
records change, and never binds, advances, archives, or writes.

## What the panel shows

- The bound task: directory, title, current `status`, and the five-phase track
  `planning → coding → reviewing → finishing → finished` (a status outside that
  sequence is shown as text).
- Location: `branch`, `worktree` (shown as `main checkout` when empty; its Copy
  button copies the resolved absolute path), and `base` as a short SHA — empty
  until the task enters `coding`.
- The task docs that exist, in the order `prd.md`, `design.md`, `implement.md`,
  each with its project-relative path and a Copy button below the name; click a
  name to expand a rendered Markdown preview in the panel (raw HTML stays text,
  and only http(s) links open through the host).
- Every unfinished task in the project, with the bound one highlighted. After
  the task name and status are platform badges for the coding agents bound to
  it, in the fixed order Claude Code, OpenCode, ZCode, MCode, WorkBuddy, and
  Unknown; a record without a platform prefix shows Unknown, and a platform
  with more than one bound session shows its count (for example `ZCode ×2`).
- Hovering or focusing a platform badge shows the full session ID of every
  session bound through that platform, one per line; clicking the badge expands
  or folds those IDs under the task. Each ID has a Copy button, and the current
  session is marked `this session`. Expanded lists stay open across automatic
  refreshes while their platform remains, close when the project or session
  changes, and start collapsed after the panel page reloads.
- With no bound session (or a stale binding): a `/bonsai-start` hint. In a
  project without `.bonsai`: a `bonsai init` hint.

## Install

Requires OpenChamber Desktop 2.7.3 or later. The built files are committed, so
no build is needed.

1. Open **Settings → Extensions** and add the absolute path of this directory.
2. Approve the local service when asked.
3. Open a project that has `.bonsai`, start a session, bind it with
   `/bonsai-start`, and open the **Bonsai** panel in the right rail.

A folder install runs in place and gets no update notices; reload the panel
after rebuilding.

## Development

Needs Node 20 or later and npm.

```sh
npm ci
npm run build     # src/panel.js → panel/main.js, src/service.js → service/main.js
npm test          # state, service, and manifest tests
```

`sh scripts/verify.sh` from the Bonsai repository root runs the same tests with
the project's other checks. Rebuilding is deterministic; commit both outputs
with any source change:

```sh
rm -f panel/main.js service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js service/main.js
```

## Permissions

The page asks for no capability of its own — no `files`, `sessions`, or
`filesystem` grant. Approving the extension approves its local service, which
runs with your user's access: it only reads files under the project's `.bonsai`
and listens on `127.0.0.1` for the host.
