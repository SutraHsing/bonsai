import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = path.dirname(path.dirname(path.dirname(fileURLToPath(import.meta.url))));
const script = path.join(repoRoot, "npm", "publish.mjs");
const targets = [
  { platform: "darwin-arm64", goos: "darwin", goarch: "arm64", bin: "bonsai", os: "darwin" },
  { platform: "darwin-x64", goos: "darwin", goarch: "amd64", bin: "bonsai", os: "darwin" },
  { platform: "linux-arm64", goos: "linux", goarch: "arm64", bin: "bonsai", os: "linux" },
  { platform: "linux-x64", goos: "linux", goarch: "amd64", bin: "bonsai", os: "linux" },
  { platform: "windows-arm64", goos: "windows", goarch: "arm64", bin: "bonsai.exe", os: "win32" },
  { platform: "windows-x64", goos: "windows", goarch: "amd64", bin: "bonsai.exe", os: "win32" },
];

// Windows has no executable bit: statSync never reports one, and chmodSync only toggles read-only.
const isExecutable = (p) => process.platform === "win32" || Boolean(statSync(p).mode & 0o111);

function fixture(t, skip) {
  const root = mkdtempSync(path.join(os.tmpdir(), "bonsai-publish-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const artifacts = [];
  for (const x of targets) {
    if (skip && skip[0] === x.goos && skip[1] === x.goarch) continue;
    const rel = path.join("dist", `bonsai_${x.goos}_${x.goarch}`, x.bin);
    mkdirSync(path.join(root, path.dirname(rel)), { recursive: true });
    writeFileSync(path.join(root, rel), `binary-${x.goos}-${x.goarch}`);
    artifacts.push({ name: "bonsai", path: rel, goos: x.goos, goarch: x.goarch, type: "Binary" });
  }
  artifacts.push({ name: "checksums.txt", path: "dist/checksums.txt", type: "Checksum" });
  writeFileSync(path.join(root, "dist", "artifacts.json"), JSON.stringify(artifacts));
  return root;
}

function spawnScript(cwd, args, env = process.env) {
  return spawnSync(process.execPath, [script, ...args], { cwd, encoding: "utf8", env });
}

function run(root, ...extra) {
  return spawnScript(root, [
    "--version",
    "v1.2.3",
    "--dist",
    path.join(root, "dist"),
    "--out",
    path.join(root, "out"),
    ...extra,
  ]);
}

function fakeNpm(root, exitOn) {
  const binDir = path.join(root, "fakebin");
  const log = path.join(root, "npm.log");
  mkdirSync(binDir, { recursive: true });
  const lines = [
    "#!/bin/sh",
    'printf \'%s|%s\\n\' "$PWD" "$*" >> "$FAKE_NPM_LOG"',
    exitOn ? 'case "$PWD" in */"$FAKE_NPM_FAIL") exit 4;; esac' : "",
    "exit 0",
    "",
  ];
  const npmPath = path.join(binDir, "npm");
  writeFileSync(npmPath, lines.join("\n"));
  chmodSync(npmPath, 0o755);
  const env = {
    ...process.env,
    PATH: `${binDir}${path.delimiter}${process.env.PATH}`,
    FAKE_NPM_LOG: log,
  };
  if (exitOn) env.FAKE_NPM_FAIL = exitOn;
  return { env, log };
}

test("dry run stages seven packages in publish order", (t) => {
  const root = fixture(t);
  const res = run(root, "--dry-run");
  assert.equal(res.status, 0, res.stderr);
  assert.equal(res.stderr, "");
  const order = [...targets.map((x) => `bonsai-do-${x.platform}@1.2.3`), "bonsai-do@1.2.3"];
  assert.deepEqual(res.stdout.trim().split("\n"), order);

  const out = path.join(root, "out");
  const entryDir = path.join(out, "bonsai-do");
  const entry = JSON.parse(readFileSync(path.join(entryDir, "package.json"), "utf8"));
  assert.equal(entry.name, "bonsai-do");
  assert.equal(entry.version, "1.2.3");
  assert.equal(entry.bin.bonsai, "bin/bonsai.js");
  assert.deepEqual(
    entry.optionalDependencies,
    Object.fromEntries(targets.map((x) => [`bonsai-do-${x.platform}`, "1.2.3"])),
  );
  assert.ok(isExecutable(path.join(entryDir, "bin", "bonsai.js")), "bin/bonsai.js is executable");
  assert.equal(
    readFileSync(path.join(entryDir, "README.md"), "utf8"),
    readFileSync(path.join(repoRoot, "npm", "bonsai-do", "README.md"), "utf8"),
  );

  for (const x of targets) {
    const name = `bonsai-do-${x.platform}`;
    const dir = path.join(out, name);
    const pkg = JSON.parse(readFileSync(path.join(dir, "package.json"), "utf8"));
    assert.equal(pkg.name, name);
    assert.equal(pkg.version, "1.2.3");
    assert.deepEqual(pkg.os, [x.os]);
    assert.deepEqual(pkg.cpu, [x.platform.split("-")[1]]);
    const bin = path.join(dir, "bin", x.bin);
    assert.equal(readFileSync(bin, "utf8"), `binary-${x.goos}-${x.goarch}`);
    assert.ok(isExecutable(bin), `${name}: binary is executable`);
  }

  for (const dir of [entryDir, ...targets.map((x) => path.join(out, `bonsai-do-${x.platform}`))]) {
    assert.equal(readFileSync(path.join(dir, "LICENSE"), "utf8"), readFileSync(path.join(repoRoot, "LICENSE"), "utf8"));
    assert.equal(
      readFileSync(path.join(dir, "THIRD_PARTY_LICENSES.md"), "utf8"),
      readFileSync(path.join(repoRoot, "THIRD_PARTY_LICENSES.md"), "utf8"),
    );
  }
});

test("missing platform binary fails before staging", (t) => {
  const root = fixture(t, ["windows", "arm64"]);
  const res = run(root, "--dry-run");
  assert.equal(res.status, 1);
  assert.match(res.stderr, /windows\/arm64/);
  assert.equal(existsSync(path.join(root, "out")), false);
});

test("real publish runs npm per package in order", { skip: process.platform === "win32" }, (t) => {
  const root = fixture(t);
  const fake = fakeNpm(root);
  const res = spawnScript(
    root,
    ["--version", "v1.2.3", "--dist", path.join(root, "dist"), "--out", path.join(root, "out")],
    fake.env,
  );
  assert.equal(res.status, 0, res.stderr);
  const log = readFileSync(fake.log, "utf8").trim().split("\n");
  assert.equal(log.length, 7);
  assert.deepEqual(
    log.map((line) => path.basename(line.split("|")[0])),
    [...targets.map((x) => `bonsai-do-${x.platform}`), "bonsai-do"],
  );
  for (const line of log) assert.ok(line.endsWith("|publish --access public"));
});

test("real publish stops at the first failing package", { skip: process.platform === "win32" }, (t) => {
  const root = fixture(t);
  const fake = fakeNpm(root, "bonsai-do-linux-x64");
  const res = spawnScript(
    root,
    ["--version", "v1.2.3", "--dist", path.join(root, "dist"), "--out", path.join(root, "out")],
    fake.env,
  );
  assert.equal(res.status, 1);
  assert.match(res.stderr, /bonsai-do-linux-x64: npm publish exited 4/);
  const log = readFileSync(fake.log, "utf8").trim().split("\n");
  assert.deepEqual(
    log.map((line) => path.basename(line.split("|")[0])),
    ["bonsai-do-darwin-arm64", "bonsai-do-darwin-x64", "bonsai-do-linux-arm64", "bonsai-do-linux-x64"],
  );
});

test("rejects missing or invalid --version and unsafe --out", (t) => {
  const root = fixture(t);
  const missing = spawnScript(root, ["--dist", path.join(root, "dist")]);
  assert.equal(missing.status, 1);
  assert.match(missing.stderr, /--version is required/);

  const invalid = spawnScript(root, ["--version", "v1.2", "--dist", path.join(root, "dist")]);
  assert.equal(invalid.status, 1);
  assert.match(invalid.stderr, /not a semver version/);

  const unsafe = spawnScript(root, [
    "--version",
    "v1.2.3",
    "--dist",
    path.join(root, "dist"),
    "--out",
    root,
    "--dry-run",
  ]);
  assert.equal(unsafe.status, 1);
  assert.match(unsafe.stderr, /refusing unsafe --out/);
  assert.equal(existsSync(path.join(root, "dist", "artifacts.json")), true);
});

test("default --out and artifact paths relative to the dist parent", (t) => {
  const root = fixture(t);
  const elsewhere = mkdtempSync(path.join(os.tmpdir(), "bonsai-cwd-"));
  t.after(() => rmSync(elsewhere, { recursive: true, force: true }));
  const res = spawnScript(elsewhere, [
    "--version",
    "v1.2.3",
    "--dist",
    path.join(root, "dist"),
    "--dry-run",
  ]);
  assert.equal(res.status, 0, res.stderr);
  assert.equal(existsSync(path.join(root, "dist", "npm", "bonsai-do", "package.json")), true);
  assert.equal(existsSync(path.join(root, "dist", "npm", "bonsai-do-windows-x64", "bin", "bonsai.exe")), true);
});

test("absolute artifact paths work from any cwd", (t) => {
  const root = fixture(t);
  const artifactsFile = path.join(root, "dist", "artifacts.json");
  const artifacts = JSON.parse(readFileSync(artifactsFile, "utf8"));
  for (const a of artifacts) {
    if (a.type === "Binary") a.path = path.join(root, a.path);
  }
  writeFileSync(artifactsFile, JSON.stringify(artifacts));
  const elsewhere = mkdtempSync(path.join(os.tmpdir(), "bonsai-cwd-"));
  t.after(() => rmSync(elsewhere, { recursive: true, force: true }));
  const res = spawnScript(elsewhere, [
    "--version",
    "v1.2.3",
    "--dist",
    path.join(root, "dist"),
    "--out",
    path.join(root, "out"),
    "--dry-run",
  ]);
  assert.equal(res.status, 0, res.stderr);
  assert.equal(
    readFileSync(path.join(root, "out", "bonsai-do-linux-x64", "bin", "bonsai"), "utf8"),
    "binary-linux-amd64",
  );
});
