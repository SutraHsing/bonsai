import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const npmDir = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const shimSource = path.join(npmDir, "bonsai-do", "bin", "bonsai.js");
const plat = process.platform === "win32" ? "windows" : process.platform;
const platform = `${plat}-${process.arch}`;

function setup(t) {
  const root = mkdtempSync(path.join(os.tmpdir(), "bonsai-shim-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const shim = path.join(root, "node_modules", "bonsai-do", "bin", "bonsai.js");
  mkdirSync(path.dirname(shim), { recursive: true });
  cpSync(shimSource, shim);
  return { root, shim };
}

function installPlatform(root) {
  const dir = path.join(root, "node_modules", `bonsai-do-${platform}`);
  mkdirSync(path.join(dir, "bin"), { recursive: true });
  writeFileSync(
    path.join(dir, "package.json"),
    JSON.stringify({ name: `bonsai-do-${platform}`, version: "0.0.0" }),
  );
  const bin = path.join(dir, "bin", process.platform === "win32" ? "bonsai.exe" : "bonsai");
  writeFileSync(bin, '#!/bin/sh\nfor a in "$@"; do printf \'%s\\n\' "$a"; done\nexit 7\n');
  chmodSync(bin, 0o755);
}

test(
  "forwards arguments and exits with the binary's code",
  { skip: process.platform === "win32" },
  (t) => {
    const { root, shim } = setup(t);
    installPlatform(root);
    const res = spawnSync(process.execPath, [shim, "task", "list", "two words"], { encoding: "utf8" });
    assert.equal(res.status, 7);
    assert.equal(res.stdout, "task\nlist\ntwo words\n");
    assert.equal(res.stderr, "");
  },
);

test("explains how to install from source when the platform package is missing", (t) => {
  const { shim } = setup(t);
  const res = spawnSync(process.execPath, [shim, "--version"], { encoding: "utf8" });
  assert.equal(res.status, 1);
  assert.match(res.stderr, new RegExp(`bonsai-do-${plat}-${process.arch}`));
  assert.match(res.stderr, /go install github\.com\/SutraHsing\/bonsai\/cmd\/bonsai@latest/);
  assert.equal(res.stdout, "");
});

test("on Windows the shim looks up the windows package name", (t) => {
  const { shim } = setup(t);
  const code = `Object.defineProperty(process, "platform", { value: "win32" }); require(${JSON.stringify(shim)});`;
  const res = spawnSync(process.execPath, ["-e", code], { encoding: "utf8" });
  assert.equal(res.status, 1);
  assert.match(res.stderr, new RegExp(`bonsai-do-windows-${process.arch}`));
});
