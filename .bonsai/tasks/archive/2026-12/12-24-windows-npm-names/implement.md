# Implement — windows-npm-names

目标、边界与验收判据在 `prd.md`，设计取舍在 `design.md`。代码在任务 worktree
`/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-windows-npm-names`（分支 `windows-npm-names`），
下面的相对命令都在那里运行；`bonsai` 命令只在主检出里运行，由 dispatcher 执行。

```ref
{"ref": "npm/bonsai-do/bin/bonsai.js", "reason": "第 2 项改这里：包名映射"}
{"ref": "npm/bonsai-do/package.json", "reason": "第 2 项改 optionalDependencies"}
{"ref": "npm/bonsai-do-win32-arm64/package.json", "reason": "第 1 项改目录与 name"}
{"ref": "npm/bonsai-do-win32-x64/package.json", "reason": "第 1 项改目录与 name"}
{"ref": "npm/publish.mjs", "reason": "第 3 项改 TARGETS 与 .exe 选择"}
{"ref": "npm/test/publish.test.mjs", "reason": "第 4 项改期望与 os 断言"}
{"ref": "npm/test/shim.test.mjs", "reason": "第 4 项改期望并加模拟 win32 用例"}
```

1. **Windows 平台包改目录与 `name`。**
   - `git mv npm/bonsai-do-win32-arm64 npm/bonsai-do-windows-arm64`
   - `git mv npm/bonsai-do-win32-x64 npm/bonsai-do-windows-x64`
   - `npm/bonsai-do-windows-arm64/package.json`：`"name": "bonsai-do-win32-arm64"` 改为
     `"name": "bonsai-do-windows-arm64"`；`description`、`"os": ["win32"]`、`"cpu": ["arm64"]`、
     `files` 等其余内容不动。
   - `npm/bonsai-do-windows-x64/package.json`：`"name"` 改为 `"bonsai-do-windows-x64"`；其余不动。
   判据：验收 1、2。

2. **入口包与入口 JS。**
   - `npm/bonsai-do/package.json` 的 `optionalDependencies` 两行改键，值为原样 `"0.0.0"`：
     `"bonsai-do-windows-arm64": "0.0.0"`、`"bonsai-do-windows-x64": "0.0.0"`。
   - `npm/bonsai-do/bin/bonsai.js`：在 `const pkg = ...` 那句前加一行，并把 `pkg` 里的
     `${process.platform}` 换成 `${plat}`：

     ```js
     const plat = process.platform === "win32" ? "windows" : process.platform;
     const pkg = `bonsai-do-${plat}-${process.arch}`;
     ```

     下一段选二进制仍保持 `process.platform === "win32" ? "bonsai.exe" : "bonsai"`；其余不动。
   判据：验收 3、4。

3. **发布脚本 `npm/publish.mjs`。**
   - `TARGETS` 的两个 Windows 项改 `platform`（`goos`/`goarch` 不变，仍指 `windows/amd64` 工件）：

     ```js
       { platform: "windows-arm64", goos: "windows", goarch: "arm64" },
       { platform: "windows-x64", goos: "windows", goarch: "amd64" },
     ```

   - 暂存处选二进制：`t.platform.startsWith("win32-")` 改为 `t.goos === "windows"`，整行成为
     `const bin = path.join(dest, "bin", t.goos === "windows" ? "bonsai.exe" : "bonsai");`。
   - 末尾 `const npm = process.platform === "win32" ? "npm.cmd" : "npm";` 与 `const shell = ...`
     是宿主 OS 判断，保持不动。
   判据：验收 5。

4. **npm 测试。**
   - `npm/test/publish.test.mjs`：
     - `targets` 六项各加 `os` 字段并把两个 Windows 项的 `platform` 改为 `windows-arm64` /
       `windows-x64`：

       ```js
       const targets = [
         { platform: "darwin-arm64", goos: "darwin", goarch: "arm64", bin: "bonsai", os: "darwin" },
         { platform: "darwin-x64", goos: "darwin", goarch: "amd64", bin: "bonsai", os: "darwin" },
         { platform: "linux-arm64", goos: "linux", goarch: "arm64", bin: "bonsai", os: "linux" },
         { platform: "linux-x64", goos: "linux", goarch: "amd64", bin: "bonsai", os: "linux" },
         { platform: "windows-arm64", goos: "windows", goarch: "arm64", bin: "bonsai.exe", os: "win32" },
         { platform: "windows-x64", goos: "windows", goarch: "amd64", bin: "bonsai.exe", os: "win32" },
       ];
       ```

     - `assert.deepEqual(pkg.os, [x.platform.split("-")[0]]);` 改为
       `assert.deepEqual(pkg.os, [x.os]);`；`cpu` 断言 `[x.platform.split("-")[1]]` 不变。
     - 「default --out」用例里路径
       `path.join(root, "dist", "npm", "bonsai-do-win32-x64", "bin", "bonsai.exe")`
       的目录名改为 `bonsai-do-windows-x64`。
   - `npm/test/shim.test.mjs`：
     - 顶部改成这两行（其余用 `platform` 的地方自动跟随；`installPlatform` 里选 `.exe` 的
       判断与两处 `skip: process.platform === "win32"` 继续用 `process.platform`）：

       ```js
       const plat = process.platform === "win32" ? "windows" : process.platform;
       const platform = `${plat}-${process.arch}`;
       ```

     - 在「explains how to install from source when the platform package is missing」用例之后新增：

       ```js
       test("on Windows the shim looks up the windows package name", (t) => {
         const { shim } = setup(t);
         const code = `Object.defineProperty(process, "platform", { value: "win32" }); require(${JSON.stringify(shim)});`;
         const res = spawnSync(process.execPath, ["-e", code], { encoding: "utf8" });
         assert.equal(res.status, 1);
         assert.match(res.stderr, new RegExp(`bonsai-do-windows-${process.arch}`));
       });
       ```

       （该用例在三个系统都能跑：临时目录里没有 Windows 平台包，shim 按映射后的名字找不到包，
       在 stderr 报出 `bonsai-do-windows-<arch>` 并退出 1。）
   判据：验收 6。

5. **全套验证。** 运行 Verification，全部符合预期后逐条走 `prd.md` 的验收 1–8（8 由 dispatcher 在
   合入并推 tag 后执行）。

## Verification

整体命令，每行单独运行，行尾注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 退出 0；测试各包 ok
node --test "npm/test/*.test.mjs"   # 全部通过，退出 0
node --check npm/bonsai-do/bin/bonsai.js && node --check npm/publish.mjs   # 退出 0
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md   # 退出 0；资产树无漂移
```

然后逐条运行 `prd.md` 的验收 1–7；验收 8 留给合入后的发布。

## Rollback

- 未提交时：`git checkout -- npm/bonsai-do/package.json npm/bonsai-do/bin/bonsai.js npm/publish.mjs npm/test/publish.test.mjs npm/test/shim.test.mjs`，
  再把 `npm/bonsai-do-windows-arm64`、`npm/bonsai-do-windows-x64` `git mv` 回 `win32` 目录并还原两个
  `package.json` 的 `name`。
- 已提交、未合入：在任务分支 `windows-npm-names` 上 `git revert <commit>`。
- 合入后、未推 `v0.1.1`：`git revert <提交>`；若已推 `v0.1.1` 并发布，npm 版本不可撤回，需升版本修复。

## Dispatcher notes（subagent 不执行）

- 过程线 `doc review: skipped (small mechanical rename covered by npm tests) · code review: self-check (small mechanical rename covered by tests and CI)`；不派 doc reviewer / code reviewer，coding 后由 dispatcher 自检。
- 代码在 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-windows-npm-names`，分支 `windows-npm-names`，从更新后的 `main` 切出；`bonsai task advance --worktree <dir> windows-npm-names` 记录它。
- 收尾并合入 `main`、三系统 CI 绿后：`git tag -a v0.1.1 -m "v0.1.1" && git push origin v0.1.1`。Release 工作流用仓库 secret `NPM_TOKEN`（带 bypass 2FA）发布 GitHub Release `v0.1.1`（7 个资产）与 7 个 npm 包 `0.1.1`：4 个已有平台包发新版本、`bonsai-do-windows-arm64`/`bonsai-do-windows-x64` 用新名字发布、入口包 `bonsai-do` 最后首次发布。新包首次发布后 registry 会先显示 `0.0.0-stage` 占位、一两分钟后 `latest` 才指向 `0.1.1`；期间不要重复发布。
- 不删除、不 deprecate 已发布的 darwin/linux `0.1.0` 平台包与 GitHub Release `v0.1.0`（无入口包引用，无害）。本地 `dist/`（被忽略）里的 0.1.0 暂存产物不是提交内容，发布由 tag 上的流水线完成。
- 若 `bonsai-do-windows-*` 仍被 npm spam 拦截（据公开项目不应发生）：停下记录报错并联系 https://npmjs.com/support，不连续重试。
- 发布验收（合入后由 dispatcher 跑）：`gh release view v0.1.1 -R SutraHsing/bonsai --json assets --jq '.assets | length'` 为 7；对 `bonsai-do`、`bonsai-do-darwin-arm64`、`bonsai-do-darwin-x64`、`bonsai-do-linux-arm64`、`bonsai-do-linux-x64`、`bonsai-do-windows-arm64`、`bonsai-do-windows-x64` 逐个 `npm view <pkg> dist-tags.latest --registry https://registry.npmjs.org` 均为 `0.1.1`；临时 prefix 安装 `bonsai-do@0.1.1` 后 `bonsai --version` 输出 `bonsai v0.1.1`。
- 发布前如需本地重试/调试，用已记入记忆的临时 npmrc + `read -rs` 的 `NPM_TOKEN` 方法；不要在聊天或 shell 历史里暴露 token。
- 收尾与落地（2026-12-24）：`windows-npm-names`（`6e94a73`）已快进合入 `main`（`54560c6..6e94a73`），worktree 与分支已删除；`main` 上复跑 Verification 全绿（go build/vet/test、`gofmt`、npm 测试 10/10、`node --check`、`go generate` 无资产漂移）。随后推 `main`、等三系统 CI 绿后打 `v0.1.1` 并按验收 8 核对 GitHub Release 与 7 个 npm 包。
- 编码与 self-check（2026-12-24）：`bonsai-coder` 完成清单 1–5（worktree 未提交）。dispatcher 按过程线 self-check 审 diff：7 个文件 + 两个 `git mv`，全部在 `npm/` 内；Windows 两目录与 `name` 为 `bonsai-do-windows-{arm64,x64}`、`os` 仍 `["win32"]`；入口包 `optionalDependencies` 键与 shim 的 `win32 → windows` 包名映射正确（选 `.exe` 仍按 `win32`）；`publish.mjs` 的 `TARGETS` 与 `t.goos === "windows"` 正确；测试表加 `os` 字段、新增模拟 win32 用例，另把缺平台用例断言由 `process.platform` 改为 `${plat}`（域名内合理修正，保证在 Windows 上跑也正确）；范围外无改动。复跑验收 1–7 全部输出预期（old-names-gone / windows-dirs / entry-optional-deps / shim-windows-name / publish-targets / npm-tests-pass / verification-ok），npm 测试 10/10，Go build/vet/test、gofmt、`node --check`、`go generate` 无漂移。不派 reviewer。
