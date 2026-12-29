import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

// Runs the committed service bundle as OpenChamber would: with a port, a
// token, and a callback URL that here is a fake host recording what the
// service emits. Nothing from node_modules — the bundle has the SDK in it.
const extension = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const serviceMain = path.join(extension, "service", "main.js");
const noRecursiveWatch = path.join(extension, "test", "no-recursive-watch.cjs");
const TOKEN = "bonsai-test-token";
const SHA = "0123456789abcdef0123456789abcdef01234567";
const PRD = "# PRD — Demo\n\nText with unicode: 任务 🌳\n";
const byName = (a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0);
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function write(file, content) {
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, content);
}

// task.json and a binding record as bonsai writes them: indented, newline-ended.
const json = (value) => `${JSON.stringify(value, null, 2)}\n`;

function freePort() {
  return new Promise((resolve, reject) => {
    const server = createServer();
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      server.close(() => resolve(port));
    });
  });
}

// The host's callback listener as the SDK sees it: POST <url>/service/call,
// Bearer token, { method, input } in the body, { result } back. Every answer
// closes its connection: a reused keep-alive connection to a loopback server
// can sit on a request for a second or more (undici on some Node versions),
// and the timing assertions below want a prompt delivery.
function fakeHost(cleanups) {
  const calls = [];
  const listeners = [];
  const server = createServer((req, res) => {
    let body = "";
    req.on("data", (chunk) => {
      body += chunk;
    });
    req.on("end", () => {
      let payload = null;
      try {
        payload = JSON.parse(body);
      } catch {
        // recorded as a non-JSON call, for a test to find
      }
      calls.push({ url: req.url, method: payload?.method, input: payload?.input, authorization: req.headers.authorization });
      res.writeHead(200, { "content-type": "application/json", connection: "close" });
      res.end(JSON.stringify({ result: { delivered: true } }));
      for (const listener of listeners.splice(0)) listener();
    });
  });
  cleanups.push(() => new Promise((resolve) => server.close(resolve)));
  return new Promise((resolve, reject) => {
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () =>
      resolve({
        url: `http://127.0.0.1:${server.address().port}`,
        calls,
        // Resolves once at least `count` calls arrived; a service that never
        // emits fails the test instead of hanging.
        waitFor(count) {
          return new Promise((resolve, reject) => {
            const timer = setTimeout(() => reject(new Error(`host received ${calls.length} calls, expected ${count}`)), 2000);
            const check = () => {
              if (calls.length >= count) {
                clearTimeout(timer);
                resolve();
              }
            };
            listeners.push(check);
            check();
          });
        },
      }),
    );
  });
}

// nodeArgs go before the bundle: the one use is a --require preload.
function spawnService(cleanups, env, nodeArgs = []) {
  const child = spawn(process.execPath, [...nodeArgs, serviceMain], { env: { ...process.env, ...env }, stdio: ["ignore", "pipe", "pipe"] });
  let output = "";
  child.stdout.on("data", (chunk) => {
    output += chunk;
  });
  child.stderr.on("data", (chunk) => {
    output += chunk;
  });
  const exited = new Promise((resolve) => child.on("exit", (code, signal) => resolve({ code, signal })));
  cleanups.push(async () => {
    if (child.exitCode === null && child.signalCode === null) child.kill();
    await exited;
  });
  return { child, exited, output: () => output };
}

async function call(port, pathname, { token = TOKEN, method = "GET", params } = {}) {
  const url = new URL(`http://127.0.0.1:${port}${pathname}`);
  for (const [key, value] of Object.entries(params ?? {})) url.searchParams.set(key, value);
  const response = await fetch(url, { method, headers: token === null ? {} : { authorization: `Bearer ${token}` } });
  const text = await response.text();
  let body;
  try {
    body = JSON.parse(text);
  } catch {
    body = text;
  }
  return { status: response.status, body, text };
}

// Resolves once the service answers /health; a service that exits or never
// listens fails with what it printed.
async function whenListening(port, service) {
  const deadline = Date.now() + 10_000;
  for (;;) {
    if (service.child.exitCode !== null) throw new Error(`service exited early:\n${service.output()}`);
    try {
      if ((await call(port, "/health")).status === 200) return;
    } catch {
      // not listening yet
    }
    assert.ok(Date.now() < deadline, `service not ready:\n${service.output()}`);
    await sleep(50);
  }
}

// A 200 with exactly this JSON body: compared on the parsed body, since that
// is what the panel reads; the error paths below compare the raw text too.
function ok(result, body) {
  assert.equal(result.status, 200);
  assert.deepEqual(result.body, body);
}

// A project with a Bonsai layout: one bound task past planning, a second task,
// a finished one, a broken one, an empty one, an archived one, and a record
// for every binding situation the service has to tell apart.
function project(cleanups) {
  const root = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-"));
  cleanups.push(() => rmSync(root, { recursive: true, force: true }));
  const tasks = path.join(root, ".bonsai", "tasks");
  const sessions = path.join(root, ".bonsai", ".runtime", "sessions");
  write(path.join(root, "README.md"), "# demo\n");
  write(path.join(root, ".bonsai", ".runtime", ".gitignore"), "*\n");
  write(
    path.join(tasks, "12-27-demo", "task.json"),
    json({ status: "coding", title: "Demo task", base: SHA, branch: "demo-branch", worktree: "../demo-wt" }),
  );
  write(path.join(tasks, "12-27-demo", "prd.md"), PRD);
  write(path.join(tasks, "12-27-demo", "implement.md"), "# Implement\n");
  write(path.join(tasks, "12-27-other", "task.json"), json({ status: "reviewing", title: "Other task" }));
  write(path.join(tasks, "12-27-done", "task.json"), json({ status: "finished", title: "Done task", finishedAt: "2026-12-27T10:00:00+08:00" }));
  write(path.join(tasks, "12-27-broken", "task.json"), "{ not json\n");
  mkdirSync(path.join(tasks, "12-27-empty"));
  write(path.join(tasks, "archive", "2026-11", "11-30-old", "task.json"), json({ status: "finished", title: "Archived" }));
  write(path.join(sessions, "opencode-ses_ok.json"), json({ task: "12-27-demo" }));
  write(path.join(sessions, "opencode-ses_stale.json"), json({ task: "12-27-gone" }));
  write(path.join(sessions, "opencode-ses_finished.json"), json({ task: "12-27-done" }));
  write(path.join(sessions, "opencode-ses_brokenrecord.json"), "{ not json\n");
  write(path.join(sessions, "opencode-ses_brokentask.json"), json({ task: "12-27-broken" }));
  write(path.join(sessions, "opencode-ses_precedence.json"), json({ task: "12-27-other" }));
  write(path.join(sessions, "ses_precedence.json"), json({ task: "12-27-demo" }));
  write(path.join(sessions, "ses_plain.json"), json({ task: "12-27-demo" }));
  write(path.join(sessions, "zcode-ses_zcode.json"), json({ task: "12-27-demo" }));
  write(path.join(sessions, "opencode-ses_hidden.json"), "{ not json\n");
  write(path.join(sessions, "ses_hidden.json"), json({ task: "12-27-demo" }));
  return root;
}

// Every file under root with a hash of its content, to prove a read left the
// disk as it found it.
function tree(root) {
  const out = [];
  const walk = (dir, rel) => {
    for (const entry of readdirSync(dir, { withFileTypes: true }).sort(byName)) {
      const name = rel ? `${rel}/${entry.name}` : entry.name;
      if (entry.isDirectory()) {
        out.push(`${name}/`);
        walk(path.join(dir, entry.name), name);
      } else {
        out.push(`${name} ${createHash("sha1").update(readFileSync(path.join(dir, entry.name))).digest("hex")}`);
      }
    }
  };
  walk(root, "");
  return out;
}

test("service", { timeout: 120_000 }, async (t) => {
  const cleanups = [];
  t.after(async () => {
    // Newest first: the service stops before its directories go, a watched
    // directory cannot be removed on every platform while a watcher holds it.
    for (const cleanup of cleanups.reverse()) await cleanup();
  });

  await t.test("exits non-zero without the port or the token", async () => {
    const port = await freePort();
    const noToken = spawnService(cleanups, { OPENCHAMBER_SERVICE_PORT: String(port), OPENCHAMBER_HOST_CALLBACK_URL: "http://127.0.0.1:1" });
    const noTokenResult = await noToken.exited;
    assert.notEqual(noTokenResult.code, 0);
    assert.match(noToken.output(), /OPENCHAMBER_SERVICE_TOKEN/);

    const badPort = spawnService(cleanups, { OPENCHAMBER_SERVICE_PORT: "not-a-port", OPENCHAMBER_SERVICE_TOKEN: TOKEN });
    assert.notEqual((await badPort.exited).code, 0);
  });

  const host = await fakeHost(cleanups);
  const root = project(cleanups);
  const port = await freePort();
  const service = spawnService(cleanups, {
    OPENCHAMBER_SERVICE_PORT: String(port),
    OPENCHAMBER_SERVICE_TOKEN: TOKEN,
    OPENCHAMBER_HOST_CALLBACK_URL: host.url,
  });
  await whenListening(port, service);

  const state = (params) => call(port, "/state", { params }).then((r) => r.body);
  const query = (params) => ({ directory: root, ...params });
  const artifact = (params) => call(port, "/artifact", { params });
  const demo = path.join(root, ".bonsai", "tasks", "12-27-demo");
  const sessions = path.join(root, ".bonsai", ".runtime", "sessions");
  const sessionEntry = (id, current = false) => ({ id, current });
  const platformGroup = (platform, label, sessions) => ({ platform, label, sessions });
  const demoPlatforms = (current = "") => [
    platformGroup("opencode", "OpenCode", [sessionEntry("ses_ok", current === "ses_ok")]),
    platformGroup("zcode", "ZCode", [sessionEntry("ses_zcode", current === "ses_zcode")]),
    platformGroup("unknown", "Unknown", [sessionEntry("ses_plain", current === "ses_plain")]),
  ];
  const otherPlatforms = (current = "") => [
    platformGroup("opencode", "OpenCode", [sessionEntry("ses_precedence", current === "ses_precedence")]),
  ];
  const unfinished = (bound, status = "coding", current = "") => [
    { dir: "12-27-demo", title: "Demo task", status, bound, platforms: demoPlatforms(current) },
    { dir: "12-27-other", title: "Other task", status: "reviewing", bound: false, platforms: otherPlatforms(current) },
  ];

  await t.test("/health needs the bearer token", async () => {
    assert.deepEqual(await call(port, "/health"), { status: 200, body: { ok: true }, text: '{"ok":true}' });
    assert.deepEqual((await call(port, "/health", { token: null })).body, { error: "unauthorized" });
    assert.equal((await call(port, "/health", { token: null })).status, 401);
    assert.deepEqual(await call(port, "/health", { token: "wrong" }), { status: 401, body: { error: "unauthorized" }, text: '{"error":"unauthorized"}' });
    assert.deepEqual(await call(port, "/health", { token: `${TOKEN}x` }), { status: 401, body: { error: "unauthorized" }, text: '{"error":"unauthorized"}' });
    assert.equal((await call(port, "/state?directory=/nowhere", { token: null })).status, 401);
    assert.equal((await call(port, "/artifact?directory=/nowhere", { token: null })).status, 401);
  });

  await t.test("/state: the bound task, its existing docs, and the unfinished tasks", async () => {
    assert.deepEqual(await state(query({ sessionID: "ses_ok" })), {
      directory: root,
      sessionID: "ses_ok",
      project: true,
      binding: { task: "12-27-demo" },
      task: {
        dir: "12-27-demo",
        title: "Demo task",
        status: "coding",
        base: SHA,
        branch: "demo-branch",
        worktree: "../demo-wt",
        finishedAt: "",
        statusKnown: true,
        artifacts: [
          { name: "prd.md", path: ".bonsai/tasks/12-27-demo/prd.md" },
          { name: "implement.md", path: ".bonsai/tasks/12-27-demo/implement.md" },
        ],
      },
      tasks: unfinished(true, "coding", "ses_ok"),
    });
  });

  await t.test("/state: a planning task has no base, branch, or worktree yet, and only the docs it wrote", async () => {
    write(path.join(root, ".bonsai", "tasks", "12-27-plan", "task.json"), json({ status: "planning", title: "Plan task" }));
    const snapshot = await state(query({ sessionID: "ses_plan" }));
    write(path.join(sessions, "opencode-ses_plan.json"), json({ task: "12-27-plan" }));
    try {
      const bound = await state(query({ sessionID: "ses_plan" }));
      assert.deepEqual(bound.task, {
        dir: "12-27-plan",
        title: "Plan task",
        status: "planning",
        base: "",
        branch: "",
        worktree: "",
        finishedAt: "",
        statusKnown: true,
        artifacts: [],
      });
      assert.deepEqual(bound.tasks, [
        ...unfinished(false, "coding", "ses_plan"),
        {
          dir: "12-27-plan",
          title: "Plan task",
          status: "planning",
          bound: true,
          platforms: [platformGroup("opencode", "OpenCode", [sessionEntry("ses_plan", true)])],
        },
      ]);
    } finally {
      rmSync(path.join(sessions, "opencode-ses_plan.json"));
      rmSync(path.join(root, ".bonsai", "tasks", "12-27-plan"), { recursive: true });
    }
    assert.equal(snapshot.task, null);
  });

  await t.test("/state: a stale, broken, or missing binding is no binding, and nothing on disk changes", async () => {
    const before = tree(root);
    const cases = [
      ["ses_stale", "the record names a task directory that is gone"],
      ["ses_finished", "the record names a finished task"],
      ["ses_brokenrecord", "the record is not JSON"],
      ["ses_brokentask", "the task's task.json is not JSON"],
      ["ses_hidden", "the first record is broken, and the good one behind it is not read"],
      ["ses x", "the session id is not a valid one"],
      ["../ses", "the session id is not a valid one"],
    ];
    for (const [sessionID, why] of cases) {
      const snapshot = await state(query({ sessionID }));
      assert.equal(snapshot.binding, null, `${sessionID}: ${why}`);
      assert.equal(snapshot.task, null, `${sessionID}: ${why}`);
      assert.equal(snapshot.sessionID, sessionID);
      assert.deepEqual(snapshot.tasks, unfinished(false), sessionID);
    }
    const missing = await state(query());
    assert.equal(missing.sessionID, "");
    assert.equal(missing.binding, null);
    assert.equal(missing.task, null);
    assert.deepEqual(tree(root), before);
  });

  await t.test("/state: the first existing record wins, whichever name it has", async () => {
    assert.deepEqual((await state(query({ sessionID: "ses_precedence" }))).binding, { task: "12-27-other" });
    assert.deepEqual((await state(query({ sessionID: "ses_plain" }))).binding, { task: "12-27-demo" });
    assert.deepEqual((await state(query({ sessionID: "ses_zcode" }))).binding, { task: "12-27-demo" });
    assert.deepEqual((await state(query({ sessionID: "ses_zcode" }))).tasks, unfinished(true, "coding", "ses_zcode"));
  });

  await t.test("/state: a project without .bonsai, or a directory that is not there", async () => {
    const plain = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-plain-"));
    cleanups.push(() => rmSync(plain, { recursive: true, force: true }));
    const nowhere = path.join(plain, "nowhere");
    for (const directory of [plain, nowhere]) {
      assert.deepEqual(await state({ directory, sessionID: "ses_ok" }), {
        directory,
        sessionID: "ses_ok",
        project: false,
        binding: null,
        task: null,
        tasks: [],
      });
    }
  });

  await t.test("/state: a bad directory is 400, unknown paths and methods 404, unknown query parameters ignored", async () => {
    assert.deepEqual(await call(port, "/state"), { status: 400, body: { error: "bad-directory" }, text: '{"error":"bad-directory"}' });
    assert.deepEqual(await call(port, "/state", { params: { directory: "" } }), { status: 400, body: { error: "bad-directory" }, text: '{"error":"bad-directory"}' });
    assert.deepEqual(await call(port, "/state", { params: { directory: "relative/path" } }), { status: 400, body: { error: "bad-directory" }, text: '{"error":"bad-directory"}' });
    assert.equal((await call(port, "/state", { method: "POST", params: query({}) })).status, 404);
    assert.equal((await call(port, "/health", { method: "POST" })).status, 404);
    assert.equal((await call(port, "/artifact", { method: "DELETE", params: query({ task: "12-27-demo", name: "prd.md" }) })).status, 404);
    for (const pathname of ["/", "/state/", "/states", "/healthz", "/artifact/x"]) {
      assert.deepEqual(await call(port, pathname), { status: 404, body: { error: "not-found" }, text: '{"error":"not-found"}' }, pathname);
    }
    const expected = await state(query({ sessionID: "ses_ok" }));
    assert.deepEqual(await state(query({ sessionID: "ses_ok", name: "prd.md", task: "12-27-other", foo: "bar" })), expected);
    assert.equal((await call(port, "/health", { params: { token: "x", directory: "y" } })).status, 200);
  });

  await t.test("/artifact: a task doc's content and relative path", async () => {
    ok(await artifact(query({ task: "12-27-demo", name: "prd.md" })), {
      name: "prd.md",
      path: ".bonsai/tasks/12-27-demo/prd.md",
      content: PRD,
    });
    ok(await artifact(query({ task: "12-27-demo", name: "implement.md", sessionID: "ignored" })), {
      name: "implement.md",
      path: ".bonsai/tasks/12-27-demo/implement.md",
      content: "# Implement\n",
    });
  });

  await t.test("/artifact: a missing file is 404", async () => {
    for (const params of [
      { task: "12-27-demo", name: "design.md" },
      { task: "12-27-empty", name: "prd.md" },
      { task: "12-27-other", name: "prd.md" },
      { task: "12-27-gone", name: "prd.md" },
    ]) {
      assert.deepEqual(await artifact(query(params)), { status: 404, body: { error: "not-found" }, text: '{"error":"not-found"}' }, JSON.stringify(params));
    }
  });

  await t.test("/artifact: anything but a plain task directory and one of the three names is 400", async () => {
    for (const params of [
      { task: "12-27-demo", name: "README.md" },
      { task: "12-27-demo", name: "task.json" },
      { task: "12-27-demo", name: "../12-27-demo/prd.md" },
      { task: "12-27-demo", name: "prd.md\0" },
      { task: "12-27-demo" },
      { task: "archive", name: "prd.md" },
      { task: "..", name: "prd.md" },
      { task: "../12-27-demo", name: "prd.md" },
      { task: "archive/2026-11/11-30-old", name: "prd.md" },
      { task: "12-27-demo\\prd.md", name: "prd.md" },
      { name: "prd.md" },
      { directory: "relative", task: "12-27-demo", name: "prd.md" },
      { directory: "", task: "12-27-demo", name: "prd.md" },
      { task: "12-27-demo", name: "prd.md" },
    ]) {
      const bad = await call(port, "/artifact", { params });
      assert.deepEqual(bad, { status: 400, body: { error: "bad-request" }, text: '{"error":"bad-request"}' }, JSON.stringify(params));
    }
  });

  await t.test("/artifact: too large a file is 413, at the limit it is served", async () => {
    const big = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-big-"));
    cleanups.push(() => rmSync(big, { recursive: true, force: true }));
    const file = path.join(big, ".bonsai", "tasks", "12-27-big", "prd.md");
    const at = (content) => artifact({ directory: big, task: "12-27-big", name: "prd.md" });

    write(file, "a".repeat(2_000_001)); // one byte a unit: one over
    assert.deepEqual(await at(), { status: 413, body: { error: "file-too-large" }, text: '{"error":"file-too-large"}' });
    write(file, "🌳".repeat(1_000_001)); // 4,000,004 bytes, 2,000,002 units: over in both
    assert.equal((await at()).status, 413);
    write(file, "中".repeat(2_000_001)); // 6,000,003 bytes, 2,000,001 units: three bytes a unit, past the byte rule and over in units too
    assert.equal((await at()).status, 413);

    write(file, "a".repeat(2_000_000));
    const limit = await at();
    assert.equal(limit.status, 200);
    assert.equal(limit.body.content.length, 2_000_000);
    write(file, "🌳".repeat(1_000_000)); // 4,000,000 bytes, 2,000,000 units: at the ceiling
    const wide = await at();
    assert.equal(wide.status, 200);
    assert.equal(wide.body.content.length, 2_000_000);
    write(file, "中".repeat(1_400_000)); // 4,200,000 bytes and 1,400,000 units: the ceiling is in units, not bytes
    const cjk = await at();
    assert.equal(cjk.status, 200);
    assert.equal(cjk.body.content.length, 1_400_000);
  });

  // --- watching ------------------------------------------------------------

  // Performs a change and waits for the one emit it must cause, checking the
  // call as OpenChamber would see it. The pause first lets a previous change's
  // last event land, so the count starts clean. to is the host the service
  // that watches directory reports to — the one service, except in the test
  // that starts another.
  const expectEmit = async (action, directory = root, to = host) => {
    await sleep(300);
    const before = to.calls.length;
    await action();
    await to.waitFor(before + 1);
    const last = to.calls.at(-1);
    assert.equal(last.url, "/service/call");
    assert.equal(last.method, "panels.emit");
    assert.deepEqual(last.input, { topic: "bonsai/changed", data: { directory } });
    assert.equal(last.authorization, `Bearer ${TOKEN}`);
    return to.calls.length - before;
  };

  await t.test("a task.json rewrite is emitted, and /state shows it", async () => {
    await expectEmit(() =>
      write(
        path.join(demo, "task.json"),
        json({ status: "reviewing", title: "Demo task", base: SHA, branch: "demo-branch", worktree: "../demo-wt" }),
      ),
    );
    const snapshot = await state(query({ sessionID: "ses_ok" }));
    assert.equal(snapshot.task.status, "reviewing");
    assert.deepEqual(snapshot.tasks, unfinished(true, "reviewing", "ses_ok"));
  });

  await t.test("a task doc added, rewritten, and removed is emitted each time", async () => {
    await expectEmit(() => write(path.join(demo, "design.md"), "# Design\n"));
    assert.deepEqual(
      (await state(query({ sessionID: "ses_ok" }))).task.artifacts.map((a) => a.name),
      ["prd.md", "design.md", "implement.md"],
    );
    await expectEmit(() => write(path.join(demo, "design.md"), "# Design, revised\n"));
    assert.equal((await artifact(query({ task: "12-27-demo", name: "design.md" }))).body.content, "# Design, revised\n");
    await expectEmit(() => rmSync(path.join(demo, "design.md")));
    assert.deepEqual(
      (await state(query({ sessionID: "ses_ok" }))).task.artifacts.map((a) => a.name),
      ["prd.md", "implement.md"],
    );
  });

  await t.test("a new task directory is emitted, and listed", async () => {
    await expectEmit(() => write(path.join(root, ".bonsai", "tasks", "12-27-new", "task.json"), json({ status: "planning", title: "New task" })));
    assert.deepEqual(
      (await state(query({ sessionID: "ses_ok" }))).tasks.map((task) => task.dir),
      ["12-27-demo", "12-27-new", "12-27-other"],
    );
  });

  await t.test("a binding record written and removed is emitted, and the binding follows", async () => {
    await expectEmit(() => write(path.join(sessions, "opencode-ses_new.json"), json({ task: "12-27-new" })));
    assert.deepEqual((await state(query({ sessionID: "ses_new" }))).binding, { task: "12-27-new" });
    const bound = (await state(query({ sessionID: "ses_new" }))).tasks.find((task) => task.dir === "12-27-new");
    assert.equal(bound.bound, true);
    assert.deepEqual(bound.platforms, [platformGroup("opencode", "OpenCode", [sessionEntry("ses_new", true)])]);
    await expectEmit(() => rmSync(path.join(sessions, "opencode-ses_new.json")));
    assert.equal((await state(query({ sessionID: "ses_new" }))).binding, null);
    assert.deepEqual(
      (await state(query({ sessionID: "ses_new" }))).tasks.find((task) => task.dir === "12-27-new").platforms,
      [],
    );
  });

  await t.test("finishing a task — archived and unbound — is emitted once the move is done", async () => {
    await expectEmit(() => {
      mkdirSync(path.join(root, ".bonsai", "tasks", "archive", "2026-12"), { recursive: true });
      renameSync(path.join(root, ".bonsai", "tasks", "12-27-new"), path.join(root, ".bonsai", "tasks", "archive", "2026-12", "12-27-new"));
    });
    assert.deepEqual(
      (await state(query({ sessionID: "ses_ok" }))).tasks.map((task) => task.dir),
      ["12-27-demo", "12-27-other"],
    );
  });

  await t.test("a burst of changes is one emit, or a few — never one per write", async () => {
    const file = path.join(demo, "implement.md");
    await sleep(300);
    const before = host.calls.length;
    for (let i = 0; i < 6; i++) {
      write(file, `# Implement\n\nline ${i}\n`);
    }
    await host.waitFor(before + 1);
    await sleep(400);
    const emits = host.calls.length - before;
    assert.ok(emits >= 1 && emits < 6, `${emits} emits for six writes`);
    assert.equal((await artifact(query({ task: "12-27-demo", name: "implement.md" }))).body.content, "# Implement\n\nline 5\n");
  });

  await t.test("a change outside .bonsai is not emitted", async () => {
    await sleep(300);
    const before = host.calls.length;
    write(path.join(root, "README.md"), "# demo, edited\n");
    mkdirSync(path.join(root, "src"));
    write(path.join(root, "src", "index.js"), "");
    await sleep(500);
    assert.equal(host.calls.length, before);
  });

  await t.test("every call the host received was a bonsai/changed emit for this project", async () => {
    assert.ok(host.calls.length >= 8);
    for (const call of host.calls) {
      assert.equal(call.method, "panels.emit");
      assert.deepEqual(call.input, { topic: "bonsai/changed", data: { directory: root } });
      assert.equal(call.authorization, `Bearer ${TOKEN}`);
    }
  });

  await t.test(".bonsai appearing later is emitted, and the project turns into a Bonsai project", async () => {
    const late = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-late-"));
    cleanups.push(() => rmSync(late, { recursive: true, force: true }));
    assert.equal((await state({ directory: late })).project, false);
    await expectEmit(() => write(path.join(late, ".bonsai", "tasks", "12-27-late", "task.json"), json({ status: "planning", title: "Late" })), late);
    const snapshot = await state({ directory: late, sessionID: "ses_late" });
    assert.equal(snapshot.project, true);
    assert.deepEqual(snapshot.tasks, [{ dir: "12-27-late", title: "Late", status: "planning", bound: false, platforms: [] }]);
    await expectEmit(() => write(path.join(late, ".bonsai", ".runtime", "sessions", "opencode-ses_late.json"), json({ task: "12-27-late" })), late);
    assert.deepEqual((await state({ directory: late, sessionID: "ses_late" })).binding, { task: "12-27-late" });
  });

  await t.test(".bonsai removed is emitted, and the project is no longer a Bonsai project", { skip: process.platform === "win32" && "a watched directory cannot be removed on Windows" }, async () => {
    const gone = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-gone-"));
    cleanups.push(() => rmSync(gone, { recursive: true, force: true }));
    write(path.join(gone, ".bonsai", "tasks", "12-27-gone", "task.json"), json({ status: "planning", title: "Gone" }));
    assert.equal((await state({ directory: gone })).project, true);
    await expectEmit(() => rmSync(path.join(gone, ".bonsai"), { recursive: true }), gone);
    assert.equal((await state({ directory: gone })).project, false);
  });

  await t.test("where recursive fs.watch is unavailable, the fallback watchers are set up again after every event", async () => {
    // A second service, preloaded to refuse every recursive watch as a platform
    // without the feature does, on a project of one task and no .runtime yet,
    // so that a task directory, the sessions directory, and a record all
    // arrive after the watch began. Its own host keeps its emits apart.
    const fallbackHost = await fakeHost(cleanups);
    const fallbackRoot = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-fallback-"));
    cleanups.push(() => rmSync(fallbackRoot, { recursive: true, force: true }));
    const demoDir = path.join(fallbackRoot, ".bonsai", "tasks", "12-27-demo");
    write(path.join(demoDir, "task.json"), json({ status: "planning", title: "Demo task" }));
    const fallbackPort = await freePort();
    const fallback = spawnService(
      cleanups,
      { OPENCHAMBER_SERVICE_PORT: String(fallbackPort), OPENCHAMBER_SERVICE_TOKEN: TOKEN, OPENCHAMBER_HOST_CALLBACK_URL: fallbackHost.url },
      ["--require", noRecursiveWatch],
    );
    await whenListening(fallbackPort, fallback);
    const fallbackState = (params = {}) => call(fallbackPort, "/state", { params: { directory: fallbackRoot, ...params } }).then((r) => r.body);
    const emit = (action) => expectEmit(action, fallbackRoot, fallbackHost);

    // The service asked for a recursive watch, and was refused: what follows
    // is the fallback path, not the recursive one passing in its stead. The
    // refusal is read from stderr, which can arrive after the answer.
    await fallbackState();
    for (const deadline = Date.now() + 2000; !/no-recursive-watch: refused a recursive watch/.test(fallback.output()); ) {
      assert.ok(Date.now() < deadline, `the preload never refused a recursive watch:\n${fallback.output()}`);
      await sleep(20);
    }

    // Two rewrites in a row: the second is heard only if the first event led
    // to the watchers being set up again, not taken down for good.
    await emit(() => write(path.join(demoDir, "task.json"), json({ status: "coding", title: "Demo task" })));
    await emit(() => write(path.join(demoDir, "task.json"), json({ status: "reviewing", title: "Demo task" })));
    assert.deepEqual((await fallbackState()).tasks, [
      { dir: "12-27-demo", title: "Demo task", status: "reviewing", bound: false, platforms: [] },
    ]);

    // A task directory that appears is watched from then on: a change to its
    // task.json later is heard.
    const newDir = path.join(fallbackRoot, ".bonsai", "tasks", "12-27-new");
    await emit(() => write(path.join(newDir, "task.json"), json({ status: "planning", title: "New task" })));
    await emit(() => write(path.join(newDir, "task.json"), json({ status: "coding", title: "New task" })));
    assert.deepEqual(
      (await fallbackState()).tasks.map((task) => [task.dir, task.status]),
      [
        ["12-27-demo", "reviewing"],
        ["12-27-new", "coding"],
      ],
    );

    // The sessions directory appears together with the first record: that is
    // heard too, and the binding follows.
    await emit(() => write(path.join(fallbackRoot, ".bonsai", ".runtime", "sessions", "opencode-ses_fallback.json"), json({ task: "12-27-new" })));
    assert.deepEqual((await fallbackState({ sessionID: "ses_fallback" })).binding, { task: "12-27-new" });

    for (const received of fallbackHost.calls) assert.deepEqual(received.input, { topic: "bonsai/changed", data: { directory: fallbackRoot } });
  });

  // --- platform badges ----------------------------------------------------

  await t.test("/state: platforms group bound sessions in fixed order, count repeats, mark current, and ignore record-shaped directories", async () => {
    const multi = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-platforms-"));
    cleanups.push(() => rmSync(multi, { recursive: true, force: true }));
    const multiTasks = path.join(multi, ".bonsai", "tasks");
    const multiSessions = path.join(multi, ".bonsai", ".runtime", "sessions");
    write(path.join(multiTasks, "12-27-multi", "task.json"), json({ status: "coding", title: "Multi task" }));
    write(path.join(multiTasks, "12-27-other", "task.json"), json({ status: "planning", title: "Other task" }));
    write(path.join(multiTasks, "12-27-done", "task.json"), json({ status: "finished", title: "Done task" }));
    write(path.join(multiTasks, "12-27-broken", "task.json"), "{ not json\n");
    write(path.join(multiSessions, "opencode-op2.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "opencode-op1.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "op1.json"), json({ task: "12-27-other" }));
    write(path.join(multiSessions, "claude-cl-1.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "zcode-z-1.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "mcode-m-1.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "workbuddy-wb-1.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "ses_anon-2.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "opencode-other.json"), json({ task: "12-27-other" }));
    write(path.join(multiSessions, "opencode-bad.json"), "{ not json\n");
    write(path.join(multiSessions, "bad.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "opencode-stale.json"), json({ task: "12-27-gone" }));
    write(path.join(multiSessions, "stale.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "opencode-done.json"), json({ task: "12-27-done" }));
    write(path.join(multiSessions, "done.json"), json({ task: "12-27-multi" }));
    write(path.join(multiSessions, "opencode-brokentask.json"), json({ task: "12-27-broken" }));
    mkdirSync(path.join(multiSessions, "foo.json"));
    mkdirSync(path.join(multiSessions, "ses_dir.json"));

    const before = tree(multi);
    const snapshot = await state({ directory: multi, sessionID: "op1" });
    assert.equal(snapshot.project, true);
    assert.deepEqual(snapshot.binding, { task: "12-27-multi" });
    assert.deepEqual(snapshot.tasks, [
      {
        dir: "12-27-multi",
        title: "Multi task",
        status: "coding",
        bound: true,
        platforms: [
          platformGroup("claude", "Claude Code", [sessionEntry("cl-1")]),
          platformGroup("opencode", "OpenCode", [sessionEntry("op1", true), sessionEntry("op2")]),
          platformGroup("zcode", "ZCode", [sessionEntry("z-1")]),
          platformGroup("mcode", "MCode", [sessionEntry("m-1")]),
          platformGroup("workbuddy", "WorkBuddy", [sessionEntry("wb-1")]),
          platformGroup("unknown", "Unknown", [sessionEntry("ses_anon-2")]),
        ],
      },
      {
        dir: "12-27-other",
        title: "Other task",
        status: "planning",
        bound: false,
        platforms: [platformGroup("opencode", "OpenCode", [sessionEntry("other")])],
      },
    ]);
    const anonymous = await state({ directory: multi, sessionID: "" });
    assert.equal(anonymous.binding, null);
    assert.equal(anonymous.task, null);
    assert.deepEqual(
      anonymous.tasks[0].platforms.find((group) => group.platform === "opencode").sessions,
      [sessionEntry("op1"), sessionEntry("op2")],
    );
    assert.deepEqual(tree(multi), before);
  });

  await t.test("binding records added, changed, and removed are emitted and /state platforms follow", async () => {
    const recordRoot = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-records-"));
    cleanups.push(() => rmSync(recordRoot, { recursive: true, force: true }));
    const recTasks = path.join(recordRoot, ".bonsai", "tasks");
    const recSessions = path.join(recordRoot, ".bonsai", ".runtime", "sessions");
    write(path.join(recTasks, "12-27-rec", "task.json"), json({ status: "planning", title: "Rec" }));
    write(path.join(recTasks, "12-27-rec2", "task.json"), json({ status: "coding", title: "Rec two" }));
    const recState = (sessionID) => state({ directory: recordRoot, sessionID });
    const emptyRecTasks = [
      { dir: "12-27-rec", title: "Rec", status: "planning", bound: false, platforms: [] },
      { dir: "12-27-rec2", title: "Rec two", status: "coding", bound: false, platforms: [] },
    ];
    assert.deepEqual((await recState("ses_r1")).tasks, emptyRecTasks);

    await expectEmit(() => write(path.join(recSessions, "opencode-ses_r1.json"), json({ task: "12-27-rec" })), recordRoot);
    assert.deepEqual((await recState("ses_r1")).tasks, [
      {
        dir: "12-27-rec",
        title: "Rec",
        status: "planning",
        bound: true,
        platforms: [platformGroup("opencode", "OpenCode", [sessionEntry("ses_r1", true)])],
      },
      emptyRecTasks[1],
    ]);

    await expectEmit(() => write(path.join(recSessions, "zcode-ses_r2.json"), json({ task: "12-27-rec" })), recordRoot);
    assert.deepEqual((await recState("ses_r1")).tasks[0].platforms, [
      platformGroup("opencode", "OpenCode", [sessionEntry("ses_r1", true)]),
      platformGroup("zcode", "ZCode", [sessionEntry("ses_r2")]),
    ]);

    await expectEmit(() => write(path.join(recSessions, "opencode-ses_r1.json"), json({ task: "12-27-rec2" })), recordRoot);
    const moved = await recState("ses_r1");
    assert.deepEqual(moved.binding, { task: "12-27-rec2" });
    assert.deepEqual(moved.tasks, [
      {
        dir: "12-27-rec",
        title: "Rec",
        status: "planning",
        bound: false,
        platforms: [platformGroup("zcode", "ZCode", [sessionEntry("ses_r2")])],
      },
      {
        dir: "12-27-rec2",
        title: "Rec two",
        status: "coding",
        bound: true,
        platforms: [platformGroup("opencode", "OpenCode", [sessionEntry("ses_r1", true)])],
      },
    ]);

    await expectEmit(() => rmSync(path.join(recSessions, "zcode-ses_r2.json")), recordRoot);
    assert.deepEqual((await recState("ses_r1")).tasks[0].platforms, []);

    await expectEmit(() => rmSync(path.join(recSessions, "opencode-ses_r1.json")), recordRoot);
    const unbound = await recState("ses_r1");
    assert.equal(unbound.binding, null);
    assert.deepEqual(unbound.tasks.map((task) => task.platforms), [[], []]);
  });
});
