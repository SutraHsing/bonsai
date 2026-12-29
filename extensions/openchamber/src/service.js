// The extension's local service: a loopback HTTP server that reads a project's
// .bonsai directory for the panel and watches it, so the panel hears of a
// change without asking. Read-only throughout — it never writes, moves, or
// deletes a file, unlike Bonsai's own lookup, which prunes a stale record.
//
// OpenChamber starts this process with OPENCHAMBER_SERVICE_PORT,
// OPENCHAMBER_SERVICE_TOKEN, and OPENCHAMBER_HOST_CALLBACK_URL in the
// environment, polls /health, and proxies the panel's serviceRequest calls to
// it, Bearer token attached. The file layout is Bonsai's (internal/task).
import { timingSafeEqual } from "node:crypto";
import { readFileSync, readdirSync, statSync, watch } from "node:fs";
import { createServer } from "node:http";
import path from "node:path";
import { createServiceHost } from "@openchamber/sdk";
import * as state from "./state.js";

// The topic the panel is told to refresh on; data names the project.
const TOPIC = "bonsai/changed";
// An artifact is previewed, not served: past this many UTF-16 units it is
// refused rather than shipped whole to the panel.
const MAX_ARTIFACT_LENGTH = 2_000_000;
// Projects watched at once; past it, the one asked about longest ago is dropped.
const MAX_DIRECTORIES = 32;
// Events this close together, for one project, are one emit.
const DEBOUNCE_MS = 75;

// --- reading .bonsai ------------------------------------------------------

// A file's text, or null when there is none to read — missing, a directory,
// unreadable. To this reader they are all "nothing here", and no request fails
// for one: a binding or task that cannot be read is no binding or no task.
// The files are small and local, so the reads are synchronous: one /state is
// one consistent pass over the disk, with no interleaving to reason about.
function readText(file) {
  try {
    return readFileSync(file, "utf8");
  } catch {
    return null;
  }
}

function stat(file) {
  try {
    return statSync(file);
  } catch {
    return null;
  }
}

const isDirectory = (file) => stat(file)?.isDirectory() === true;
const isFile = (file) => stat(file)?.isFile() === true;

// Byte order, as os.ReadDir sorts — not locale order, which would list the
// tasks differently on every machine.
const byName = (a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b));

// The unfinished tasks directly under tasks/, by directory name in byte order,
// skipping the archive and anything that is not a directory as Bonsai's own
// list does (internal/task/store.go, List). parsed maps every readable task
// directory to its parsed task, for the binding scan. Unlike List, a broken
// task.json is skipped here rather than failing the whole list, and a missing
// tasks directory reads as no tasks.
function listTasks(tasksDir) {
  let entries;
  try {
    entries = readdirSync(tasksDir, { withFileTypes: true });
  } catch {
    return { tasks: [], parsed: new Map() };
  }
  const dirs = entries
    .filter((entry) => entry.isDirectory() && entry.name !== "archive")
    .map((entry) => entry.name)
    .sort(byName);
  const tasks = [];
  const parsed = new Map();
  for (const dir of dirs) {
    const task = state.parseTask(readText(path.join(tasksDir, dir, "task.json")));
    if (task !== null) parsed.set(dir, task);
    if (state.isUnfinished(task)) {
      tasks.push({ dir, task });
    }
  }
  return { tasks, parsed };
}

// The names of the regular files in the sessions directory; a missing or
// unreadable directory has none. A directory that merely looks like a record
// (foo.json) is not one, so only entries that are files are offered.
function listRecordFiles(sessionsDir) {
  try {
    return readdirSync(sessionsDir, { withFileTypes: true })
      .filter((entry) => entry.isFile())
      .map((entry) => entry.name);
  } catch {
    return [];
  }
}

// The /state snapshot, computed from the disk as it is now — nothing is kept
// between calls. Every field is always there, so the panel never probes.
function readState(directory, sessionID) {
  const bonsai = path.join(directory, ".bonsai");
  const snapshot = { directory, sessionID, project: isDirectory(bonsai), binding: null, task: null, tasks: [] };
  if (!snapshot.project) {
    return snapshot;
  }
  const sessions = path.join(bonsai, ".runtime", "sessions");
  const tasksDir = path.join(bonsai, "tasks");
  const binding = state.resolveBinding(
    sessionID,
    (name) => readText(path.join(sessions, name)),
    (dir) => state.parseTask(readText(path.join(tasksDir, dir, "task.json"))),
  );
  const { tasks: listed, parsed } = listTasks(tasksDir);
  const bindings = state.groupBindings(
    listRecordFiles(sessions),
    (name) => readText(path.join(sessions, name)),
    (dir) => parsed.get(dir) ?? null,
    sessionID,
  );
  const boundDir = binding?.dir ?? null;
  const tasks = listed.map(({ dir, task }) => ({
    dir,
    title: task.title,
    status: task.status,
    bound: dir === boundDir,
    platforms: bindings.get(dir) ?? [],
  }));
  if (binding === null) {
    return { ...snapshot, tasks };
  }
  const { dir, task } = binding;
  return {
    ...snapshot,
    binding: { task: dir },
    task: {
      dir,
      title: task.title,
      status: task.status,
      base: task.base,
      branch: task.branch,
      worktree: task.worktree,
      finishedAt: task.finishedAt,
      statusKnown: task.statusKnown,
      artifacts: state.listArtifacts(dir, (name) => isFile(path.join(tasksDir, dir, name))),
    },
    tasks,
  };
}

// One task doc as /artifact returns it. The path is assembled from parts that
// were validated — an absolute directory, a plain task directory name, one of
// the three names — so nothing here can be steered outside .bonsai/tasks.
function readArtifact(directory, task, name) {
  const file = path.join(directory, ".bonsai", "tasks", task, name);
  const info = stat(file);
  if (info === null || !info.isFile()) {
    return { status: 404, body: { error: "not-found" } };
  }
  // A UTF-16 unit is at most three UTF-8 bytes — a three-byte sequence is one
  // unit, a four-byte one two — so past three times the ceiling in bytes the
  // text is over it whatever it holds, and need not be read to be refused.
  // Under that it depends on the content: one byte a unit for ASCII, three
  // for CJK, and the text is read and counted.
  if (info.size > MAX_ARTIFACT_LENGTH * 3) {
    return { status: 413, body: { error: "file-too-large" } };
  }
  const content = readText(file);
  if (content === null) {
    return { status: 404, body: { error: "not-found" } };
  }
  if (content.length > MAX_ARTIFACT_LENGTH) {
    return { status: 413, body: { error: "file-too-large" } };
  }
  return { status: 200, body: { name, path: state.artifactPath(task, name), content } };
}

// --- watching .bonsai -----------------------------------------------------

// Where recursive fs.watch is unavailable, the directories that together see
// what a recursive watcher would: .bonsai for .runtime appearing, .runtime
// and sessions for a record, tasks for a task directory, and each task
// directory for its files.
function fallbackDirs(bonsai) {
  const runtime = path.join(bonsai, ".runtime");
  const tasks = path.join(bonsai, "tasks");
  const dirs = [bonsai, runtime, path.join(runtime, "sessions"), tasks];
  try {
    for (const entry of readdirSync(tasks, { withFileTypes: true })) {
      if (entry.isDirectory() && entry.name !== "archive") {
        dirs.push(path.join(tasks, entry.name));
      }
    }
  } catch {
    // No tasks directory: nothing more to watch.
  }
  return dirs;
}

// One watcher per project directory that asks for /state: the directory
// itself, for .bonsai appearing or going, and .bonsai once it is there. The
// inner watch is one recursive fs.watch — task.json rewrites, task docs coming
// and going, new task directories, new records — or, where the platform has
// none, one watcher per directory under .bonsai, rebuilt after every event so
// a directory created since joins in. Both end in the same debounced emit.
//
// emit(directory) is the service host's panels.emit; it may reject when
// OpenChamber is gone, and that is swallowed here — a panel that cannot be
// told still gets the truth from its next /state.
function createWatchers(emit) {
  const projects = new Map();
  const timers = new Map();
  let clock = 0; // last-used stamp, monotonic: which project to drop when full

  // Stops the project's inner watchers and marks it unwatched, so that the
  // align that follows on every teardown sets them up again — a project left
  // marked watched would have align return early, and hear nothing more.
  const closeInner = (project) => {
    for (const watcher of project.inner) watcher.close();
    project.inner = [];
    project.watching = false;
  };

  const forget = (directory) => {
    clearTimeout(timers.get(directory));
    timers.delete(directory);
    const project = projects.get(directory);
    if (project === undefined) return;
    project.root?.close();
    closeInner(project);
    projects.delete(directory);
  };

  // changed is the one way out: events within DEBOUNCE_MS of each other, for
  // one project, become a single emit.
  const changed = (directory) => {
    clearTimeout(timers.get(directory));
    timers.set(
      directory,
      setTimeout(() => {
        timers.delete(directory);
        emit(directory).catch(() => {});
      }, DEBOUNCE_MS),
    );
  };

  // One fs.watch on target, or the error the platform threw. An error later on
  // is the watcher's own: it is retired and the project is set up again.
  // directory is the project the watcher belongs to; target what it watches.
  const start = (directory, target, options, onEvent) => {
    let watcher;
    try {
      watcher = watch(target, options, onEvent);
    } catch (error) {
      return { watcher: null, error };
    }
    watcher.on("error", () => retire(directory, watcher));
    return { watcher, error: null };
  };

  // A watcher that errored is retired. The inner watchers are one set — one
  // recursive watch, or the fallback's directories rebuilt together — so the
  // rest go with it, and align starts the set again; a root that failed is
  // simply started again.
  function retire(directory, watcher) {
    const project = projects.get(directory);
    if (project === undefined) return;
    if (project.root === watcher) project.root = null;
    else closeInner(project);
    watcher.close();
    align(directory);
    changed(directory);
  }

  // A change directly in the project is about .bonsai only when .bonsai came,
  // went, or was replaced: every other file there is edited all day, and none
  // of it is ours. The name alone does not decide — FSEvents can report a
  // burst as the watched directory itself — so .bonsai's presence is checked
  // against the watchers it should have. A mismatch, or .bonsai's own name
  // (it may have been replaced, which leaves a watcher on nothing), sets the
  // inner watchers up again, and the panel hears of it.
  function onRoot(directory, filename) {
    const project = projects.get(directory);
    if (project === undefined) return;
    const present = isDirectory(path.join(directory, ".bonsai"));
    if (filename !== ".bonsai" && present === project.watching) return;
    if (filename === ".bonsai") closeInner(project);
    align(directory);
    changed(directory);
  }

  // A change under .bonsai is a change to tell of. It may also be .bonsai
  // itself going: a watcher whose directory was removed can report that as a
  // change and then fall silent, so before emitting, .bonsai is checked, and
  // the inner watchers set up again — to nothing, if it is gone. The fallback
  // watchers are set up again on every event, for a directory created since.
  function onInner(directory, rescan) {
    const project = projects.get(directory);
    if (project !== undefined && (rescan || !isDirectory(path.join(directory, ".bonsai")))) {
      closeInner(project);
      align(directory);
    }
    changed(directory);
  }

  // Makes the project's watchers match the disk: started when .bonsai is
  // there, stopped when it is not, and a watcher that failed before is tried
  // again. Called on every /state, so a project nothing is watching yet — a
  // directory that did not exist, a .bonsai not yet initialised — is picked up
  // the next time the panel asks.
  function align(directory) {
    let project = projects.get(directory);
    if (project === undefined) {
      project = { root: null, inner: [], watching: false, recursive: true, used: 0 };
      projects.set(directory, project);
    }
    project.used = ++clock;
    if (projects.size > MAX_DIRECTORIES) {
      let oldest = null;
      for (const [other, candidate] of projects) {
        if (other !== directory && (oldest === null || candidate.used < oldest[1].used)) {
          oldest = [other, candidate];
        }
      }
      if (oldest !== null) forget(oldest[0]);
    }

    if (project.root === null) {
      project.root = start(directory, directory, { recursive: false }, (_event, filename) => onRoot(directory, filename)).watcher;
    }
    const bonsai = path.join(directory, ".bonsai");
    if (!isDirectory(bonsai)) {
      closeInner(project);
      return;
    }
    if (project.watching) return;
    if (project.recursive) {
      const recursive = start(directory, bonsai, { recursive: true }, () => onInner(directory, false));
      if (recursive.watcher !== null) {
        project.inner.push(recursive.watcher);
        project.watching = true;
        return;
      }
      if (recursive.error?.code !== "ERR_FEATURE_UNAVAILABLE_ON_PLATFORM") return; // some other failure; the next align tries again
      project.recursive = false;
    }
    for (const dir of fallbackDirs(bonsai)) {
      const watcher = start(directory, dir, { recursive: false }, () => onInner(directory, true)).watcher;
      if (watcher !== null) project.inner.push(watcher);
    }
    project.watching = project.inner.length > 0;
  }

  return { align };
}

// --- HTTP -----------------------------------------------------------------

function send(res, status, body) {
  res.writeHead(status, { "content-type": "application/json; charset=utf-8", "cache-control": "no-store" });
  res.end(JSON.stringify(body));
}

// Every request carries the token, /health included; the comparison does not
// shorten on the first differing byte.
function authorized(req, token) {
  const header = req.headers.authorization;
  if (typeof header !== "string") return false;
  const given = Buffer.from(header);
  const expected = Buffer.from(`Bearer ${token}`);
  return given.length === expected.length && timingSafeEqual(given, expected);
}

function parseURL(raw) {
  try {
    return new URL(raw, "http://127.0.0.1");
  } catch {
    return null;
  }
}

function createServiceServer(watchers, token) {
  return createServer((req, res) => {
    try {
      if (!authorized(req, token)) return send(res, 401, { error: "unauthorized" });
      const url = parseURL(req.url);
      if (req.method !== "GET" || url === null) return send(res, 404, { error: "not-found" });
      const param = (name) => url.searchParams.get(name);
      switch (url.pathname) {
        case "/health":
          return send(res, 200, { ok: true });
        case "/state": {
          const directory = param("directory");
          if (directory === null || !path.isAbsolute(directory)) return send(res, 400, { error: "bad-directory" });
          watchers.align(directory); // before reading, so a change during the read is still an event
          return send(res, 200, readState(directory, param("sessionID") ?? ""));
        }
        case "/artifact": {
          const directory = param("directory");
          const task = param("task");
          const name = param("name");
          if (
            directory === null ||
            !path.isAbsolute(directory) ||
            task === null ||
            !state.plainTaskDir(task) ||
            name === null ||
            !state.ARTIFACT_NAMES.includes(name)
          ) {
            return send(res, 400, { error: "bad-request" });
          }
          const { status, body } = readArtifact(directory, task, name);
          return send(res, status, body);
        }
        default:
          return send(res, 404, { error: "not-found" });
      }
    } catch {
      // The request failed on our side; say so if the response has not begun,
      // and otherwise let it end — the panel shows either as an error.
      if (res.headersSent) return res.end();
      try {
        send(res, 500, { error: "internal" });
      } catch {
        // The connection is gone; nothing left to answer.
      }
    }
  });
}

// --- start ----------------------------------------------------------------

const env = process.env;
const port = Number(env.OPENCHAMBER_SERVICE_PORT);
const token = env.OPENCHAMBER_SERVICE_TOKEN;
if (!Number.isInteger(port) || port < 1 || port > 65535 || !token) {
  console.error("bonsai-openchamber service: needs OPENCHAMBER_SERVICE_PORT and OPENCHAMBER_SERVICE_TOKEN; OpenChamber starts this process.");
  process.exit(2);
}

const host = createServiceHost({ env });
const watchers = createWatchers((directory) => host.emit(TOPIC, { directory }));
const server = createServiceServer(watchers, token);
server.on("error", (error) => {
  console.error(`bonsai-openchamber service: ${error.message}`);
  process.exit(1);
});
server.listen(port, "127.0.0.1", () => {
  console.log(`bonsai-openchamber service listening on 127.0.0.1:${port}`);
});
