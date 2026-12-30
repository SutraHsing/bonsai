import assert from "node:assert/strict";
import { spawn, execFile } from "node:child_process";
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

// Runs the committed service bundle as OpenChamber would: with a port, a
// token, and a callback URL that here is a fake host recording what the
// service emits. The service reads nothing itself — it starts `bonsai mcp`
// subprocesses — so the binary is built from this repository into a temporary
// directory and put first on the service's PATH, and a spawn-counting wrapper
// stands in for it where the test needs to see which subprocesses were
// started. Nothing from node_modules — the bundle has the SDK in it.
const extension = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const repo = path.dirname(path.dirname(extension));
const serviceMain = path.join(extension, "service", "main.js");
const TOKEN = "bonsai-test-token";
const SHA = "0123456789abcdef0123456789abcdef01234567";
const PRD = "# PRD — Demo\n\nText with unicode: 任务 🌳\n";
const byName = (a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0);
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
// go build -o uses the name as given, and Windows executes only through an
// extension.
const exe = process.platform === "win32" ? ".exe" : "";

function write(file, content) {
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, content);
}

// task.json and a binding record as bonsai writes them: indented, newline-ended.
const json = (value) => `${JSON.stringify(value, null, 2)}\n`;

// Builds the bonsai binary, and beside it the spawn-counting wrapper that
// takes its place on PATH: a Go program that logs its arguments and runs the
// real binary, relaying stdio through its own pipes, so a wrapper the service
// kills takes the real subprocess down with it — the relay's ends close, and
// bonsai mcp exits at stdin's end or on a failed write.
async function buildBonsai(t) {
  const dir = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-bin-"));
  // Killing the service leaves its wrappers and their bonsai children to end
  // on their own once their stdin closes, and Windows refuses to unlink an
  // executable that is still running; retry the removal while they finish.
  t.after(() => rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 }));
  const real = path.join(dir, "real", `bonsai${exe}`);
  await new Promise((resolve, reject) => {
    execFile("go", ["build", "-o", real, "./cmd/bonsai"], { cwd: repo }, (error, _out, stderr) => {
      if (error) reject(new Error(stderr || error.message));
      else resolve();
    });
  });
  const binDir = path.join(dir, "bin");
  mkdirSync(binDir, { recursive: true });
  const log = path.join(dir, "spawns.log");
  write(
    path.join(dir, "wrapper.go"),
    `package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if p := os.Getenv("BONSAI_WRAPPER_LOG"); p != "" {
		if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(f, strings.Join(os.Args[1:], " "))
			f.Close()
		}
	}
	cmd := exec.Command(os.Getenv("BONSAI_REAL"), os.Args[1:]...)
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		os.Exit(1)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		os.Exit(1)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdinR, stdoutW, os.Stderr
	if err := cmd.Start(); err != nil {
		os.Exit(1)
	}
	stdinR.Close()
	stdoutW.Close()
	go func() { _, _ = io.Copy(stdinW, os.Stdin); stdinW.Close() }()
	go func() { _, _ = io.Copy(os.Stdout, stdoutR) }()
	err = cmd.Wait()
	if ee, ok := err.(*exec.ExitError); ok {
		os.Exit(ee.ExitCode())
	}
	if err != nil {
		os.Exit(1)
	}
}
`,
  );
  await new Promise((resolve, reject) => {
    execFile("go", ["build", "-o", path.join(binDir, `bonsai${exe}`), "wrapper.go"], { cwd: dir }, (error, _out, stderr) => {
      if (error) reject(new Error(stderr || error.message));
      else resolve();
    });
  });
  return { binDir, real, log };
}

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
        // Resolves once `count` calls arrived; a service that never emits
        // fails the test instead of hanging.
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

function spawnService(cleanups, env) {
  const child = spawn(process.execPath, [serviceMain], { env: { ...process.env, ...env }, stdio: ["ignore", "pipe", "pipe"] });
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

// A project with a Bonsai layout: one bound task past planning, a second task,
// a finished one, a broken one, an empty one, an archived one, and a record
// for every binding situation the snapshot has to tell apart.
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

// Every file under root, to prove a read left the disk as it found it.
function tree(root) {
  const out = [];
  const walk = (dir, rel) => {
    for (const entry of readdirSync(dir, { withFileTypes: true }).sort(byName)) {
      const name = rel ? `${rel}/${entry.name}` : entry.name;
      if (entry.isDirectory()) {
        out.push(`${name}/`);
        walk(path.join(dir, entry.name), name);
      } else {
        out.push(name);
      }
    }
  };
  walk(root, "");
  return out;
}

// The answer bonsai_state gives, straight from the binary over the protocol —
// what the service's /state must return unchanged.
async function bonsaiState(real, directory, sessionID) {
  const child = spawn(real, ["mcp", "--directory", directory], { stdio: ["pipe", "pipe", "ignore"] });
  const lines = [];
  let buffer = "";
  let wake = null;
  child.stdout.on("data", (chunk) => {
    buffer += chunk;
    let index;
    while ((index = buffer.indexOf("\n")) >= 0) {
      const line = buffer.slice(0, index);
      buffer = buffer.slice(index + 1);
      if (wake !== null) {
        const resolver = wake;
        wake = null;
        resolver(line);
      } else {
        lines.push(line);
      }
    }
  });
  const readLine = (within = 5000) =>
    new Promise((resolve, reject) => {
      if (lines.length > 0) return resolve(lines.shift());
      const timer = setTimeout(() => {
        wake = null;
        reject(new Error("no reply from the binary"));
      }, within);
      wake = (line) => {
        clearTimeout(timer);
        resolve(line);
      };
    });
  child.stdin.write(`${JSON.stringify({ jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2025-06-18" } })}\n`);
  await readLine();
  child.stdin.write(`${JSON.stringify({ jsonrpc: "2.0", method: "notifications/initialized" })}\n`);
  child.stdin.write(
    `${JSON.stringify({ jsonrpc: "2.0", id: 2, method: "tools/call", params: { name: "bonsai_state", arguments: {}, _meta: { session_id: sessionID } } })}\n`,
  );
  const reply = JSON.parse(await readLine());
  child.stdin.end();
  await new Promise((resolve) => child.on("exit", resolve));
  return reply.result.structuredContent;
}

test("service", { timeout: 120_000 }, async (t) => {
  const cleanups = [];
  t.after(async () => {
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

  const { binDir, real, log } = await buildBonsai(t);
  const host = await fakeHost(cleanups);
  const root = project(cleanups);
  const port = await freePort();
  const service = spawnService(cleanups, {
    OPENCHAMBER_SERVICE_PORT: String(port),
    OPENCHAMBER_SERVICE_TOKEN: TOKEN,
    OPENCHAMBER_HOST_CALLBACK_URL: host.url,
    PATH: `${binDir}${path.delimiter}${process.env.PATH ?? ""}`,
    BONSAI_REAL: real,
    BONSAI_WRAPPER_LOG: log,
  });
  await whenListening(port, service);

  const state = (params) => call(port, "/state", { params }).then((r) => r.body);
  const query = (params) => ({ directory: root, ...params });

  // Emits are counted per directory: every suite leaves its own projects'
  // emits in the record.
  function emitsFor(directory) {
    return host.calls.filter((c) => c.method === "panels.emit" && c.input?.data?.directory === directory).length;
  }

  async function waitForEmit(directory, from = null) {
    const deadline = Date.now() + 2000;
    for (;;) {
      if (emitsFor(directory) > (from ?? 0)) return;
      assert.ok(Date.now() < deadline, `no bonsai/changed emit for ${directory} within 2s`);
      await sleep(20);
    }
  }

  // The pause first lets a previous change's last event land, so the count
  // starts clean.
  async function expectEmit(action, directory = root) {
    await sleep(300);
    const before = emitsFor(directory);
    await action();
    await waitForEmit(directory, before);
    const last = host.calls.filter((c) => c.input?.data?.directory === directory).at(-1);
    assert.equal(last.method, "panels.emit");
    assert.deepEqual(last.input, { topic: "bonsai/changed", data: { directory } });
    assert.equal(last.authorization, `Bearer ${TOKEN}`);
  }

  await t.test("/health needs the bearer token", async () => {
    assert.deepEqual(await call(port, "/health"), { status: 200, body: { ok: true }, text: '{"ok":true}' });
    assert.deepEqual((await call(port, "/health", { token: null })).body, { error: "unauthorized" });
    assert.equal((await call(port, "/health", { token: null })).status, 401);
    assert.deepEqual(await call(port, "/health", { token: "wrong" }), { status: 401, body: { error: "unauthorized" }, text: '{"error":"unauthorized"}' });
    assert.equal((await call(port, "/state?directory=/nowhere", { token: null })).status, 401);
    assert.equal((await call(port, "/artifact?directory=/nowhere", { token: null })).status, 401);
  });

  await t.test("/state answers what bonsai_state answers, for the same project and session", async () => {
    const direct = await bonsaiState(real, root, "ses_ok");
    assert.deepEqual(await state(query({ sessionID: "ses_ok" })), direct);
    // Both bindings and both tasks, so the equality is not vacuous.
    assert.equal(direct.binding.task, "12-27-demo");
    assert.equal(direct.tasks.length, 2);
    assert.ok(direct.tasks[0].platforms.length > 0);
    assert.ok(direct.tasks[1].platforms.length > 0);
  });

  await t.test("/state: the bound task carries the track the view draws", async () => {
    const snapshot = await state(query({ sessionID: "ses_ok" }));
    assert.equal(snapshot.task.skill, "bonsai-code");
    assert.deepEqual(
      snapshot.task.stages.map((stage) => stage.state),
      ["passed", "current", "future", "future", "future"],
    );
    assert.equal(snapshot.task.baseShort, SHA.slice(0, 7));
    assert.equal(snapshot.task.worktreePath, path.resolve(root, "../demo-wt"));
    assert.deepEqual(snapshot.binding, { task: "12-27-demo" });
  });

  await t.test("/state: the first existing record wins, and the stale ones bind nobody", async () => {
    const before = tree(root);
    assert.deepEqual((await state(query({ sessionID: "ses_precedence" }))).binding, { task: "12-27-other" });
    assert.deepEqual((await state(query({ sessionID: "ses_zcode" }))).binding, { task: "12-27-demo" });
    for (const sessionID of ["ses_stale", "ses_finished", "ses_brokenrecord", "ses_hidden", "ses x"]) {
      const snapshot = await state(query({ sessionID }));
      assert.equal(snapshot.binding, null, sessionID);
      assert.equal(snapshot.task, null, sessionID);
      assert.equal(snapshot.sessionID, sessionID);
    }
    const missing = await state(query());
    assert.equal(missing.sessionID, "");
    assert.equal(missing.binding, null);
    assert.deepEqual(tree(root), before);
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
    assert.deepEqual(await call(port, "/state", { params: { directory: "relative/path" } }), { status: 400, body: { error: "bad-directory" }, text: '{"error":"bad-directory"}' });
    assert.equal((await call(port, "/state", { method: "POST", params: query({}) })).status, 404);
    assert.equal((await call(port, "/health", { method: "POST" })).status, 404);
    for (const pathname of ["/", "/state/", "/states", "/healthz", "/artifact/x"]) {
      assert.deepEqual(await call(port, pathname), { status: 404, body: { error: "not-found" }, text: '{"error":"not-found"}' }, pathname);
    }
    const expected = await state(query({ sessionID: "ses_ok" }));
    assert.deepEqual(await state(query({ sessionID: "ses_ok", name: "prd.md", task: "12-27-other", foo: "bar" })), expected);
    assert.equal((await call(port, "/health", { params: { token: "x", directory: "y" } })).status, 200);
  });

  await t.test("/state and /artifact: a directory the OS cannot name is 500, and the service lives on", async () => {
    // Absolute by path's rule, but holding a NUL byte: the spawn throws at
    // once rather than failing later, and the service answers like any other
    // failure of its own instead of ending.
    const internal = { status: 500, body: { error: "internal" }, text: '{"error":"internal"}' };
    assert.deepEqual(await call(port, "/state", { params: { directory: "/a\0b" } }), internal);
    assert.deepEqual(await call(port, "/artifact", { params: { directory: "/a\0b", task: "12-27-demo", name: "prd.md" } }), internal);
    assert.equal((await call(port, "/health")).status, 200);
    assert.equal(service.child.exitCode, null);
  });

  await t.test("/artifact serves a doc from a project no /state ever asked about", async () => {
    const artifact = (params) => call(port, "/artifact", { params: { directory: root, ...params } });
    assert.deepEqual(await artifact({ task: "12-27-demo", name: "prd.md" }), {
      status: 200,
      body: { name: "prd.md", path: ".bonsai/tasks/12-27-demo/prd.md", content: PRD },
      text: JSON.stringify({ name: "prd.md", path: ".bonsai/tasks/12-27-demo/prd.md", content: PRD }),
    });
    assert.deepEqual(await artifact({ task: "12-27-demo", name: "implement.md" }), {
      status: 200,
      body: { name: "implement.md", path: ".bonsai/tasks/12-27-demo/implement.md", content: "# Implement\n" },
      text: JSON.stringify({ name: "implement.md", path: ".bonsai/tasks/12-27-demo/implement.md", content: "# Implement\n" }),
    });
  });

  await t.test("/artifact: a missing file is 404, bad arguments 400", async () => {
    const artifact = (params) => call(port, "/artifact", { params: { directory: root, ...params } });
    for (const params of [
      { task: "12-27-demo", name: "design.md" },
      { task: "12-27-empty", name: "prd.md" },
      { task: "12-27-gone", name: "prd.md" },
    ]) {
      assert.deepEqual(await artifact(params), { status: 404, body: { error: "not-found" }, text: '{"error":"not-found"}' }, JSON.stringify(params));
    }
    for (const params of [
      { task: "12-27-demo", name: "README.md" },
      { task: "12-27-demo", name: "task.json" },
      { task: "12-27-demo", name: "../12-27-demo/prd.md" },
      { task: "12-27-demo", name: "prd.md\0" },
      { task: "12-27-demo" },
      { task: "archive", name: "prd.md" },
      { task: "..", name: "prd.md" },
      { task: "../12-27-demo", name: "prd.md" },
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
    const at = () => call(port, "/artifact", { params: { directory: big, task: "12-27-big", name: "prd.md" } });

    write(file, "a".repeat(2_000_001)); // one byte a unit: one over
    assert.deepEqual(await at(), { status: 413, body: { error: "file-too-large" }, text: '{"error":"file-too-large"}' });
    write(file, "a".repeat(2_000_000));
    const limit = await at();
    assert.equal(limit.status, 200);
    assert.equal(limit.body.content.length, 2_000_000);
  });

  await t.test("a task.json rewrite is emitted, and /state shows it", async () => {
    const demo = path.join(root, ".bonsai", "tasks", "12-27-demo");
    await expectEmit(() =>
      write(path.join(demo, "task.json"), json({ status: "reviewing", title: "Demo task", base: SHA, branch: "demo-branch", worktree: "../demo-wt" })),
    );
    const snapshot = await state(query({ sessionID: "ses_ok" }));
    assert.equal(snapshot.task.status, "reviewing");
    assert.equal(snapshot.task.skill, "bonsai-review");
    assert.deepEqual(
      snapshot.tasks.map((task) => [task.dir, task.status]),
      [
        ["12-27-demo", "reviewing"],
        ["12-27-other", "reviewing"],
      ],
    );
  });

  await t.test("a task doc added, rewritten, and removed is emitted each time", async () => {
    const demo = path.join(root, ".bonsai", "tasks", "12-27-demo");
    const artifact = (params) => call(port, "/artifact", { params: { directory: root, ...params } });
    await expectEmit(() => write(path.join(demo, "design.md"), "# Design\n"));
    assert.deepEqual(
      (await state(query({ sessionID: "ses_ok" }))).task.artifacts.map((a) => a.name),
      ["prd.md", "design.md", "implement.md"],
    );
    await expectEmit(() => write(path.join(demo, "design.md"), "# Design, revised\n"));
    assert.equal((await artifact({ task: "12-27-demo", name: "design.md" })).body.content, "# Design, revised\n");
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
    const sessions = path.join(root, ".bonsai", ".runtime", "sessions");
    await expectEmit(() => write(path.join(sessions, "opencode-ses_new.json"), json({ task: "12-27-new" })));
    assert.deepEqual((await state(query({ sessionID: "ses_new" }))).binding, { task: "12-27-new" });
    const bound = (await state(query({ sessionID: "ses_new" }))).tasks.find((task) => task.dir === "12-27-new");
    assert.equal(bound.bound, true);
    assert.deepEqual(bound.platforms, [{ platform: "opencode", label: "OpenCode", sessions: [{ id: "ses_new", current: true }] }]);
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
    const file = path.join(root, ".bonsai", "tasks", "12-27-demo", "implement.md");
    await sleep(300);
    const before = emitsFor(root);
    for (let i = 0; i < 6; i++) {
      write(file, `# Implement\n\nline ${i}\n`);
    }
    await waitForEmit(root, before);
    await sleep(400);
    const emits = emitsFor(root) - before;
    assert.ok(emits >= 1 && emits < 6, `${emits} emits for six writes`);
    assert.equal(
      (await call(port, "/artifact", { params: { directory: root, task: "12-27-demo", name: "implement.md" } })).body.content,
      "# Implement\n\nline 5\n",
    );
  });

  await t.test("a change outside .bonsai is not emitted", async () => {
    await sleep(300);
    const before = emitsFor(root);
    write(path.join(root, "README.md"), "# demo, edited\n");
    mkdirSync(path.join(root, "src"));
    write(path.join(root, "src", "index.js"), "");
    await sleep(500);
    assert.equal(emitsFor(root), before);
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

  await t.test(".bonsai removed is emitted, and the project is no longer a Bonsai project", async () => {
    const gone = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-gone-"));
    cleanups.push(() => rmSync(gone, { recursive: true, force: true }));
    write(path.join(gone, ".bonsai", "tasks", "12-27-gone", "task.json"), json({ status: "planning", title: "Gone" }));
    assert.equal((await state({ directory: gone })).project, true);
    await expectEmit(() => rmSync(path.join(gone, ".bonsai"), { recursive: true }), gone);
    assert.equal((await state({ directory: gone })).project, false);
  });

  await t.test("every call the host received was a bonsai/changed emit, Bearer-tokened", async () => {
    assert.ok(host.calls.length >= 6);
    for (const received of host.calls) {
      assert.equal(received.method, "panels.emit");
      assert.equal(received.input.topic, "bonsai/changed");
      assert.equal(typeof received.input.data.directory, "string");
      assert.equal(received.authorization, `Bearer ${TOKEN}`);
    }
  });

  await t.test("no bonsai on PATH: the subprocess failure says so", async () => {
    const emptyBin = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-emptybin-"));
    cleanups.push(() => rmSync(emptyBin, { recursive: true, force: true }));
    const hostless = await fakeHost(cleanups);
    const missingPort = await freePort();
    const missing = spawnService(cleanups, {
      OPENCHAMBER_SERVICE_PORT: String(missingPort),
      OPENCHAMBER_SERVICE_TOKEN: TOKEN,
      OPENCHAMBER_HOST_CALLBACK_URL: hostless.url,
      PATH: emptyBin,
    });
    await whenListening(missingPort, missing);
    const stateFailure = await call(missingPort, "/state", { params: { directory: root, sessionID: "ses_ok" } });
    assert.deepEqual(stateFailure.body, { error: "bonsai-not-found" });
    assert.equal(stateFailure.status, 500);
    const artifactFailure = await call(missingPort, "/artifact", { params: { directory: root, task: "12-27-demo", name: "prd.md" } });
    assert.deepEqual(artifactFailure.body, { error: "bonsai-not-found" });
  });

  // One subprocess per project directory: the wrapper's log is the count.
  // Counts are taken relative to this test's start — the suites before it
  // spawned their own projects' subprocesses.
  await t.test("a second /state for the same project starts no subprocess, and a dropped one respawns", async () => {
    const spawns = () => readFileSync(log, "utf8").split("\n").filter((line) => line.includes("--directory"));
    const spawnsFor = (directory) => spawns().filter((line) => line.includes(directory)).length;
    const baseline = spawns().length;

    const plainDirs = [];
    for (let i = 1; i <= 32; i++) {
      const dir = mkdtempSync(path.join(os.tmpdir(), `bonsai-openchamber-lru-${i}-`));
      cleanups.push(() => rmSync(dir, { recursive: true, force: true }));
      plainDirs.push(dir);
    }
    for (const dir of plainDirs) {
      assert.equal((await state({ directory: dir })).project, false, dir);
    }
    assert.equal(spawns().length - baseline, 32);
    // The project asked about twice in a row is served by the subprocess it
    // already has.
    await state({ directory: plainDirs[0] });
    assert.equal(spawnsFor(plainDirs[0]), 1, "no second subprocess for the same project");
    assert.equal(spawns().length - baseline, 32);

    // The 33rd project drops the one asked about longest ago — dir 1's re-ask
    // made dir 2 the oldest. Its record is gone, so asking again respawns it.
    const thirtyThird = mkdtempSync(path.join(os.tmpdir(), "bonsai-openchamber-lru-33-"));
    cleanups.push(() => rmSync(thirtyThird, { recursive: true, force: true }));
    assert.equal((await state({ directory: thirtyThird })).project, false);
    assert.equal(spawns().length - baseline, 33);
    await state({ directory: plainDirs[1] });
    assert.equal(spawnsFor(plainDirs[1]), 2, "the dropped project's subprocess is started again on the next question");
    assert.equal(spawns().length - baseline, 34);
    // The respawn itself filled the last slot and dropped the next-oldest
    // project, dir 3 — so asking dir 2 respawns it in turn, while dir 1, asked
    // about moments ago, keeps its subprocess.
    await state({ directory: plainDirs[2] });
    assert.equal(spawnsFor(plainDirs[2]), 2, "the project the respawn dropped respawns in turn");
    assert.equal(spawns().length - baseline, 35);
    await state({ directory: plainDirs[0] });
    assert.equal(spawnsFor(plainDirs[0]), 1, "a project that was not dropped keeps its subprocess");
  });
});
