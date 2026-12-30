import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawn } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";

// The launcher as ZCode runs it: a built bonsai binary first on PATH, the
// plugin's server.mjs as the entry, and the protocol on the inherited stdio.
// A temporary project directory is the working directory, so the server
// serves that project.

const extension = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const repo = path.dirname(path.dirname(extension)); // extensions/zcode → the repository root
const server = path.join(extension, "bonsai", "server.mjs");
const READ_TIMEOUT = 5000;

// go build -o uses the name as given, and Windows executes only through an
// extension.
const exe = process.platform === "win32" ? ".exe" : "";

// Builds the bonsai binary from this repository into a fresh directory, so
// the test runs the current code rather than whatever an installed bonsai
// happens to be.
async function buildBinary(t) {
  const dir = mkdtempSync(path.join(os.tmpdir(), "bonsai-zcode-bin-"));
  await new Promise((resolve, reject) => {
    execFile("go", ["build", "-o", path.join(dir, `bonsai${exe}`), "./cmd/bonsai"], { cwd: repo }, (error, _out, stderr) => {
      if (error) reject(new Error(stderr || error.message));
      else resolve();
    });
  });
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function startLauncher(t, binDir, cwd) {
  const child = spawn(process.execPath, [server], {
    cwd,
    env: { ...process.env, PATH: `${binDir}${path.delimiter}${process.env.PATH ?? ""}` },
    stdio: ["pipe", "pipe", "pipe"],
  });
  const queue = [];
  const waiters = [];
  let buffer = "";
  child.stdout.on("data", (chunk) => {
    buffer += chunk;
    let index;
    while ((index = buffer.indexOf("\n")) >= 0) {
      const line = buffer.slice(0, index);
      buffer = buffer.slice(index + 1);
      if (waiters.length > 0) waiters.shift()(line);
      else queue.push(line);
    }
  });
  let stderr = "";
  child.stderr.on("data", (chunk) => {
    stderr += chunk;
  });
  const exited = new Promise((resolve) => child.on("exit", (code, signal) => resolve({ code, signal })));
  t.after(async () => {
    if (child.exitCode === null && child.signalCode === null) {
      child.stdin.end(); // the binary's stdin ends, so it exits cleanly
      await Promise.race([exited, new Promise((resolve) => setTimeout(resolve, 2000))]);
      if (child.exitCode === null && child.signalCode === null) child.kill();
    }
  });
  return {
    writeLine(value) {
      child.stdin.write(`${JSON.stringify(value)}\n`);
    },
    readLine(within = READ_TIMEOUT) {
      return new Promise((resolve, reject) => {
        if (queue.length > 0) return resolve(queue.shift());
        const timer = setTimeout(() => {
          waiters.splice(waiters.indexOf(resolver), 1);
          reject(new Error(`no line arrived within ${within} ms; stderr: ${stderr}`));
        }, within);
        const resolver = (line) => {
          clearTimeout(timer);
          resolve(line);
        };
        waiters.push(resolver);
      });
    },
    stderr: () => stderr,
    exited,
    child,
  };
}

function writeProject(t) {
  const root = mkdtempSync(path.join(os.tmpdir(), "bonsai-zcode-project-"));
  mkdirSync(path.join(root, ".bonsai", "tasks", "demo"), { recursive: true });
  mkdirSync(path.join(root, ".bonsai", ".runtime", "sessions"), { recursive: true });
  writeFileSync(path.join(root, ".bonsai", "tasks", "demo", "task.json"), `${JSON.stringify({ status: "reviewing", title: "Demo", base: "0123456789abcdef" }, null, 2)}\n`);
  writeFileSync(path.join(root, ".bonsai", ".runtime", "sessions", "zcode-s1.json"), `${JSON.stringify({ task: "demo" }, null, 2)}\n`);
  t.after(() => rmSync(root, { recursive: true, force: true }));
  return root;
}

test("the launcher starts bonsai mcp: initialize, the page, the state, and change notifications", async (t) => {
  const binDir = await buildBinary(t);
  const project = writeProject(t);
  const h = startLauncher(t, binDir, project);

  h.writeLine({ jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2025-11-25" } });
  const init = JSON.parse(await h.readLine());
  assert.equal(init.result.serverInfo.name, "bonsai", "the answer comes from bonsai mcp");

  h.writeLine({ jsonrpc: "2.0", method: "notifications/initialized" });

  // The page resource is the committed panel.html, passed by the launcher,
  // with the sandbox permission the page's Copy buttons need declared on the
  // content item.
  h.writeLine({ jsonrpc: "2.0", id: 2, method: "resources/read", params: { uri: "ui://bonsai/panel.html" } });
  const page = JSON.parse(await h.readLine());
  const committed = readFileSync(path.join(extension, "bonsai", "panel.html"), "utf8");
  assert.equal(page.result.contents[0].text, committed);
  assert.deepEqual(page.result.contents[0]._meta, { ui: { permissions: { clipboardWrite: {} } } });

  // The state of the project the server was started in, for the session the
  // harness names in _meta — as ZCode does for the page's tool calls.
  h.writeLine({ jsonrpc: "2.0", id: 3, method: "tools/call", params: { name: "bonsai_state", arguments: {}, _meta: { session_id: "s1" } } });
  const state = JSON.parse(await h.readLine());
  assert.equal(state.result.structuredContent.binding.task, "demo");

  // A change after subscribing is heard of, and only once.
  h.writeLine({ jsonrpc: "2.0", id: 4, method: "resources/subscribe", params: { uri: "ui://bonsai/state" } });
  const subscribed = JSON.parse(await h.readLine());
  assert.equal(subscribed.id, 4);

  writeFileSync(path.join(project, ".bonsai", "tasks", "demo", "task.json"), `${JSON.stringify({ status: "finishing", title: "Demo" }, null, 2)}\n`);
  const notification = JSON.parse(await h.readLine(3000));
  assert.equal(notification.method, "notifications/resources/updated");
  assert.equal(notification.params.uri, "ui://bonsai/state");

  // After unsubscribing, a change says nothing: the next line is the ping's
  // own reply, not a notification.
  h.writeLine({ jsonrpc: "2.0", id: 5, method: "resources/unsubscribe", params: { uri: "ui://bonsai/state" } });
  await h.readLine();
  writeFileSync(path.join(project, ".bonsai", "tasks", "demo", "task.json"), `${JSON.stringify({ status: "finished", title: "Demo" }, null, 2)}\n`);
  h.writeLine({ jsonrpc: "2.0", id: 6, method: "ping", params: {} });
  const ping = JSON.parse(await h.readLine(2000));
  assert.equal(ping.id, 6, "no notification arrived before the ping's reply");

  // The launcher's exit is the binary's: stdin's end ends both at 0.
  h.child.stdin.end();
  const { code } = await h.exited;
  assert.equal(code, 0);
});

test("without bonsai on PATH the launcher says so and exits 127", async (t) => {
  const emptyDir = mkdtempSync(path.join(os.tmpdir(), "bonsai-zcode-nopath-"));
  t.after(() => rmSync(emptyDir, { recursive: true, force: true }));
  const child = spawn(process.execPath, [server], {
    env: { ...process.env, PATH: emptyDir },
    stdio: ["ignore", "ignore", "pipe"],
  });
  let stderr = "";
  child.stderr.on("data", (chunk) => {
    stderr += chunk;
  });
  const { code } = await new Promise((resolve) => child.on("exit", (code, signal) => resolve({ code, signal })));
  assert.equal(code, 127);
  assert.match(stderr, /bonsai/);
});
