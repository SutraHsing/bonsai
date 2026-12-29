// Pure logic shared by the panel and the service: session ids, binding
// records and the platforms they name, task directories, the five-stage track,
// and the task docs' names.
// No I/O, no Node built-ins, no SDK — the panel's browser bundle, the service's
// Node bundle, and `node --test` all import this file as is. Whatever needs the
// disk is handed in: a predicate, a lookup, or the text already read.

// The lifecycle, strictly one-way in this order; finished is terminal
// (internal/task/task.go).
export const STAGES = ["planning", "coding", "reviewing", "finishing", "finished"];

// The task docs, in the order the panel lists them. Any subset may exist.
export const ARTIFACT_NAMES = ["prd.md", "design.md", "implement.md"];

// 1 to 128 letters, digits, underscores, or hyphens — a session id as Bonsai
// accepts one for a file name (internal/task/session.go, validSessionID).
const SESSION_ID = /^[A-Za-z0-9_-]{1,128}$/;

export function validSessionID(id) {
  return typeof id === "string" && SESSION_ID.test(id);
}

// The platforms a binding record's name can carry, in the fixed order the panel
// shows them; a name with no known prefix is `unknown`. Labels match
// platformLabel in cmd/bonsai/main.go, plus WorkBuddy, which writes records with
// this prefix. Codex has no binding records and is not listed.
export const PLATFORMS = [
  { id: "claude", label: "Claude Code" },
  { id: "opencode", label: "OpenCode" },
  { id: "zcode", label: "ZCode" },
  { id: "mcode", label: "MCode" },
  { id: "workbuddy", label: "WorkBuddy" },
  { id: "unknown", label: "Unknown" },
];

// The names a session's binding record may have under .bonsai/.runtime/sessions,
// in the order they are tried. An OpenChamber session is an OpenCode session, so
// opencode-<id>.json is the exact record and comes first; the rest cover a
// record written by another harness or from a plain terminal
// (internal/task/session.go, bindingNames).
export function bindingNames(id) {
  return [
    `opencode-${id}.json`,
    `${id}.json`,
    `zcode-${id}.json`,
    `claude-${id}.json`,
    `mcode-${id}.json`,
    `workbuddy-${id}.json`,
  ];
}

// Parses a binding record's file name into { platform, id }, or null when the
// name is not a record's. A known prefix followed by a valid session id wins
// over reading it as an unprefixed id; when the remainder is empty or invalid
// the whole stem is tried as an unprefixed id instead (claude-.json is the
// unknown session claude-). Whether the entry is a file at all is the caller's
// to check.
export function parseBindingFile(name) {
  if (typeof name !== "string" || !name.endsWith(".json")) {
    return null;
  }
  const stem = name.slice(0, -".json".length);
  if (stem === "") {
    return null;
  }
  for (const { id: platform } of PLATFORMS) {
    if (platform === "unknown") continue;
    const prefix = `${platform}-`;
    if (stem.startsWith(prefix)) {
      const id = stem.slice(prefix.length);
      if (validSessionID(id)) {
        return { platform, id };
      }
    }
  }
  return validSessionID(stem) ? { platform: "unknown", id: stem } : null;
}

// Whether name can be that of a task directory directly under .bonsai/tasks —
// the only name a record may hold (session.go, plainTaskDir). One path element:
// not empty, not . or .. or the archive, and no separator or NUL. A backslash
// is refused everywhere, since the name also arrives as an HTTP query value.
export function plainTaskDir(name) {
  if (typeof name !== "string" || name === "" || name === "." || name === ".." || name === "archive") {
    return false;
  }
  return !/[\\/]/.test(name) && !name.includes("\0");
}

// Parses a binding record's text into { task }, or null when it is not a record
// that names a task: not JSON, not an object, or a task that is not a string.
// Whether the name is a task directory is for plainTaskDir; whether that task
// is live is for the binding scan.
export function parseBinding(text) {
  let value;
  try {
    value = JSON.parse(text);
  } catch {
    return null;
  }
  if (value === null || typeof value !== "object" || Array.isArray(value)) {
    return null;
  }
  return typeof value.task === "string" ? { task: value.task } : null;
}

// Parses task.json's text into the fields the snapshot carries, or null when
// the file is not a task.json Bonsai could have written: not JSON, not an object,
// or a field of another type than its string. Fields may be absent or null
// (omitempty on a zero value); unknown fields are ignored — both as Go decodes
// it (internal/task/task.go). statusKnown says whether status is one of
// STAGES; the panel shows an unknown one as text, without the track.
export function parseTask(text) {
  let value;
  try {
    value = JSON.parse(text);
  } catch {
    return null;
  }
  if (value === null || typeof value !== "object" || Array.isArray(value)) {
    return null;
  }
  const task = {};
  for (const field of ["status", "title", "base", "branch", "worktree", "finishedAt"]) {
    const raw = value[field];
    if (raw !== undefined && raw !== null && typeof raw !== "string") {
      return null;
    }
    task[field] = typeof raw === "string" ? raw : "";
  }
  task.statusKnown = STAGES.includes(task.status);
  return task;
}

// Whether a parsed task is one a session may be bound to: a task at all, and
// not finished. finished is terminal, and Bonsai unbinds a session from it as
// it archives the task; a record still naming it is stale.
export function isUnfinished(task) {
  return task !== null && task.status !== "finished";
}

// The first candidate record of id that exists, as { name, text }, or null when
// none does: candidates go in bindingNames order and the first readable one is
// the record whatever it says (session.go, lookupBinding).
function firstRecord(id, readRecord) {
  for (const name of bindingNames(id)) {
    const text = readRecord(name);
    if (typeof text === "string") {
      return { name, text };
    }
  }
  return null;
}

// Decides the task a session is bound to, or null: the session id is not valid,
// no record exists, the first record is not a record, or the task it names is
// missing, broken, or finished. Anything broken reads as no binding — the
// panel has no use for the difference, and the service touches nothing.
//
// readRecord(name) returns the text of a binding record, or null when there is
// none; readTask(dir) the parsed task, or null. The candidates go in
// bindingNames order, and the first that exists is the record whatever it
// says: one that will not parse hides whatever lies behind it.
export function resolveBinding(sessionID, readRecord, readTask) {
  if (!validSessionID(sessionID)) {
    return null;
  }
  const first = firstRecord(sessionID, readRecord);
  if (first === null) {
    return null;
  }
  const record = parseBinding(first.text);
  if (record === null || !plainTaskDir(record.task)) {
    return null;
  }
  const task = readTask(record.task);
  return isUnfinished(task) ? { dir: record.task, task } : null;
}

// Collects every valid binding among the sessions directory's entry names,
// grouped by task: a Map of task directory to the platforms bound to it, each
// { platform, label, sessions: [{ id, current }] }. Platforms come in PLATFORMS
// order and sessions by id. An entry name that is not a record's is ignored;
// for each unique session id the first readable candidate record decides, and
// one that is broken, names no plain task directory, or names a missing,
// broken, or finished task drops the session without trying later candidates.
// readRecord(name) returns the record text or null; readTask(dir) the parsed
// task or null. current marks the session whose id is sessionID.
export function groupBindings(names, readRecord, readTask, sessionID) {
  const ids = new Set();
  for (const name of names) {
    const file = parseBindingFile(name);
    if (file !== null) ids.add(file.id);
  }

  const byTask = new Map();
  for (const id of ids) {
    const first = firstRecord(id, readRecord);
    if (first === null) continue;
    const record = parseBinding(first.text);
    if (record === null || !plainTaskDir(record.task)) continue;
    const task = readTask(record.task);
    if (!isUnfinished(task)) continue;
    const file = parseBindingFile(first.name);
    const platform = file === null ? "unknown" : file.platform;
    let platforms = byTask.get(record.task);
    if (platforms === undefined) {
      platforms = new Map();
      byTask.set(record.task, platforms);
    }
    let sessions = platforms.get(platform);
    if (sessions === undefined) {
      sessions = [];
      platforms.set(platform, sessions);
    }
    sessions.push(id);
  }

  const grouped = new Map();
  for (const [task, platforms] of byTask) {
    const listed = [];
    for (const { id: platform, label } of PLATFORMS) {
      const sessions = platforms.get(platform);
      if (sessions === undefined) continue;
      sessions.sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));
      listed.push({
        platform,
        label,
        sessions: sessions.map((id) => ({ id, current: id === sessionID })),
      });
    }
    grouped.set(task, listed);
  }
  return grouped;
}

// The five-stage track for a status: one { name, state } per stage in order,
// state being "passed" before it, "current" at it, "future" after it. The
// lifecycle is one-way, so what has passed is the prefix before the current
// stage; nothing is recorded about when. null for a status outside STAGES.
export function stageTrack(status) {
  const current = STAGES.indexOf(status);
  if (current < 0) {
    return null;
  }
  return STAGES.map((name, index) => ({
    name,
    state: index < current ? "passed" : index === current ? "current" : "future",
  }));
}

// Where a task doc lives, relative to the project root and slash-separated.
export function artifactPath(dir, name) {
  return `.bonsai/tasks/${dir}/${name}`;
}

// The task docs that exist, in ARTIFACT_NAMES order: exists(name) says whether
// the file is there. A task that wrote only prd.md lists only prd.md — there
// are no placeholders for the ones not written.
export function listArtifacts(dir, exists) {
  return ARTIFACT_NAMES.filter((name) => exists(name)).map((name) => ({ name, path: artifactPath(dir, name) }));
}

// The short SHA the panel shows for base: seven characters.
export function shortBase(base) {
  return typeof base === "string" ? base.slice(0, 7) : "";
}

// Whether path is already absolute in either separator style: a POSIX slash, a
// Windows drive letter, or a UNC share. An absolute worktree is used as given.
function isAbsolutePath(value) {
  return value.startsWith("/") || value.startsWith("\\\\") || /^[A-Za-z]:[\\/]/.test(value);
}

// The absolute worktree path the panel copies: an absolute worktree stays as
// it is; a relative one, recorded slash-separated by Bonsai, is resolved
// against the project root and normalized; an empty one is the project root
// itself, where the main checkout lives.
export function resolveWorktreePath(directory, worktree) {
  const root = typeof directory === "string" ? directory : "";
  const value = typeof worktree === "string" ? worktree : "";
  if (value === "") return root;
  if (isAbsolutePath(value)) return value;
  if (root === "") return value;

  const windows = /^([A-Za-z]:[\\/]|\\\\)/.test(root);
  const slash = (path) => (windows ? path.replaceAll("\\", "/") : path);
  const combined = `${slash(root)}/${slash(value)}`;
  let prefix = "";
  let rest = combined;
  if (windows) {
    const drive = /^[A-Za-z]:\//.exec(combined);
    const unc = /^\/\/([^/]+)\/([^/]+)\/?/.exec(combined);
    if (drive) {
      prefix = drive[0];
      rest = combined.slice(drive[0].length);
    } else if (unc) {
      prefix = unc[0];
      rest = combined.slice(unc[0].length);
    }
  } else if (combined.startsWith("/")) {
    prefix = "/";
    rest = combined.slice(1);
  }

  const segments = [];
  for (const segment of rest.split("/")) {
    if (segment === "" || segment === ".") continue;
    if (segment === "..") {
      if (segments.length > 0) segments.pop();
      continue;
    }
    segments.push(segment);
  }
  const separator = windows && root.includes("\\") ? "\\" : "/";
  return (prefix + segments.join("/")).replaceAll("/", separator);
}
