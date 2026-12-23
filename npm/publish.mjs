#!/usr/bin/env node
import { spawnSync } from "node:child_process";
import {
  chmodSync,
  copyFileSync,
  cpSync,
  existsSync,
  mkdirSync,
  readFileSync,
  realpathSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const npmDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.dirname(npmDir);

const ENTRY = "bonsai-do";
const TARGETS = [
  { platform: "darwin-arm64", goos: "darwin", goarch: "arm64" },
  { platform: "darwin-x64", goos: "darwin", goarch: "amd64" },
  { platform: "linux-arm64", goos: "linux", goarch: "arm64" },
  { platform: "linux-x64", goos: "linux", goarch: "amd64" },
  { platform: "win32-arm64", goos: "windows", goarch: "arm64" },
  { platform: "win32-x64", goos: "windows", goarch: "amd64" },
];

function fail(message) {
  console.error(`publish: ${message}`);
  process.exit(1);
}

// real resolves symlinks through the nearest existing ancestor so the --out
// guard matches paths reached through one (macOS /var -> /private/var).
function real(p) {
  const rest = [];
  let cur = p;
  while (!existsSync(cur)) {
    const parent = path.dirname(cur);
    if (parent === cur) break;
    rest.unshift(path.basename(cur));
    cur = parent;
  }
  try {
    cur = realpathSync(cur);
  } catch {
    // keep cur: fall back to the path as given
  }
  return rest.length ? path.join(cur, ...rest) : cur;
}

function flagValue(args, name, fallback) {
  const i = args.indexOf(name);
  if (i < 0) return fallback;
  if (i + 1 >= args.length) fail(`${name} needs a value`);
  return args[i + 1];
}

const args = process.argv.slice(2);
const dryRun = args.includes("--dry-run");
const rawVersion = flagValue(args, "--version");
if (!rawVersion) fail("--version is required (a tag like v0.1.0)");
const version = rawVersion.replace(/^v/, "");
if (!/^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$/.test(version)) {
  fail(`not a semver version: ${rawVersion}`);
}
const distDir = path.resolve(flagValue(args, "--dist", "dist"));
const outDir = path.resolve(flagValue(args, "--out", path.join(distDir, "npm")));
const home = os.homedir();
const outReal = real(outDir);
const fsRoot = path.parse(outReal).root;
if (
  outReal === fsRoot ||
  outReal === real(home) ||
  outReal === real(process.cwd()) ||
  outReal === real(repoRoot) ||
  real(repoRoot).startsWith(outReal + path.sep) ||
  outReal === real(npmDir) ||
  outReal.startsWith(real(npmDir) + path.sep)
) {
  fail(`refusing unsafe --out: ${outDir}`);
}

const artifactsFile = path.join(distDir, "artifacts.json");
let artifacts;
try {
  artifacts = JSON.parse(readFileSync(artifactsFile, "utf8"));
} catch (err) {
  fail(`cannot read ${artifactsFile}: ${err.message}`);
}

function artifactPath(p) {
  if (path.isAbsolute(p)) return p;
  const fromCwd = path.resolve(p);
  if (existsSync(fromCwd)) return fromCwd;
  return path.resolve(path.dirname(distDir), p);
}

const binaries = new Map();
for (const a of artifacts) {
  if (a.type === "Binary" && a.goos && a.goarch) {
    binaries.set(`${a.goos}/${a.goarch}`, a.path);
  }
}

const missing = TARGETS.filter((t) => {
  const p = binaries.get(`${t.goos}/${t.goarch}`);
  return !p || !existsSync(artifactPath(p));
});
if (missing.length > 0) {
  fail(`missing binary artifacts for: ${missing.map((t) => `${t.goos}/${t.goarch}`).join(", ")}`);
}

function writePackageJson(dir, pkg) {
  writeFileSync(path.join(dir, "package.json"), JSON.stringify(pkg, null, 2) + "\n");
}

rmSync(outDir, { recursive: true, force: true });
mkdirSync(outDir, { recursive: true });

const staged = [];
for (const t of TARGETS) {
  const name = `${ENTRY}-${t.platform}`;
  const dest = path.join(outDir, name);
  const pkg = JSON.parse(readFileSync(path.join(npmDir, name, "package.json"), "utf8"));
  pkg.version = version;
  mkdirSync(path.join(dest, "bin"), { recursive: true });
  writePackageJson(dest, pkg);
  const bin = path.join(dest, "bin", t.platform.startsWith("win32-") ? "bonsai.exe" : "bonsai");
  copyFileSync(artifactPath(binaries.get(`${t.goos}/${t.goarch}`)), bin);
  chmodSync(bin, 0o755);
  copyFileSync(path.join(repoRoot, "LICENSE"), path.join(dest, "LICENSE"));
  copyFileSync(path.join(repoRoot, "THIRD_PARTY_LICENSES.md"), path.join(dest, "THIRD_PARTY_LICENSES.md"));
  staged.push({ name, dir: dest });
}

const entryDest = path.join(outDir, ENTRY);
cpSync(path.join(npmDir, ENTRY), entryDest, { recursive: true });
const entryPkg = JSON.parse(readFileSync(path.join(entryDest, "package.json"), "utf8"));
entryPkg.version = version;
for (const name of Object.keys(entryPkg.optionalDependencies)) {
  entryPkg.optionalDependencies[name] = version;
}
writePackageJson(entryDest, entryPkg);
chmodSync(path.join(entryDest, "bin", "bonsai.js"), 0o755);
copyFileSync(path.join(repoRoot, "LICENSE"), path.join(entryDest, "LICENSE"));
copyFileSync(path.join(repoRoot, "THIRD_PARTY_LICENSES.md"), path.join(entryDest, "THIRD_PARTY_LICENSES.md"));
staged.push({ name: ENTRY, dir: entryDest });

for (const p of staged) console.log(`${p.name}@${version}`);
if (dryRun) process.exit(0);

const npm = process.platform === "win32" ? "npm.cmd" : "npm";
const shell = process.platform === "win32";
for (const p of staged) {
  console.error(`publish: ${p.name}@${version}`);
  const res = spawnSync(npm, ["publish", "--access", "public"], {
    cwd: p.dir,
    stdio: "inherit",
    shell,
  });
  if (res.error) fail(`${p.name}: ${res.error.message}`);
  if (res.status !== 0) fail(`${p.name}: npm publish exited ${res.status}`);
}
