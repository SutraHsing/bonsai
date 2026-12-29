import assert from "node:assert/strict";
import test from "node:test";
import {
  ARTIFACT_NAMES,
  PLATFORMS,
  STAGES,
  artifactPath,
  bindingNames,
  groupBindings,
  isUnfinished,
  listArtifacts,
  parseBinding,
  parseBindingFile,
  parseTask,
  plainTaskDir,
  resolveBinding,
  resolveWorktreePath,
  shortBase,
  stageTrack,
  validSessionID,
} from "../src/state.js";

test("session ids: 1 to 128 letters, digits, underscores, hyphens", () => {
  assert.equal(validSessionID("ses_abc-123"), true);
  assert.equal(validSessionID("a".repeat(128)), true);
  for (const bad of ["", "a".repeat(129), "ses abc", "ses/abc", "ses.abc", "ses:abc", "sesé", "a\nb", null, undefined, 7]) {
    assert.equal(validSessionID(bad), false, String(bad));
  }
});

test("binding candidates: opencode-<id>.json first, then bare, zcode, claude, mcode, workbuddy", () => {
  assert.deepEqual(bindingNames("ses_1"), [
    "opencode-ses_1.json",
    "ses_1.json",
    "zcode-ses_1.json",
    "claude-ses_1.json",
    "mcode-ses_1.json",
    "workbuddy-ses_1.json",
  ]);
});

test("platforms: the fixed display order and labels", () => {
  assert.deepEqual(PLATFORMS, [
    { id: "claude", label: "Claude Code" },
    { id: "opencode", label: "OpenCode" },
    { id: "zcode", label: "ZCode" },
    { id: "mcode", label: "MCode" },
    { id: "workbuddy", label: "WorkBuddy" },
    { id: "unknown", label: "Unknown" },
  ]);
});

test("parseBindingFile: known prefixes carry the platform and the rest is the session id", () => {
  assert.deepEqual(parseBindingFile("claude-cl-1.json"), { platform: "claude", id: "cl-1" });
  assert.deepEqual(parseBindingFile("opencode-ses_abc-123.json"), { platform: "opencode", id: "ses_abc-123" });
  assert.deepEqual(parseBindingFile("zcode-z-9.json"), { platform: "zcode", id: "z-9" });
  assert.deepEqual(parseBindingFile("mcode-m-1.json"), { platform: "mcode", id: "m-1" });
  assert.deepEqual(parseBindingFile("workbuddy-wb_2.json"), { platform: "workbuddy", id: "wb_2" });
});

test("parseBindingFile: no known prefix is Unknown, and a known prefix wins over the whole stem", () => {
  assert.deepEqual(parseBindingFile("ses_plain.json"), { platform: "unknown", id: "ses_plain" });
  assert.deepEqual(parseBindingFile("abc-def.json"), { platform: "unknown", id: "abc-def" });
  assert.deepEqual(parseBindingFile("zcode-sess_x.json"), { platform: "zcode", id: "sess_x" });
  assert.deepEqual(parseBindingFile("claude-x.json"), { platform: "claude", id: "x" });
  assert.deepEqual(parseBindingFile("claudex.json"), { platform: "unknown", id: "claudex" });
});

test("parseBindingFile: a known prefix with an empty or illegal remainder falls back to an unprefixed id", () => {
  assert.deepEqual(parseBindingFile("claude-.json"), { platform: "unknown", id: "claude-" });
  assert.deepEqual(parseBindingFile("workbuddy-.json"), { platform: "unknown", id: "workbuddy-" });
  assert.equal(parseBindingFile(`mcode-${"a".repeat(129)}.json`), null);
});

test("parseBindingFile: non-json, illegal ids, and an empty stem are ignored", () => {
  for (const bad of [
    ".json",
    "ses_plain.txt",
    "ses_plain.json.bak",
    "ses space.json",
    "ses.abc.json",
    "ses/slash.json",
    `${"a".repeat(129)}.json`,
    "claude-a b.json",
    "",
    "..json",
    null,
    undefined,
    7,
  ]) {
    assert.equal(parseBindingFile(bad), null, String(bad));
  }
});

test("plainTaskDir: one path element, not empty, dot, dot-dot, or the archive", () => {
  for (const ok of ["12-27-demo", "a", "archive-2026", "my task", "é"]) assert.equal(plainTaskDir(ok), true, ok);
  for (const bad of ["", ".", "..", "archive", "a/b", "a\\b", "a\0b", "/a", null, undefined, 3]) {
    assert.equal(plainTaskDir(bad), false, String(bad));
  }
});

test("parseBinding: a record is an object with a string task", () => {
  assert.deepEqual(parseBinding('{"task": "12-27-demo"}\n'), { task: "12-27-demo" });
  assert.deepEqual(parseBinding('{"task":"a","other":1}'), { task: "a" });
  for (const bad of ["{not json", "", "null", "[]", '"x"', "7", "{}", '{"task": 7}', '{"task": null}', '{"task": {"a":1}}']) {
    assert.equal(parseBinding(bad), null, bad);
  }
});

test("parseTask: the six string fields, absent or null ones empty, statusKnown by STAGES", () => {
  const full = parseTask(
    JSON.stringify({
      status: "coding",
      title: "Demo",
      base: "0123456789abcdef0123",
      branch: "demo",
      worktree: "../demo-wt",
      finishedAt: "2026-12-27T10:00:00Z",
      extra: "ignored",
    }),
  );
  assert.deepEqual(full, {
    status: "coding",
    title: "Demo",
    base: "0123456789abcdef0123",
    branch: "demo",
    worktree: "../demo-wt",
    finishedAt: "2026-12-27T10:00:00Z",
    statusKnown: true,
  });

  const planning = parseTask(JSON.stringify({ status: "planning", title: "P" }));
  assert.deepEqual(planning, { status: "planning", title: "P", base: "", branch: "", worktree: "", finishedAt: "", statusKnown: true });

  const nulled = parseTask('{"status":"reviewing","base":null}');
  assert.equal(nulled.base, "");
  assert.equal(nulled.title, "");

  assert.equal(parseTask('{"status":"weird"}').statusKnown, false);
  assert.equal(parseTask('{"title":"no status"}').statusKnown, false);
  assert.equal(parseTask('{"status":""}').statusKnown, false);
  assert.equal(parseTask('{"status":"Finished"}').statusKnown, false);

  for (const bad of ["{not json", "", "null", "[]", '"x"', '{"status": 5}', '{"title": ["a"]}', '{"status":"coding","branch":{}}']) {
    assert.equal(parseTask(bad), null, bad);
  }
});

test("isUnfinished: a task that is not finished", () => {
  assert.equal(isUnfinished(null), false);
  assert.equal(isUnfinished({ status: "finished" }), false);
  assert.equal(isUnfinished({ status: "planning" }), true);
  assert.equal(isUnfinished({ status: "whatever" }), true);
});

// A project as the service would read it: records by file name, tasks by
// directory; readRecord and readTask count the calls so a test can tell what
// was never looked at.
function fixture({ records = {}, tasks = {} } = {}) {
  const reads = { records: [], tasks: [] };
  const readRecord = (name) => {
    reads.records.push(name);
    return Object.hasOwn(records, name) ? records[name] : null;
  };
  const readTask = (dir) => {
    reads.tasks.push(dir);
    return Object.hasOwn(tasks, dir) ? tasks[dir] : null;
  };
  return { reads, readRecord, readTask };
}

const demo = parseTask('{"status":"coding","title":"Demo"}');

test("resolveBinding: no record at all is no binding, after every candidate", () => {
  const f = fixture();
  assert.equal(resolveBinding("ses_x", f.readRecord, f.readTask), null);
  assert.deepEqual(f.reads.records, bindingNames("ses_x"));
  assert.deepEqual(f.reads.tasks, []);
});

test("resolveBinding: an invalid or missing session id looks nothing up", () => {
  for (const id of ["", "ses x", "ses/../../etc", undefined, null]) {
    const f = fixture({ records: { "ses.json": '{"task":"demo"}' } });
    assert.equal(resolveBinding(id, f.readRecord, f.readTask), null, String(id));
    assert.deepEqual(f.reads.records, []);
  }
});

test("resolveBinding: opencode-<id>.json wins and the rest are never read", () => {
  const f = fixture({
    records: {
      "opencode-ses_a.json": '{"task":"demo"}',
      "ses_a.json": '{"task":"other"}',
      "zcode-ses_a.json": '{"task":"other"}',
    },
    tasks: { demo, other: parseTask('{"status":"planning"}') },
  });
  assert.deepEqual(resolveBinding("ses_a", f.readRecord, f.readTask), { dir: "demo", task: demo });
  assert.deepEqual(f.reads.records, ["opencode-ses_a.json"]);
});

test("resolveBinding: a record under a later candidate is found", () => {
  const bare = fixture({ records: { "ses_b.json": '{"task":"demo"}' }, tasks: { demo } });
  assert.deepEqual(resolveBinding("ses_b", bare.readRecord, bare.readTask), { dir: "demo", task: demo });
  assert.deepEqual(bare.reads.records, ["opencode-ses_b.json", "ses_b.json"]);

  const zcode = fixture({ records: { "zcode-ses_c.json": '{"task":"demo"}', "claude-ses_c.json": '{"task":"other"}' }, tasks: { demo } });
  assert.equal(resolveBinding("ses_c", zcode.readRecord, zcode.readTask).dir, "demo");

  const mcode = fixture({ records: { "mcode-ses_d.json": '{"task":"demo"}' }, tasks: { demo } });
  assert.equal(resolveBinding("ses_d", mcode.readRecord, mcode.readTask).dir, "demo");
  assert.deepEqual(mcode.reads.records, [
    "opencode-ses_d.json",
    "ses_d.json",
    "zcode-ses_d.json",
    "claude-ses_d.json",
    "mcode-ses_d.json",
  ]);

  const workbuddy = fixture({ records: { "workbuddy-ses_w.json": '{"task":"demo"}' }, tasks: { demo } });
  assert.equal(resolveBinding("ses_w", workbuddy.readRecord, workbuddy.readTask).dir, "demo");
  assert.deepEqual(workbuddy.reads.records, bindingNames("ses_w"));
});

test("resolveBinding: a broken first record is no binding and hides what lies behind it", () => {
  const f = fixture({
    records: { "opencode-ses_e.json": "{not json", "ses_e.json": '{"task":"demo"}' },
    tasks: { demo },
  });
  assert.equal(resolveBinding("ses_e", f.readRecord, f.readTask), null);
  assert.deepEqual(f.reads.records, ["opencode-ses_e.json"]);
  assert.deepEqual(f.reads.tasks, []);

  const noTask = fixture({ records: { "opencode-ses_f.json": "{}", "ses_f.json": '{"task":"demo"}' }, tasks: { demo } });
  assert.equal(resolveBinding("ses_f", noTask.readRecord, noTask.readTask), null);
  assert.deepEqual(noTask.reads.records, ["opencode-ses_f.json"]);
});

test("resolveBinding: a record naming no task directory is not followed", () => {
  for (const task of ["", ".", "..", "archive", "../demo", "sub/demo", "a\\b"]) {
    const f = fixture({ records: { "opencode-ses_g.json": JSON.stringify({ task }) }, tasks: { demo } });
    assert.equal(resolveBinding("ses_g", f.readRecord, f.readTask), null, task);
    assert.deepEqual(f.reads.tasks, [], task);
  }
});

test("resolveBinding: a missing, broken, or finished task is a stale binding", () => {
  const missing = fixture({ records: { "opencode-ses_h.json": '{"task":"gone"}' } });
  assert.equal(resolveBinding("ses_h", missing.readRecord, missing.readTask), null);

  const broken = fixture({ records: { "opencode-ses_h.json": '{"task":"broken"}' }, tasks: { broken: null } });
  assert.equal(resolveBinding("ses_h", broken.readRecord, broken.readTask), null);

  const finished = fixture({
    records: { "opencode-ses_h.json": '{"task":"done"}' },
    tasks: { done: parseTask('{"status":"finished"}') },
  });
  assert.equal(resolveBinding("ses_h", finished.readRecord, finished.readTask), null);
  assert.deepEqual(finished.reads.tasks, ["done"]);
});

test("groupBindings: platforms in fixed order, sessions sorted by id, current marked", () => {
  const records = {
    "opencode-op_b.json": '{"task":"demo"}',
    "opencode-op_a.json": '{"task":"demo"}',
    "claude-cl_a.json": '{"task":"demo"}',
    "zcode-z_a.json": '{"task":"demo"}',
    "mcode-m_a.json": '{"task":"demo"}',
    "workbuddy-w_a.json": '{"task":"demo"}',
    "plain-1.json": '{"task":"demo"}',
    "ses_plain.json": '{"task":"demo"}',
    "opencode-other.json": '{"task":"other"}',
  };
  const f = fixture({ records, tasks: { demo, other: parseTask('{"status":"planning"}') } });
  const names = Object.keys(records).reverse();
  const grouped = groupBindings(names, f.readRecord, f.readTask, "op_a");
  assert.deepEqual(grouped.get("demo"), [
    { platform: "claude", label: "Claude Code", sessions: [{ id: "cl_a", current: false }] },
    {
      platform: "opencode",
      label: "OpenCode",
      sessions: [
        { id: "op_a", current: true },
        { id: "op_b", current: false },
      ],
    },
    { platform: "zcode", label: "ZCode", sessions: [{ id: "z_a", current: false }] },
    { platform: "mcode", label: "MCode", sessions: [{ id: "m_a", current: false }] },
    { platform: "workbuddy", label: "WorkBuddy", sessions: [{ id: "w_a", current: false }] },
    {
      platform: "unknown",
      label: "Unknown",
      sessions: [
        { id: "plain-1", current: false },
        { id: "ses_plain", current: false },
      ],
    },
  ]);
  assert.deepEqual(grouped.get("other"), [
    { platform: "opencode", label: "OpenCode", sessions: [{ id: "other", current: false }] },
  ]);
  assert.equal(grouped.size, 2);
  for (const sessionID of ["", "bad id"]) {
    assert.deepEqual(
      groupBindings(names, f.readRecord, f.readTask, sessionID).get("demo").find((group) => group.platform === "opencode").sessions,
      [
        { id: "op_a", current: false },
        { id: "op_b", current: false },
      ],
      sessionID,
    );
  }
});

test("groupBindings: the first readable candidate wins, once, with its own platform", () => {
  const priorityRecords = {
    "opencode-ses_a.json": '{"task":"demo"}',
    "ses_a.json": '{"task":"other"}',
    "zcode-ses_a.json": '{"task":"other"}',
    "claude-ses_a.json": '{"task":"other"}',
    "mcode-ses_a.json": '{"task":"other"}',
    "workbuddy-ses_a.json": '{"task":"other"}',
  };
  const f = fixture({ records: priorityRecords, tasks: { demo, other: parseTask('{"status":"planning"}') } });
  const names = ["workbuddy-ses_a.json", "mcode-ses_a.json", "claude-ses_a.json", "zcode-ses_a.json", "ses_a.json", "opencode-ses_a.json"];
  const grouped = groupBindings(names, f.readRecord, f.readTask, "");
  assert.deepEqual(grouped.get("demo"), [
    { platform: "opencode", label: "OpenCode", sessions: [{ id: "ses_a", current: false }] },
  ]);
  assert.equal(grouped.has("other"), false);
  assert.deepEqual(f.reads.records, ["opencode-ses_a.json"]);

  const bare = fixture({
    records: { "ses_b.json": '{"task":"demo"}', "zcode-ses_b.json": '{"task":"other"}' },
    tasks: { demo, other: parseTask('{"status":"planning"}') },
  });
  const bareGrouped = groupBindings(["zcode-ses_b.json", "ses_b.json"], bare.readRecord, bare.readTask, "");
  assert.deepEqual(bareGrouped.get("demo"), [
    { platform: "unknown", label: "Unknown", sessions: [{ id: "ses_b", current: false }] },
  ]);
  assert.equal(bareGrouped.has("other"), false);
  assert.deepEqual(bare.reads.records, ["opencode-ses_b.json", "ses_b.json"]);

  const last = fixture({
    records: {
      "claude-ses_c.json": '{"task":"demo"}',
      "mcode-ses_c.json": '{"task":"other"}',
      "workbuddy-ses_w.json": '{"task":"demo"}',
    },
    tasks: { demo, other: parseTask('{"status":"planning"}') },
  });
  const lastGrouped = groupBindings(["mcode-ses_c.json", "claude-ses_c.json", "workbuddy-ses_w.json"], last.readRecord, last.readTask, "");
  assert.deepEqual(lastGrouped.get("demo"), [
    { platform: "claude", label: "Claude Code", sessions: [{ id: "ses_c", current: false }] },
    { platform: "workbuddy", label: "WorkBuddy", sessions: [{ id: "ses_w", current: false }] },
  ]);
  assert.equal(lastGrouped.has("other"), false);
  assert.deepEqual(last.reads.records, [
    "opencode-ses_c.json",
    "ses_c.json",
    "zcode-ses_c.json",
    "claude-ses_c.json",
    "opencode-ses_w.json",
    "ses_w.json",
    "zcode-ses_w.json",
    "claude-ses_w.json",
    "mcode-ses_w.json",
    "workbuddy-ses_w.json",
  ]);
});

test("groupBindings: a broken, stale, or finished first record hides the candidates behind it", () => {
  const scenarios = [
    ["broken record", "opencode-ses_x.json", "{not json", {}],
    ["no plain task directory", "opencode-ses_x.json", '{"task":"../demo"}', {}],
    ["missing task", "opencode-ses_x.json", '{"task":"gone"}', { gone: null }],
    ["broken task", "opencode-ses_x.json", '{"task":"broken"}', { broken: null }],
    ["finished task", "opencode-ses_x.json", '{"task":"done"}', { done: parseTask('{"status":"finished"}') }],
  ];
  for (const [why, first, text, extra] of scenarios) {
    const f = fixture({
      records: { [first]: text, "ses_x.json": '{"task":"demo"}' },
      tasks: { demo, ...extra },
    });
    const grouped = groupBindings([first, "ses_x.json"], f.readRecord, f.readTask, "");
    assert.equal(grouped.size, 0, why);
    assert.deepEqual(f.reads.records, [first], why);
  }
});

test("groupBindings: no record means no entry, and non-record names are not read", () => {
  const f = fixture({ records: { "opencode-ses_a.json": '{"task":"demo"}' }, tasks: { demo, other: parseTask('{"status":"planning"}') } });
  assert.equal(groupBindings([], f.readRecord, f.readTask, "ses_a").size, 0);
  assert.deepEqual(f.reads.records, []);
  const grouped = groupBindings(["notes.txt", ".json", "ses.a.json", "opencode-ses_a.json"], f.readRecord, f.readTask, "ses_a");
  assert.deepEqual([...grouped.keys()], ["demo"]);
  assert.equal(grouped.has("other"), false);
  assert.deepEqual(grouped.get("demo"), [
    { platform: "opencode", label: "OpenCode", sessions: [{ id: "ses_a", current: true }] },
  ]);
});

test("stageTrack: every legal status marks the stages before it passed, itself current, the rest future", () => {
  const track = (status) => stageTrack(status).map((stage) => `${stage.name}:${stage.state}`);
  assert.deepEqual(track("planning"), ["planning:current", "coding:future", "reviewing:future", "finishing:future", "finished:future"]);
  assert.deepEqual(track("coding"), ["planning:passed", "coding:current", "reviewing:future", "finishing:future", "finished:future"]);
  assert.deepEqual(track("reviewing"), ["planning:passed", "coding:passed", "reviewing:current", "finishing:future", "finished:future"]);
  assert.deepEqual(track("finishing"), ["planning:passed", "coding:passed", "reviewing:passed", "finishing:current", "finished:future"]);
  assert.deepEqual(track("finished"), ["planning:passed", "coding:passed", "reviewing:passed", "finishing:passed", "finished:current"]);
  assert.deepEqual(stageTrack("reviewing").map((stage) => stage.name), STAGES);
});

test("stageTrack: an unknown or empty status has no track", () => {
  for (const status of ["", "done", "Finished", "planning ", undefined, null]) {
    assert.equal(stageTrack(status), null, String(status));
  }
});

test("listArtifacts: only the files that exist, in the fixed order, with their relative paths", () => {
  const existing = (names) => (name) => names.includes(name);
  assert.deepEqual(listArtifacts("12-27-demo", existing(["prd.md", "design.md", "implement.md"])), [
    { name: "prd.md", path: ".bonsai/tasks/12-27-demo/prd.md" },
    { name: "design.md", path: ".bonsai/tasks/12-27-demo/design.md" },
    { name: "implement.md", path: ".bonsai/tasks/12-27-demo/implement.md" },
  ]);
  assert.deepEqual(
    listArtifacts("12-27-demo", existing(["implement.md", "prd.md"])).map((a) => a.name),
    ["prd.md", "implement.md"],
  );
  assert.deepEqual(
    listArtifacts("12-27-demo", existing(["design.md"])).map((a) => a.name),
    ["design.md"],
  );
  assert.deepEqual(listArtifacts("12-27-demo", existing([])), []);
  assert.deepEqual(ARTIFACT_NAMES, ["prd.md", "design.md", "implement.md"]);
  assert.equal(artifactPath("12-27-demo", "prd.md"), ".bonsai/tasks/12-27-demo/prd.md");
});

test("shortBase: the first seven characters", () => {
  assert.equal(shortBase("0123456789abcdef0123"), "0123456");
  assert.equal(shortBase("abc"), "abc");
  assert.equal(shortBase(""), "");
  assert.equal(shortBase(undefined), "");
});

test("resolveWorktreePath: absolute as given, relative normalized from the root, empty is the root", () => {
  assert.equal(resolveWorktreePath("/abs/project", "/abs/wt"), "/abs/wt");
  assert.equal(resolveWorktreePath("/abs/project", "/abs/../wt"), "/abs/../wt");
  assert.equal(resolveWorktreePath("/abs/project", "../bonsai-worktrees/12-27-demo"), "/abs/bonsai-worktrees/12-27-demo");
  assert.equal(resolveWorktreePath("/abs/project/", "./wt"), "/abs/project/wt");
  assert.equal(resolveWorktreePath("/abs/project", "a/../../wt"), "/abs/wt");
  assert.equal(resolveWorktreePath("/abs/project", "../../../wt"), "/wt");
  assert.equal(resolveWorktreePath("/abs/project", ""), "/abs/project");
  assert.equal(resolveWorktreePath("C:\\project", "../wt"), "C:\\wt");
  assert.equal(resolveWorktreePath("C:\\project", "C:\\elsewhere"), "C:\\elsewhere");
});
