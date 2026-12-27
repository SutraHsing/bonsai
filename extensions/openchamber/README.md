# Bonsai for OpenChamber

An OpenChamber extension: a rail panel that shows the Bonsai task the current
session is bound to — its phase, where its code lives, its task docs — and the
project's other unfinished tasks, kept current as `task.json`, the task docs,
and the session records change. It is read-only: nothing here binds, advances,
archives, or writes.

## What the panel shows

- The bound task: directory, title, current `status`, and the five-phase track
  `planning → coding → reviewing → finishing → finished` (a status outside that
  sequence is shown as text, without the track).
- Location: `branch`, `worktree` (`main checkout` when empty), and `base` as a
  short SHA — empty until the task enters `coding`.
- The task docs that exist, in the order `prd.md`, `design.md`, `implement.md`,
  each with its project-relative path and a Copy button; click a name to read
  the file in the panel, as text.
- Every unfinished task in the project, with the bound one highlighted.
- With no bound session (or a stale binding): a `/bonsai-start` hint. In a
  project without `.bonsai`: a `bonsai init` hint.

## How it works

Two built pieces, both produced from `src/` by `npm run build`:

- `panel/main.js` — the script of the panel page (`panel/index.html`) that the
  host shows in the rail. It asks the host which project and session are
  current and shows the state. The page is a sandboxed frame: it cannot read
  the disk.
- `service/main.js` — a small Node process the host starts and keeps running
  (`service.keepRunning: true`). It answers the panel's requests over loopback
  — `/state` and `/artifact` — by reading `.bonsai/tasks/*/task.json` and
  `.bonsai/.runtime/sessions/*`, and it watches `.bonsai` so that a change
  reaches the open panel without a reload. It never writes, and it never runs
  the `bonsai` CLI.

The panel never receives the service's token; the host proxies each request.

## Install (local development)

1. Build once (see below); the built files are committed, so a fresh clone
   needs no build to install.
2. In OpenChamber Desktop (2.7.3 or later), open **Settings → Extensions**,
   add the absolute path of this directory (`extensions/openchamber` in the
   Bonsai repository), and approve the local service when asked.
3. Open a project that has `.bonsai`, start a session, bind it with
   `/bonsai-start`, and open the **Bonsai** panel in the right rail.

A folder install runs in place and gets no update notices; reload the panel
after rebuilding.

## Build

Needs Node 20 or later and npm.

```sh
npm ci
npm run build     # src/panel.js → panel/main.js, src/service.js → service/main.js
```

esbuild bundles the `@openchamber/sdk` (pinned to the host version the
manifest declares) into both outputs; nothing is minified, and the same sources
build the same bytes. Commit both outputs with any source change — OpenChamber
installs the files as they are and compiles nothing. To check a rebuild is
clean:

```sh
rm -f panel/main.js service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js service/main.js
```

## Test

The tests need only Node and the committed `service/main.js`:

```sh
node --test test/state.test.mjs test/service.test.mjs test/manifest.test.mjs
```

From the repository root, `sh scripts/verify.sh` runs them with the rest of the
project's checks. `service.test.mjs` starts the built service with a temporary
port, token, and a fake host, against a temporary project.

## Permissions

The manifest declares one panel and one host service, and asks for no
capability of its own — no `files`, `sessions`, or `filesystem` grant for the
page. Approving the extension approves the service, which is a process with
your user's access: this one only reads files under the project's `.bonsai`
and listens on `127.0.0.1` for the host.
