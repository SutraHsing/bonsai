import assert from "node:assert/strict";
import test from "node:test";
import { cards, h } from "../src/view.js";

// The element tree, without a DOM: the shared view's cases, asserted on the
// plain objects h and cards build. The hosts turn the same objects into DOM
// with dom.js.

// --- tree helpers ---------------------------------------------------------

const all = (node, out = []) => {
  out.push(node);
  for (const child of node.children ?? []) {
    if (child !== null && typeof child === "object") all(child, out);
  }
  return out;
};
const byTag = (node, tag) => all(node).filter((n) => n.tag === tag);
const withClass = (node, cls) =>
  all(node).filter((n) => typeof n.props?.class === "string" && n.props.class.split(/\s+/).includes(cls));
const text = (node) =>
  (node.children ?? []).map((c) => (typeof c === "string" ? c : typeof c === "object" && c !== null ? text(c) : "")).join("");

const cardTitles = (snapshot, ui) =>
  cards(snapshot, ui).map((card) => byTag(card, "h2").map((t) => text(t)).join(""));

// --- fixtures -------------------------------------------------------------

const baseTask = {
  dir: "12-28-demo",
  title: "Demo task",
  status: "reviewing",
  statusKnown: true,
  skill: "bonsai-review",
  stages: [
    { name: "planning", state: "passed" },
    { name: "coding", state: "passed" },
    { name: "reviewing", state: "current" },
    { name: "finishing", state: "future" },
    { name: "finished", state: "future" },
  ],
  base: "96acf92c0d2b5b6e",
  baseShort: "96acf92",
  branch: "zcode-extension",
  worktree: "../bonsai-worktrees/demo",
  worktreePath: "/abs/bonsai-worktrees/demo",
  finishedAt: "",
  artifacts: [{ name: "prd.md", path: ".bonsai/tasks/12-28-demo/prd.md" }],
};

const boundSnapshot = (over = {}) => ({
  directory: "/abs/project",
  sessionID: "s1",
  project: true,
  binding: { task: "12-28-demo" },
  task: { ...baseTask, ...over },
  tasks: over.tasks ?? [
    {
      dir: "12-28-demo",
      title: "Demo task",
      status: "reviewing",
      bound: true,
      platforms: [
        { platform: "claude", label: "Claude Code", sessions: [{ id: "cl_1", current: false }] },
        { platform: "opencode", label: "OpenCode", sessions: [{ id: "op_1", current: false }, { id: "op_2", current: true }] },
      ],
    },
  ],
});

const ui = (over = {}) => ({
  expandedDoc: null,
  preview: { status: "idle", html: "", note: "" },
  expandedPlatforms: new Set(),
  copied: null,
  on: { toggleDoc() {}, togglePlatform() {}, copy() {}, retry() {} },
  ...over,
});

// --- h --------------------------------------------------------------------

test("h builds a node: children flattened, empties skipped, numbers to text", () => {
  const node = h("p", { class: "note" }, ["a", ["b", null, false, undefined]], 7, null, "c");
  assert.deepEqual(node.children, ["a", "b", "7", "c"]);
  assert.deepEqual(node.props, { class: "note" });
});

test("h keeps listeners as functions and html as ready-made markup", () => {
  const onClick = () => {};
  const node = h("button", { class: "small", type: "button", onClick, html: "<p>hi</p>" });
  assert.equal(node.props.onClick, onClick);
  assert.equal(node.props.html, "<p>hi</p>");
});

// --- the four cards -------------------------------------------------------

test("a bound session renders Task, Location, Task docs, Unfinished tasks, in order", () => {
  const titles = cardTitles(boundSnapshot(), ui());
  assert.deepEqual(titles, ["Task", "Location", "Task docs", "Unfinished tasks"]);
});

test("the task card names the directory, the badge, the title, and the track", () => {
  const card = cards(boundSnapshot(), ui())[0];
  assert.ok(text(card).includes("12-28-demo"));
  const badge = withClass(card, "badge")[0];
  assert.equal(badge.props.class, "badge");
  assert.equal(text(badge), "reviewing");
  assert.ok(text(card).includes("Demo task"));

  // The track is five list items, mark and stage name each, with the phase
  // skill riding after the current stage's name.
  const track = withClass(card, "track")[0];
  assert.equal(track.tag, "ol");
  const items = byTag(track, "li");
  assert.deepEqual(items.map((li) => li.props.class), ["passed", "passed", "current", "future", "future"]);
  assert.deepEqual(withClass(track, "mark").map((m) => text(m)), ["✓", "✓", "●", "○", "○"]);
  assert.deepEqual(
    withClass(track, "stage").map((s) => text(s)),
    ["planning", "coding", "reviewing · bonsai-review", "finishing", "finished"],
  );
  // The current stage carries the aria mark and the tooltip; the others carry none.
  assert.equal(items[2].props["aria-current"], "step");
  assert.equal(items[2].props.title, "Current phase");
  for (const other of [0, 1, 3, 4]) {
    assert.ok(!items[other].props["aria-current"] && !items[other].props.title, `stage ${other} carries no aria-current or title`);
  }
});

test("an unknown status has no track and an unknown badge", () => {
  const card = cards(boundSnapshot({ status: "weird", statusKnown: false, skill: "", stages: null }), ui())[0];
  assert.equal(withClass(card, "track").length, 0);
  const badge = withClass(card, "badge")[0];
  assert.equal(badge.props.class, "badge unknown");
  assert.equal(text(badge), "weird");
});

test("the location card shows branch, worktree with its copy key, and the short base", () => {
  const card = cards(boundSnapshot(), ui())[1];
  assert.ok(text(card).includes("zcode-extension"));
  assert.ok(text(card).includes("96acf92"));
  assert.ok(text(card).includes("../bonsai-worktrees/demo"));

  const buttons = byTag(card, "button");
  assert.equal(buttons.length, 1);
  assert.equal(text(buttons[0]), "Copy");
  // The button copies the absolute path and shows itself copied.
  const copiedUi = ui({ copied: { key: "/abs/bonsai-worktrees/demo", label: "Copied" } });
  const copiedCard = cards(boundSnapshot(), copiedUi)[1];
  const copiedButton = byTag(copiedCard, "button")[0];
  assert.equal(text(copiedButton), "Copied");
  assert.match(copiedButton.props.class, /copied/);

  // An empty worktree reads as the main checkout; an empty branch and base as
  // dashes, with the full base in the tooltip.
  const empty = cards(boundSnapshot({ branch: "", worktree: "", worktreePath: "/abs/project", base: "", baseShort: "" }), ui())[1];
  assert.ok(text(empty).includes("main checkout"));
  assert.deepEqual(
    byTag(empty, "dd").map((dd) => text(dd)).filter((t) => t === "—").length >= 2,
    true,
  );
});

test("the docs card lists the artifacts with toggle and copy, and previews when open", () => {
  const card = cards(boundSnapshot(), ui())[2];
  const toggles = withClass(card, "toggle");
  assert.equal(toggles.length, 1);
  assert.ok(text(toggles[0]).includes("prd.md"));
  assert.equal(toggles[0].children[0].children[0], "▸");
  assert.ok(text(card).includes(".bonsai/tasks/12-28-demo/prd.md"));

  // Open: the caret turns, and the preview's state decides the body.
  const openUi = ui({ expandedDoc: "prd.md", preview: { status: "ready", html: "<p>rendered</p>", note: "" } });
  const open = cards(boundSnapshot(), openUi)[2];
  assert.equal(withClass(open, "toggle")[0].children[0].children[0], "▾");
  const rendered = withClass(open, "markdown")[0];
  assert.equal(rendered.props.html, "<p>rendered</p>");

  const loading = cards(boundSnapshot(), ui({ expandedDoc: "prd.md", preview: { status: "loading", html: "", note: "" } }))[2];
  assert.ok(text(loading).includes("Loading…"));
  const error = cards(boundSnapshot(), ui({ expandedDoc: "prd.md", preview: { status: "error", html: "", note: "The Bonsai service did not answer." } }))[2];
  assert.ok(text(error).includes("The Bonsai service did not answer."));

  // No docs at all.
  const none = cards(boundSnapshot({ artifacts: [] }), ui())[2];
  assert.ok(text(none).includes("No task docs yet."));
});

test("an unfinished task's badges carry ×N, this session, and the bound marker", () => {
  const expandedUi = ui({ expandedPlatforms: new Set(["12-28-demo/opencode"]) });
  const card = cards(boundSnapshot(), expandedUi)[3];
  const bound = all(card).find((n) => n.props?.class === "bound");
  assert.ok(bound, "the bound task li");

  const platforms = byTag(card, "button").filter((b) => b.props.class === "platform");
  assert.deepEqual(platforms.map((b) => text(b)), ["Claude Code", "OpenCode ×2"]);
  assert.ok(text(card).includes("this session"));
  // Tooltips list the session ids, one per line.
  const tooltip = withClass(card, "tooltip")[1];
  assert.equal(text(tooltip), "op_1\nop_2");
});

test("an expanded platform lists the sessions with copy buttons", () => {
  const expandedUi = ui({ expandedPlatforms: new Set(["12-28-demo/opencode"]) });
  const card = cards(boundSnapshot(), expandedUi)[3];
  const group = withClass(card, "session-group")[0];
  assert.ok(group, "the expanded session group");
  assert.ok(text(group).includes("OpenCode"));
  assert.deepEqual(
    withClass(group, "session-id").map((n) => text(n)),
    ["op_1", "op_2"],
  );
  assert.ok(text(group).includes("this session"));
  const ids = withClass(group, "session-id").map((n) => text(n));
  const copyOf = withClass(group, "small")[ids.indexOf("op_1")];
  assert.equal(copyOf.props.onClick instanceof Function, true);
});

test("a task without platforms shows none, and the copy feedback lands on the right button", () => {
  const snapshot = boundSnapshot({
    tasks: [
      { dir: "12-28-solo", title: "Solo", status: "planning", bound: false, platforms: [] },
      { dir: "12-28-demo", title: "Demo task", status: "reviewing", bound: true, platforms: [{ platform: "zcode", label: "ZCode", sessions: [{ id: "s1", current: true }] }] },
    ],
  });
  const card = cards(snapshot, ui({ expandedPlatforms: new Set(["12-28-demo/zcode"]), copied: { key: "s1", label: "Copy failed" } }))[3];
  assert.equal(withClass(card, "platform").length, 1);
  const copied = withClass(card, "small").find((b) => text(b) === "Copy failed");
  assert.ok(copied, "the copied feedback is on the session's copy button");
  assert.equal(withClass(card, "bound").length, 1);
});

test("every tooltip has its own id, and each badge describes its own tooltip", () => {
  // An id is document-wide: with one counter per task, the second task's badge
  // would describe the first task's session list.
  const group = (platform, label, id) => ({ platform, label, sessions: [{ id, current: false }] });
  const snapshot = boundSnapshot({
    tasks: [
      { dir: "12-28-a", title: "A", status: "planning", bound: false, platforms: [group("zcode", "ZCode", "za"), group("claude", "Claude Code", "ca")] },
      { dir: "12-28-b", title: "B", status: "planning", bound: false, platforms: [group("zcode", "ZCode", "zb")] },
      { dir: "12-28-c", title: "C", status: "planning", bound: false, platforms: [group("opencode", "OpenCode", "oc")] },
    ],
  });
  const card = cards(snapshot, ui())[3];
  const ids = withClass(card, "tooltip").map((tip) => tip.props.id);
  assert.equal(new Set(ids).size, ids.length, `tooltip ids are unique across the card: ${ids.join(", ")}`);
  const expected = { "12-28-a": ["za", "ca"], "12-28-b": ["zb"], "12-28-c": ["oc"] };
  const items = byTag(card, "li").filter((li) => withClass(li, "task-head").length > 0);
  assert.equal(items.length, 3);
  for (const item of items) {
    const dir = text(withClass(item, "dir")[0]);
    const tips = withClass(item, "tooltip");
    assert.deepEqual(tips.map(text), expected[dir], `${dir}: its tooltips hold its own session ids`);
    for (const badge of byTag(item, "button").filter((b) => b.props.class === "platform")) {
      assert.ok(tips.some((tip) => tip.props.id === badge.props["aria-describedby"]), `${dir}: the badge describes one of its own tooltips`);
    }
  }
});

test("empty lists read as sentences", () => {
  const noTasks = cards(boundSnapshot({ tasks: [] }), ui())[3];
  assert.ok(text(noTasks).includes("No unfinished tasks."));
});

// --- the unbound and non-project cases ------------------------------------

test("an unbound session shows the /bonsai-start card and still lists tasks", () => {
  const snapshot = { ...boundSnapshot(), binding: null, task: null };
  const list = cards(snapshot, ui());
  assert.deepEqual(cardTitles(snapshot, ui()), ["Task", "Unfinished tasks"]);
  assert.ok(text(list[0]).includes("No task is bound to this session. Run /bonsai-start to bind one."));
  const code = byTag(list[0], "code")[0];
  assert.equal(text(code), "/bonsai-start");
});

test("a non-project is one card with the bonsai init note", () => {
  const snapshot = { directory: "/abs/project", sessionID: "s1", project: false, binding: null, task: null, tasks: [] };
  const list = cards(snapshot, ui());
  assert.equal(list.length, 1);
  assert.ok(text(list[0]).includes("Not a Bonsai project. Run bonsai init here to track tasks."));
  const code = byTag(list[0], "code")[0];
  assert.equal(text(code), "bonsai init");
});
