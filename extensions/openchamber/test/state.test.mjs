import assert from "node:assert/strict";
import test from "node:test";
import {
  ARTIFACT_NAMES,
  STAGES,
  artifactPath,
  bindingNames,
  isUnfinished,
  listArtifacts,
  parseBinding,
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

test("binding candidates: opencode-<id>.json first, then the other four names", () => {
  assert.deepEqual(bindingNames("ses_1"), [
    "opencode-ses_1.json",
    "ses_1.json",
    "zcode-ses_1.json",
    "claude-ses_1.json",
    "mcode-ses_1.json",
  ]);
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
  assert.deepEqual(mcode.reads.records, bindingNames("ses_d"));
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
