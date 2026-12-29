// The rail panel: the session's Bonsai task and the project's unfinished ones,
// read from the extension's service. Read-only — nothing here binds, advances,
// or writes; the buttons only expand a doc, copy its path, or retry.
//
// The host tells the panel which project and session are current, and when the
// service saw .bonsai change; each is an occasion to fetch /state again. The
// first snapshot comes on open, so the panel never shows a state it was not
// given. Titles and paths go in as text, never as markup, since they are
// whatever task.json says; task docs render as Markdown with raw HTML escaped.
import { connectHost } from "@openchamber/sdk";
import MarkdownIt from "markdown-it";
import * as state from "./state.js";

const host = connectHost();
const root = document.getElementById("root");
// Raw HTML in a task doc stays escaped text, never markup: these files are
// repository text, and the panel is read-only.
const markdown = new MarkdownIt({ html: false });

// Which project and session the panel is showing; "" when the host has none.
const context = { directory: "", sessionID: "" };
let snapshot = null; // the last /state answer
let failure = null; // why there is none: a string to show
let expandedName = null;
// The expanded platform badges, keyed by task directory and platform id joined
// by a NUL; a task directory may contain spaces, so NUL is the separator that
// cannot occur in a key's parts. Only in memory, cleared on context change.
const expandedPlatforms = new Set();
let tooltipCount = 0; // reset each render; tooltip ids only need to differ within one tree
// The open preview's content: idle (nothing open), loading, ready, reloading
// (showing the last content while reading the same doc again), or error.
// key is "<task>/<name>", the doc the content belongs to: another doc or task
// never shows it while its own content is being read.
const preview = { status: "idle", sequence: 0, key: null, content: "", note: "" };
let copied = null; // { path, label }: the Copy button that just answered, for a moment
let copiedTimer = null;
let sequence = 0; // the refresh being answered; an older answer is dropped
let inFlight = false;
let pending = false; // a refresh asked for while one was in flight

// --- theme ----------------------------------------------------------------

// The host's tokens as the page's variables; a token the host lacks keeps the
// stylesheet's default. Applied on every ready, which repeats when the theme
// changes.
const TOKENS = {
  background: "--bg",
  foreground: "--fg",
  muted: "--muted",
  border: "--border",
  hover: "--hover",
  primary: "--primary",
  primaryForeground: "--primary-fg",
  font: "--font",
  fontSize: "--font-size",
  radius: "--radius",
};

function applyTheme(theme) {
  if (!theme || typeof theme !== "object") return;
  const style = document.documentElement.style;
  for (const [token, name] of Object.entries(TOKENS)) {
    if (typeof theme.tokens?.[token] === "string" && theme.tokens[token] !== "") style.setProperty(name, theme.tokens[token]);
  }
  if (theme.mode === "light" || theme.mode === "dark") style.colorScheme = theme.mode;
}

// --- data -----------------------------------------------------------------

function query(extra = {}) {
  const params = { directory: context.directory, ...extra };
  if (context.sessionID) params.sessionID = context.sessionID;
  return params;
}

// What went wrong with a serviceRequest, in words: the host's codes each mean
// something the user can act on.
function describe(error) {
  const code = typeof error?.code === "string" ? error.code : "";
  const table = {
    NO_SERVICE: "The Bonsai service is not approved or not running. Approve it under Settings → Extensions.",
    SERVICE_FAILED: "The Bonsai service failed to start.",
    REQUEST_FAILED: "The Bonsai service did not answer.",
    RESPONSE_TOO_LARGE: "The Bonsai service answered with more than the host will pass on.",
  };
  return table[code] ?? error?.message ?? String(error);
}

// A 200's body as JSON; anything else is the failure the view shows.
function bodyOf(result) {
  if (result.status !== 200) {
    throw new Error(`The Bonsai service answered HTTP ${result.status}.`);
  }
  return JSON.parse(result.body);
}

// Fetches /state for the current context. One request at a time: another
// request meanwhile is remembered and run after. A response to a context
// that has since changed is dropped by its sequence number, and the context
// change has already asked for the refresh that replaces it.
function refresh() {
  if (!context.directory) {
    render();
    return;
  }
  if (inFlight) {
    pending = true;
    return;
  }
  const mine = ++sequence;
  inFlight = true;
  render();
  host
    .serviceRequest({ method: "GET", path: "/state", query: query() })
    .then((result) => {
      if (mine !== sequence) return;
      snapshot = bodyOf(result);
      failure = null;
      settlePlatforms();
      settlePreview();
    })
    .catch((error) => {
      if (mine !== sequence) return;
      failure = describe(error);
      snapshot = null;
    })
    .finally(() => {
      inFlight = false;
      render();
      if (pending) {
        pending = false;
        refresh();
      }
    });
}

// After a snapshot: an expanded platform stays open while the task and
// platform are still listed; one whose task or platform is gone folds. A
// failed refresh is not a snapshot and leaves the set alone.
function settlePlatforms() {
  const present = new Set();
  for (const task of snapshot?.tasks ?? []) {
    for (const group of task.platforms ?? []) present.add(platformKey(task.dir, group.platform));
  }
  for (const key of expandedPlatforms) {
    if (!present.has(key)) expandedPlatforms.delete(key);
  }
}

// After a snapshot: an open preview stays open while its doc is still listed,
// and reads its content again since the file may have changed; a doc that is
// gone closes it.
function settlePreview() {
  const artifacts = snapshot?.task?.artifacts ?? [];
  if (expandedName !== null && !artifacts.some((artifact) => artifact.name === expandedName)) {
    expandedName = null;
  }
  if (expandedName === null) {
    preview.sequence++;
    preview.key = null;
    preview.status = "idle";
    return;
  }
  const task = snapshot.task.dir;
  const name = expandedName;
  const key = `${task}/${name}`;
  const mine = ++preview.sequence;
  const reloading = preview.key === key && (preview.status === "ready" || preview.status === "reloading");
  preview.key = key;
  preview.status = reloading ? "reloading" : "loading";
  host
    .serviceRequest({ method: "GET", path: "/artifact", query: query({ task, name }) })
    .then((result) => {
      if (mine !== preview.sequence) return;
      if (result.status === 404) throw new Error("This file is no longer there.");
      if (result.status === 413) throw new Error("This file is too large to preview.");
      preview.content = bodyOf(result).content;
      preview.status = "ready";
    })
    .catch((error) => {
      if (mine !== preview.sequence) return;
      preview.status = "error";
      preview.note = describe(error);
    })
    .finally(() => {
      if (mine === preview.sequence) render();
    });
}

// The host's current project and session; a change starts over — a new
// snapshot, no preview — and onReady, onDirectory, and onSession each replay
// the current values, so only a real change counts.
function setContext(directory, sessionID) {
  const next = {
    directory: typeof directory === "string" ? directory : context.directory,
    sessionID: typeof sessionID === "string" ? sessionID : context.sessionID,
  };
  if (next.directory === context.directory && next.sessionID === context.sessionID) return;
  Object.assign(context, next);
  sequence++; // an answer on its way belongs to the old context
  snapshot = null;
  failure = null;
  expandedName = null;
  expandedPlatforms.clear();
  settlePreview();
  if (inFlight) pending = true;
  else refresh();
}

function toggle(name) {
  expandedName = expandedName === name ? null : name;
  settlePreview();
  render();
}

const platformKey = (dir, platform) => `${dir}\0${platform}`;

function togglePlatform(dir, platform) {
  const key = platformKey(dir, platform);
  if (expandedPlatforms.has(key)) expandedPlatforms.delete(key);
  else expandedPlatforms.add(key);
  render();
}

// Copies a path in the host and says so on the button that asked, briefly.
function copy(path) {
  const show = (label) => {
    copied = { path, label };
    clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      copied = null;
      render();
    }, 1500);
    render();
  };
  host.writeClipboard(path).then(
    () => show("Copied"),
    () => show("Copy failed"),
  );
}

// --- view -----------------------------------------------------------------

// An element with properties and children; text is text, and on* properties
// are listeners.
function h(tag, properties, ...children) {
  const element = document.createElement(tag);
  for (const [key, value] of Object.entries(properties ?? {})) {
    if (value === null || value === undefined || value === false) continue;
    if (key === "class") element.className = value;
    else if (key.startsWith("on") && typeof value === "function") element.addEventListener(key.slice(2).toLowerCase(), value);
    else if (value === true) element.setAttribute(key, "");
    else element.setAttribute(key, String(value));
  }
  for (const child of children.flat(Infinity)) {
    if (child === null || child === undefined || child === false) continue;
    element.append(child instanceof Node ? child : document.createTextNode(String(child)));
  }
  return element;
}

const MARKS = { passed: "✓", current: "●", future: "○" };

// The five phases in a row: a tick for each one passed, a filled mark on the
// current one, hollow marks on the ones to come.
function track(status) {
  const stages = state.stageTrack(status);
  if (stages === null) return null;
  return h(
    "ol",
    { class: "track", "aria-label": "Task phases" },
    stages.map((stage) =>
      h(
        "li",
        { class: stage.state, "aria-current": stage.state === "current" ? "step" : null, title: stage.state === "current" ? "Current phase" : undefined },
        h("span", { class: "mark" }, MARKS[stage.state]),
        h("span", { class: "stage" }, stage.name),
      ),
    ),
  );
}

function location(task, directory) {
  const worktreePath = state.resolveWorktreePath(directory, task.worktree);
  const worktreeCopied = copied?.path === worktreePath;
  return h(
    "dl",
    null,
    h("dt", null, "branch"),
    h("dd", null, task.branch || "—"),
    h("dt", null, "worktree"),
    h(
      "dd",
      { title: task.worktree ? undefined : "The code is in the main checkout" },
      h(
        "div",
        { class: "worktree-row" },
        h("span", { class: "value" }, task.worktree || "main checkout"),
        h(
          "button",
          {
            class: worktreeCopied ? "small copied" : "small",
            type: "button",
            onClick: () => copy(worktreePath),
          },
          worktreeCopied ? copied.label : "Copy",
        ),
      ),
    ),
    h("dt", null, "base"),
    h("dd", { title: task.base || undefined }, task.base ? state.shortBase(task.base) : "—"),
  );
}

function artifactItem(artifact) {
  const open = expandedName === artifact.name;
  const item = h(
    "li",
    null,
    h(
      "div",
      { class: "artifact-meta" },
      h(
        "div",
        { class: "artifact-head" },
        h(
          "button",
          { class: "toggle", type: "button", "aria-expanded": open ? "true" : "false", onClick: () => toggle(artifact.name) },
          h("span", { class: "caret" }, open ? "▾" : "▸"),
          artifact.name,
        ),
      ),
      h(
        "div",
        { class: "artifact-path" },
        h("span", { class: "path" }, artifact.path),
        h(
          "button",
          { class: copied?.path === artifact.path ? "small copied" : "small", type: "button", onClick: () => copy(artifact.path) },
          copied?.path === artifact.path ? copied.label : "Copy",
        ),
      ),
    ),
  );
  if (open) {
    if (preview.status === "ready" || preview.status === "reloading") item.appendChild(markdownPreview(preview.content));
    else item.appendChild(h("p", { class: "note" }, preview.status === "loading" ? "Loading…" : preview.status === "error" ? preview.note : ""));
  }
  return item;
}

// A task doc rendered as Markdown; markdown-it escapes raw HTML and leaves
// unsafe link schemes as text before anything reaches the DOM.
function markdownPreview(content) {
  const element = document.createElement("div");
  element.className = "markdown";
  element.innerHTML = markdown.render(content);
  return element;
}

function taskView(task, directory) {
  return h(
    "section",
    null,
    h("div", { class: "dir" }, task.dir, h("span", { class: task.statusKnown ? "badge" : "badge unknown" }, task.status || "unknown")),
    h("p", { class: "title" }, task.title || task.dir),
    task.statusKnown ? track(task.status) : null,
    h("h2", null, "Location"),
    location(task, directory),
    h("h2", null, "Task docs"),
    task.artifacts.length > 0
      ? h("ul", { class: "artifacts" }, task.artifacts.map(artifactItem))
      : h("p", { class: "note" }, "No task docs yet."),
  );
}

// The platform badges of one task, in the order the service gives them. Each
// badge is a button with a hover/focus tooltip holding the full session ids;
// its clicked state is read from expandedPlatforms by the caller.
function platformsView(task) {
  const groups = task.platforms ?? [];
  if (groups.length === 0) return null;
  return h(
    "span",
    { class: "platforms" },
    groups.map((group) => {
      const open = expandedPlatforms.has(platformKey(task.dir, group.platform));
      const tooltipId = `platform-tip-${++tooltipCount}`;
      const count = group.sessions.length;
      return h(
        "span",
        { class: "platform-wrap" },
        h(
          "button",
          {
            class: "platform",
            type: "button",
            "aria-expanded": open ? "true" : "false",
            "aria-describedby": tooltipId,
            onClick: () => togglePlatform(task.dir, group.platform),
          },
          count > 1 ? `${group.label} ×${count}` : group.label,
        ),
        h(
          "span",
          { class: "tooltip", role: "tooltip", id: tooltipId },
          group.sessions.map((session) => session.id).join("\n"),
        ),
      );
    }),
  );
}

// One expanded platform's session ids under a task, with a Copy button per id
// and the current panel session marked.
function sessionGroup(group) {
  return h(
    "div",
    { class: "session-group" },
    h("span", { class: "session-platform" }, group.label),
    h(
      "ul",
      { class: "sessions", "aria-label": `${group.label} sessions` },
      group.sessions.map((session) =>
        h(
          "li",
          { class: "session" },
          h("code", { class: "session-id" }, session.id),
          session.current ? h("span", { class: "session-current" }, "this session") : null,
          h(
            "button",
            { class: copied?.path === session.id ? "small copied" : "small", type: "button", onClick: () => copy(session.id) },
            copied?.path === session.id ? copied.label : "Copy",
          ),
        ),
      ),
    ),
  );
}

function tasksView(tasks) {
  return h(
    "section",
    null,
    h("h2", null, "Unfinished tasks"),
    tasks.length > 0
      ? h(
          "ul",
          { class: "tasks" },
          tasks.map((task) => {
            const expanded = (task.platforms ?? []).filter((group) =>
              expandedPlatforms.has(platformKey(task.dir, group.platform)),
            );
            return h(
              "li",
              { class: task.bound ? "bound" : null },
              h(
                "div",
                { class: "task-head" },
                h("span", { class: "dir" }, task.dir),
                h("span", { class: "status" }, task.status || "—"),
                platformsView(task),
              ),
              h("span", { class: "title" }, task.title || ""),
              expanded.map(sessionGroup),
            );
          }),
        )
      : h("p", { class: "note" }, "No unfinished tasks."),
  );
}

function view() {
  if (!context.directory) {
    return h("p", { class: "note" }, "Open a project to see its Bonsai tasks.");
  }
  if (failure !== null) {
    return h(
      "div",
      { class: "error" },
      h("p", null, "Could not read the Bonsai task."),
      h("p", { class: "note" }, failure),
      h("button", { class: "small", type: "button", onClick: refresh }, "Retry"),
    );
  }
  if (snapshot === null) {
    return h("p", { class: "note" }, "Loading…");
  }
  if (!snapshot.project) {
    return h("section", null, h("p", { class: "note" }, "Not a Bonsai project. Run ", h("code", null, "bonsai init"), " here to track tasks."));
  }
  return h(
    "section",
    null,
    snapshot.task ? taskView(snapshot.task, snapshot.directory) : unboundView(),
    tasksView(snapshot.tasks),
  );
}

function unboundView() {
  return h(
    "section",
    null,
    h("p", { class: "note" }, "No task is bound to this session. Run ", h("code", null, "/bonsai-start"), " to bind one."),
  );
}

function render() {
  tooltipCount = 0;
  root.replaceChildren(view());
}

// --- wiring ---------------------------------------------------------------

host.onReady((ready) => {
  applyTheme(ready.theme);
  setContext(ready.directory ?? "", ready.session?.id ?? "");
});
host.onDirectory((directory) => setContext(directory ?? ""));
host.onSession((session) => setContext(undefined, session?.id ?? ""));
host.onServiceEvent((event) => {
  if (event.topic === "bonsai/changed" && event.data?.directory === context.directory) refresh();
});

// Markdown links never navigate the frame; only http(s) URLs are handed to
// the host to open.
root.addEventListener("click", (event) => {
  const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
  if (link === null) return;
  event.preventDefault();
  let url;
  try {
    url = new URL(link.getAttribute("href"));
  } catch {
    return;
  }
  if (url.protocol === "http:" || url.protocol === "https:") {
    host.openUrl(url.href).catch(() => {});
  }
});

render();
