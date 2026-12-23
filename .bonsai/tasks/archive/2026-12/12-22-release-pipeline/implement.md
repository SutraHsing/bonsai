# Implement — release-pipeline

目标、边界与验收判据在 `prd.md`，设计取舍与契约在 `design.md`，逐字文本在本文件。按顺序
逐项完成，每项的完成判据成立才算完成。代码在任务 worktree
`/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-release-pipeline`（分支 `release-pipeline`），
下面的相对命令都在那里运行；`bonsai` 命令只在主检出里运行，由 dispatcher 执行。

```ref
{"ref": "cmd/bonsai/main.go#version", "reason": "第 1 项改这里：ldflags 注释与三处使用"}
{"ref": "cmd/bonsai/main.go#runInitWith", "reason": "第 1 项改 Init 调用与摘要行"}
{"ref": "cmd/bonsai/main.go#runUpdate", "reason": "第 1 项改 Update 调用与摘要行"}
{"ref": "cmd/bonsai/main_test.go#TestRunInitOutput", "reason": "第 1 项改里面写死的 version 期望"}
{"ref": "internal/assets/init.go#Init", "reason": "版本写进 manifest 的那一侧，不改"}
{"ref": "internal/assets/update.go#Update", "reason": "版本写进 manifest 的另一侧，不改"}
{"ref": "README.md", "reason": "第 8 项重写 Install 一节的开头"}
{"ref": ".gitignore", "reason": "第 2 项加 node_modules/"}
```

1. **版本号解析。**
   - 新建 `cmd/bonsai/version.go`，内容为文本 A。
   - `cmd/bonsai/main.go`：`version` 的注释改一行示例为 `-ldflags "-X main.version=v1.2.3"`
     （文本里的 `x.y.z` 改成 `v1.2.3`），变量仍是 `var version = "dev"`。三处使用换成
     `buildVersion()`：
     - `main` 里 `fmt.Println("bonsai " + version)` → `fmt.Println("bonsai " + buildVersion())`；
     - `runInitWith` 里在调用 `assets.Init` 之前加 `v := buildVersion()`，`assets.Init(dir,
       version, platforms)` → `assets.Init(dir, v, platforms)`，摘要行里的 `version` → `v`；
     - `runUpdate` 里同样加 `v := buildVersion()`，`assets.Update(dir, version, ...)` →
       `assets.Update(dir, v, ...)`，摘要行里的 `version` → `v`。
   - `cmd/bonsai/main_test.go` 的 `TestRunInitOutput`：两处 `version` 改成 `buildVersion()`。
   - 新建 `cmd/bonsai/version_test.go`，内容为文本 B。
   判据：验收 1、2、3。

   文本 A：

   ```go
   package main

   import "runtime/debug"

   // buildVersion is the version this binary reports: the ldflags override, else
   // the module version go install stamps into build info, else "dev".
   func buildVersion() string {
   	info, _ := debug.ReadBuildInfo()
   	return resolveVersion(version, info)
   }

   // resolveVersion treats "dev" as unset so build info can fill it.
   func resolveVersion(override string, info *debug.BuildInfo) string {
   	if override != "" && override != "dev" {
   		return override
   	}
   	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
   		return info.Main.Version
   	}
   	return "dev"
   }
   ```

   文本 B：

   ```go
   package main

   import (
   	"runtime/debug"
   	"testing"
   )

   func TestResolveVersion(t *testing.T) {
   	cases := []struct {
   		name     string
   		override string
   		info     *debug.BuildInfo
   		want     string
   	}{
   		{"ldflags override wins", "v9.9.9", &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, "v9.9.9"},
   		{"module version fills the dev default", "dev", &debug.BuildInfo{Main: debug.Module{Version: "v0.4.2"}}, "v0.4.2"},
   		{"empty override falls back to build info", "", &debug.BuildInfo{Main: debug.Module{Version: "v0.4.2"}}, "v0.4.2"},
   		{"devel build info is dev", "dev", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "dev"},
   		{"empty module version is dev", "dev", &debug.BuildInfo{}, "dev"},
   		{"no build info is dev", "dev", nil, "dev"},
   	}
   	for _, tc := range cases {
   		t.Run(tc.name, func(t *testing.T) {
   			if got := resolveVersion(tc.override, tc.info); got != tc.want {
   				t.Errorf("resolveVersion(%q, %+v) = %q, want %q", tc.override, tc.info, got, tc.want)
   			}
   		})
   	}
   }
   ```

2. **CI 工作流与 `.gitignore`。** 新建 `.github/workflows/ci.yml`，内容为文本 C。
   `.gitignore` 在 `*.out` 之后加两行：空行和 `node_modules/`（或按现有分节加 `# npm` 段，
   只要 `node_modules/` 单独一行）。判据：验收 4；`git check-ignore node_modules/x`
   输出 `node_modules/`。

   文本 C：

   ```yaml
   name: CI

   on:
     push:
       branches: [main]
     pull_request:

   permissions:
     contents: read

   jobs:
     test:
       strategy:
         fail-fast: false
         matrix:
           os: [ubuntu-latest, macos-latest, windows-latest]
       runs-on: ${{ matrix.os }}
       steps:
         - uses: actions/checkout@v4
         - uses: actions/setup-go@v5
           with:
             go-version-file: go.mod
             cache: true
         - name: Check formatting
           if: runner.os == 'Linux'
           run: test -z "$(gofmt -l cmd internal)"
         - run: go vet ./...
         - run: go build ./...
         - run: go test -count=1 ./...
         - uses: actions/setup-node@v4
           if: runner.os == 'Linux'
           with:
             node-version: 22
         - name: npm package tests
           if: runner.os == 'Linux'
           run: node --test "npm/test/*.test.mjs"
   ```

3. **GoReleaser 配置。** 新建 `.goreleaser.yaml`，内容为文本 D。判据：验收 5。

   文本 D：

   ```yaml
   version: 2

   project_name: bonsai

   builds:
     - main: ./cmd/bonsai
       binary: bonsai
       env:
         - CGO_ENABLED=0
       goos: [darwin, linux, windows]
       goarch: [amd64, arm64]
       ldflags:
         - -s -w -X main.version={{.Tag}}

   archives:
     - formats: [tar.gz]
       name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
       format_overrides:
         - goos: windows
           formats: [zip]
       files:
         - LICENSE
         - README.md
         - THIRD_PARTY_LICENSES.md

   checksum:
     name_template: checksums.txt

   changelog:
     sort: asc
   ```

4. **发布工作流。** 新建 `.github/workflows/release.yml`，内容为文本 E。判据：验收 6。

   文本 E：

   ```yaml
   name: Release

   on:
     push:
       tags: ["v*"]

   permissions:
     contents: write

   jobs:
     release:
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v4
           with:
             fetch-depth: 0
         - uses: actions/setup-go@v5
           with:
             go-version-file: go.mod
             cache: true
         - uses: actions/setup-node@v4
           with:
             node-version: 22
             registry-url: https://registry.npmjs.org
         - uses: goreleaser/goreleaser-action@v6
           with:
             distribution: goreleaser
             version: "~> v2"
             args: release --clean
           env:
             GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
         - name: Publish npm packages
           run: node npm/publish.mjs --version "$GITHUB_REF_NAME"
           env:
             NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
   ```

5. **npm 源包与入口 JS。**
   - 新建 `npm/bonsai-do/package.json`，内容为文本 F。
   - 新建 `npm/bonsai-do/bin/bonsai.js`，内容为文本 G，并 `chmod +x npm/bonsai-do/bin/bonsai.js`。
   - 新建六个平台包目录的 `package.json`：`npm/bonsai-do-<platform>/package.json`，结构为
     文本 H，按下表逐份替换 `name` / `description` / `os` / `cpu`：

     | 目录 | `name` | `description` | `os` | `cpu` |
     |---|---|---|---|---|
     | `npm/bonsai-do-darwin-arm64` | `bonsai-do-darwin-arm64` | `Bonsai CLI binary for macOS on ARM64` | `["darwin"]` | `["arm64"]` |
     | `npm/bonsai-do-darwin-x64` | `bonsai-do-darwin-x64` | `Bonsai CLI binary for macOS on x86-64` | `["darwin"]` | `["x64"]` |
     | `npm/bonsai-do-linux-arm64` | `bonsai-do-linux-arm64` | `Bonsai CLI binary for Linux on ARM64` | `["linux"]` | `["arm64"]` |
     | `npm/bonsai-do-linux-x64` | `bonsai-do-linux-x64` | `Bonsai CLI binary for Linux on x86-64` | `["linux"]` | `["x64"]` |
     | `npm/bonsai-do-win32-arm64` | `bonsai-do-win32-arm64` | `Bonsai CLI binary for Windows on ARM64` | `["win32"]` | `["arm64"]` |
     | `npm/bonsai-do-win32-x64` | `bonsai-do-win32-x64` | `Bonsai CLI binary for Windows on x86-64` | `["win32"]` | `["x64"]` |

   判据：验收 7 的入口 JS 部分。

   文本 F：

   ```json
   {
     "name": "bonsai-do",
     "version": "0.0.0",
     "description": "Agent-native workflow toolkit for coding agents",
     "license": "MIT",
     "repository": {
       "type": "git",
       "url": "git+https://github.com/SutraHsing/bonsai.git"
     },
     "bin": {
       "bonsai": "bin/bonsai.js"
     },
     "files": ["bin/", "LICENSE", "THIRD_PARTY_LICENSES.md"],
     "engines": {
       "node": ">=18"
     },
     "optionalDependencies": {
       "bonsai-do-darwin-arm64": "0.0.0",
       "bonsai-do-darwin-x64": "0.0.0",
       "bonsai-do-linux-arm64": "0.0.0",
       "bonsai-do-linux-x64": "0.0.0",
       "bonsai-do-win32-arm64": "0.0.0",
       "bonsai-do-win32-x64": "0.0.0"
     }
   }
   ```

   文本 G：

   ```js
   #!/usr/bin/env node
   const { spawnSync } = require("node:child_process");
   const path = require("node:path");

   const pkg = `bonsai-do-${process.platform}-${process.arch}`;
   let pkgDir;
   try {
     pkgDir = path.dirname(require.resolve(`${pkg}/package.json`));
   } catch {
     console.error(
       `bonsai: no prebuilt binary for ${pkg}; install from source with:\n` +
         "  go install github.com/SutraHsing/bonsai/cmd/bonsai@latest",
     );
     process.exit(1);
   }

   const bin = path.join(pkgDir, "bin", process.platform === "win32" ? "bonsai.exe" : "bonsai");
   const result = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
   if (result.error) {
     console.error(`bonsai: ${result.error.message}`);
     process.exit(1);
   }
   if (result.signal) {
     process.kill(process.pid, result.signal);
   }
   process.exit(result.status ?? 1);
   ```

   文本 H：

   ```json
   {
     "name": "bonsai-do-darwin-arm64",
     "version": "0.0.0",
     "description": "Bonsai CLI binary for macOS on ARM64",
     "license": "MIT",
     "repository": {
       "type": "git",
       "url": "git+https://github.com/SutraHsing/bonsai.git"
     },
     "os": ["darwin"],
     "cpu": ["arm64"],
     "files": ["bin/", "LICENSE", "THIRD_PARTY_LICENSES.md"]
   }
   ```

6. **发布脚本。** 新建 `npm/publish.mjs`，内容为文本 I，并 `chmod +x npm/publish.mjs`。
   判据：验收 7 的发布脚本部分（配合第 7 项测试）。

   文本 I：

   ```js
   #!/usr/bin/env node
   import { spawnSync } from "node:child_process";
   import {
     chmodSync,
     copyFileSync,
     cpSync,
     existsSync,
     mkdirSync,
     readFileSync,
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
   const fsRoot = path.parse(outDir).root;
   if (
     outDir === fsRoot ||
     outDir === home ||
     outDir === process.cwd() ||
     outDir === repoRoot ||
     repoRoot.startsWith(outDir + path.sep) ||
     outDir === npmDir ||
     outDir.startsWith(npmDir + path.sep)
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
   ```

7. **npm 测试。** 新建 `npm/test/shim.test.mjs`（文本 J）与 `npm/test/publish.test.mjs`（文本 K）。
   判据：验收 7。

   文本 J：

   ```js
   import assert from "node:assert/strict";
   import { spawnSync } from "node:child_process";
   import { chmodSync, cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
   import os from "node:os";
   import path from "node:path";
   import test from "node:test";
   import { fileURLToPath } from "node:url";

   const npmDir = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
   const shimSource = path.join(npmDir, "bonsai-do", "bin", "bonsai.js");
   const platform = `${process.platform}-${process.arch}`;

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
     assert.match(res.stderr, new RegExp(`bonsai-do-${process.platform}-${process.arch}`));
     assert.match(res.stderr, /go install github\.com\/SutraHsing\/bonsai\/cmd\/bonsai@latest/);
     assert.equal(res.stdout, "");
   });
   ```

   文本 K：

   ```js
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
     { platform: "darwin-arm64", goos: "darwin", goarch: "arm64", bin: "bonsai" },
     { platform: "darwin-x64", goos: "darwin", goarch: "amd64", bin: "bonsai" },
     { platform: "linux-arm64", goos: "linux", goarch: "arm64", bin: "bonsai" },
     { platform: "linux-x64", goos: "linux", goarch: "amd64", bin: "bonsai" },
     { platform: "win32-arm64", goos: "windows", goarch: "arm64", bin: "bonsai.exe" },
     { platform: "win32-x64", goos: "windows", goarch: "amd64", bin: "bonsai.exe" },
   ];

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
     assert.ok(statSync(path.join(entryDir, "bin", "bonsai.js")).mode & 0o111);

     for (const x of targets) {
       const name = `bonsai-do-${x.platform}`;
       const dir = path.join(out, name);
       const pkg = JSON.parse(readFileSync(path.join(dir, "package.json"), "utf8"));
       assert.equal(pkg.name, name);
       assert.equal(pkg.version, "1.2.3");
       assert.deepEqual(pkg.os, [x.platform.split("-")[0]]);
       assert.deepEqual(pkg.cpu, [x.platform.split("-")[1]]);
       const bin = path.join(dir, "bin", x.bin);
       assert.equal(readFileSync(bin, "utf8"), `binary-${x.goos}-${x.goarch}`);
       assert.ok(statSync(bin).mode & 0o111);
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
     assert.equal(existsSync(path.join(root, "dist", "npm", "bonsai-do-win32-x64", "bin", "bonsai.exe")), true);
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
   ```

8. **README Install 一节。** 把 `## Install` 标题之后、`Then set up a project:` 之前的
   内容（从 ```` ```sh ```` 的 go install 代码块到它后面的空行）替换为文本 L，保持
   `Then set up a project:` 起的现有段落原样不动。判据：验收 8。

   文本 L：

   ````markdown
   The command is `bonsai`. Install it one of three ways:

   ```sh
   go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
   ```

   ```sh
   npm install --global bonsai-do
   ```

   Or download a prebuilt archive from the
   [latest release](https://github.com/SutraHsing/bonsai/releases/latest):
   Windows archives are zip, and `checksums.txt` lists every file's SHA-256.
   `bonsai --version` reports the version the binary was built from — `dev` for
   a local `go build` from a working tree.

   Prebuilt binaries and the npm packages cover six platforms; npm installs the
   matching `bonsai-do-<platform>` package alongside `bonsai-do`:

   | OS | Architecture | npm platform package |
   |---|---|---|
   | macOS (`darwin`) | x86-64 (`x64`) | `bonsai-do-darwin-x64` |
   | macOS (`darwin`) | ARM64 (`arm64`) | `bonsai-do-darwin-arm64` |
   | Linux (`linux`) | x86-64 (`x64`) | `bonsai-do-linux-x64` |
   | Linux (`linux`) | ARM64 (`arm64`) | `bonsai-do-linux-arm64` |
   | Windows (`win32`) | x86-64 (`x64`) | `bonsai-do-win32-x64` |
   | Windows (`win32`) | ARM64 (`arm64`) | `bonsai-do-win32-arm64` |

   On other platforms, `go install` builds from source.
   ````

9. **全套验证。** 运行 Verification，全部符合预期后逐条走 `prd.md` 的验收 1–9。

## Verification

整体命令，行尾注释是预期，每行单独运行。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 退出 0；测试各包 ok
node --test "npm/test/*.test.mjs"   # 全部通过，退出 0
node --check npm/bonsai-do/bin/bonsai.js && node --check npm/publish.mjs   # 退出 0
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md   # 退出 0；资产树无漂移
```

最后再逐条运行 `prd.md` 的验收 1–9。

## Rollback

- 未提交时：`git checkout -- cmd/bonsai/main.go cmd/bonsai/main_test.go README.md .gitignore`，
  删除 `cmd/bonsai/version.go`、`cmd/bonsai/version_test.go`、`.github/`、`.goreleaser.yaml`、
  `npm/`。
- 已提交、未落地：在任务分支 `release-pipeline` 上 `git revert <commit>`。
- 落地后、未推 tag：`git revert <提交>`；若已推 tag 触发过发布，npm 上已发布的版本不可
  撤回，需升版本发新包或处理已发布的 GitHub Release。

## Dispatcher notes（subagent 不执行）

- 本任务过程线 `doc review: dispatch · code review: dispatch`；文档审核派 `bonsai-doc-reviewer`，
  代码审核派 `bonsai-reviewer`。代码在 worktree
  `/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-release-pipeline`，分支 `release-pipeline`，
  从更新后的 `main` 切出；`bonsai task advance --worktree <dir> release-pipeline` 记录它。
- 本机没有 `goreleaser`，也**不打 tag、不发布 npm**：工作流与 GoReleaser 配置只做静态验收
  与审核；真实运行在用户首次推送 `v*` tag 后。发布前需在 GitHub 仓库配 secret `NPM_TOKEN`
  （能发布 `bonsai-do` 及六个 `bonsai-do-*` 包），npm 上包名需可用。
- Windows CI 的 Go 测试是首次真实运行，原有测试有软链 / 只读 chmod 等 POSIX 假设；若
  Windows 失败，按失败项另开任务修测试，本任务不猜着改。node 测试传显式 glob
  （`node --test "npm/test/*.test.mjs"`）：Node 22 的 `node --test npm` 会把目录当模块
  加载并报 MODULE_NOT_FOUND，实测如此；真实发布测试用 PATH 里的假 `npm`，只在 POSIX 跑。
- 文档审核（2026-12-22）发现的修正已并入本文件与 `prd.md` / `design.md`：node 测试命令改
  显式 glob；`--out` 安全守卫扩到仓库祖先/当前目录/主目录/文件系统根并补测试；发布脚本
  增补假 npm 发布成功与首个失败即停、参数非法、默认 `--out` 与工件路径回退、绝对路径用例；
  验收 1 改 `-v` 数子测试 PASS 行；验收 3 加 `main.go` 调用点静态检查；验收 8 加命令名
  与 `--version` 文案检查。
- 节点测试依赖本机 Node ≥ 18（本机 22）；`npm/publish.mjs` 只跑 `--dry-run` 与 fixture，
  不会访问 npm registry。
- 验收 8 依赖 README Install 一节里六个平台包名逐字出现；改文案时保留这些 token。
- 任务一的遗留（`init` 在未初始化项目覆盖已有文件等）不在本任务范围。
- 收尾与落地（2026-12-23）：编码提交 `a9fc3a4`（分支 `release-pipeline`，基线 `c276510`）
  已快进合入 `main`，worktree `../bonsai-worktrees/12-22-release-pipeline` 与分支已删除；
  合入前在 worktree 逐条跑验收 1–8 与 Verification 全通过，合入后在 `main` 复跑 Verification
  全绿（go build/vet/test、`gofmt`、node 9 项测试、`node --check`、`go generate` 无资产漂移）。
  代码审核 `bonsai-reviewer` 无发现、0 修复；`npm/publish.mjs` 的 `real()` 路径规范化修正
  经审核接受（macOS `/var` → `/private/var` 下 `--out` 守卫必需）。未打 tag、未发布。
