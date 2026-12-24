# Implement — release-automation

目标、边界与验收判据在 `prd.md`，设计取舍与外部契约在 `design.md`。代码在任务 worktree
`/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-automation`（分支 `release-automation`），
下面的相对命令都在那里运行；`bonsai` 命令、git 提交/合入由 dispatcher 执行。本任务**不发布任何新版本、不打 tag、不修改已有 Release**；
唯一允许触达真实 GitHub/npm 的命令是只读的 `--verify-only v0.1.2`。

```ref
{"ref": ".github/workflows/release.yml", "reason": "第 2 项加 Check release highlights 步骤"}
{"ref": ".github/workflows/ci.yml", "reason": "第 4 项扩 gofmt 到 scripts"}
{"ref": "internal/assets/sync/main.go", "reason": "独立 package main 用 go run 的写法参考"}
{"ref": "internal/assets/assets.go", "reason": "DistributeTag：无 bonsai-distribute 的 skill 不嵌入 tree"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "第 3 项 skill 的目标/不变量/完成标准写法判据"}
{"ref": "npm/publish.mjs", "reason": "semver 规则与 CI npm 发布行为参考；npm view/install 需显式 registry"}
{"ref": "internal/assets/sync_test.go", "reason": "TestLocalSkillsStayInRepo 要求 repo-local skill 有 .claude/skills 相对链接且 frontmatter 合规"}
```

1. **新增 Go 发布工具 `scripts/release/`。** 实现 `prd.md` 目标 2 与 `design.md` 第 1–3 节：

   - 目录 `scripts/release`，`package main`，仅用标准库；命令行 `go run ./scripts/release [--verify-only] <tag>`，恰好一个 tag 参数，格式校验与 `npm/publish.mjs` 的 semver 规则一致（保留 `v` 前缀）。
   - 外部 `git`/`gh`/`npm` 调用、sleep/clock、stdout/stderr 经依赖注入；业务函数不直接用 `os/exec`/`time.Sleep`，保证测试用 fake runner 离线快速运行（禁止真实 git/gh/npm/网络调用）。
   - 全量模式按顺序实现 preflight → ci → tag → workflow → 共享验证；`--verify-only` 跳过 preflight/ci/tag/workflow 只做共享验证。阶段错误前缀与成功最终行 `verified <tag>` 按 design.md 契约，验证细节（Release 正文/资产、npm 7 包 latest+README 轮询与 5 分钟超时、临时安装 `bonsai --version`、阶段信息）全部照 design.md 实现。
   - 所有 `npm` 调用都带 `--registry https://registry.npmjs.org`；不读/不输出任何 token。
   - 写 `scripts/release/*_test.go`：至少覆盖参数/用法错误（缺参数、多参数、未知 flag、非法 tag 格式）退出 2 并打印用法、全量成功路径（断言命令顺序与最终输出）、`--verify-only` 不调用任何 tag/push/run 查询、preflight 拒绝（非 main、已跟踪脏改动、未与 origin/main 同步、notes 缺失/首行错/未提交、tag 本地或远端已存在）、CI 等待中→成功与 CI 失败、tag 推送失败、Release 工作流等待/失败、Release 正文缺 Highlights/缺 Changelog/含 `chore(task):`/资产数或 checksums 不符、npm 部分包延迟（重试后成功）、npm 超时失败、README 校验、安装版本校验失败；用注入的假时钟/sleep 驱动重试与超时，不真实等待。
   判据：验收 1、2、6。

2. **Release 工作流加 Highlights 预检。** 在 `.github/workflows/release.yml` 的 `actions/checkout@v4` 步骤之后、`goreleaser/goreleaser-action@v6` 步骤之前插入以下原文：

   ```yaml
         - name: Check release highlights
           run: |
             notes=".github/release-notes/$GITHUB_REF_NAME.md"
             if [ ! -s "$notes" ] || [ "$(head -n 1 "$notes")" != "## Highlights" ]; then
               echo "::error::$notes must exist and start with '## Highlights'"
               exit 1
             fi
   ```

   步骤原文与上面完全一致（含缩进），其余步骤（setup-go、setup-node、GoReleaser、npm 发布）保持原样；reviewer 对照原文逐字核对。判据：验收 3。

3. **新增 repo-local 发版 skill `.agents/skills/bonsai-release/SKILL.md` 及其 `.claude/skills` 链接。** 写入以下原文（不加 `bonsai-distribute: true`；description 为单行 plain scalar，已避开 `: ` 与 YAML 指示符；正文不写 `git`/`gh`/`npm` 具体命令）：

   ````markdown
   ---
   name: bonsai-release
   description: Publishing a Bonsai release — prepare the version and highlights, use the repository release flow, and confirm the GitHub Release and npm packages are live. Use when cutting or publishing a Bonsai version.
   ---

   Publish a Bonsai version (a `vX.Y.Z` tag) so users can install it from the
   GitHub Release and npm, while every earlier version stays untouched.

   ## What the maintainer decides

   - Whether to release, and the version number.
   - The release highlights: a short, user-facing summary of what changed since
     the previous tag. Draft them from the commits when asked, but the
     maintainer confirms them; the automatic commit list is not the summary.
   - The highlights live in `.github/release-notes/<tag>.md` and must be
     committed on `main` before the tag is created. The release flow refuses a
     tag without them.

   ## Invariants

   - A pushed tag and a published npm version never move: never force-push,
     delete, or reuse a tag; never publish the same version twice. Fix a bad
     release by shipping the next version.
   - A GitHub Release body can be corrected or backfilled after publishing;
     that never changes the tag. Published npm metadata and READMEs cannot be
     changed, only a new version can carry a fix.
   - Publish only from a clean, up-to-date `main` with green CI. The
     repository release tool in `scripts/release` owns the mechanical steps
     (preflight, tag, waiting, verification); let it run to its verdict instead
     of reproducing its steps by hand.
   - A failure stops the release at that stage. Inspect the reported tag and run
     URL before deciding anything; do not blindly retry a tag push, failed
     workflow, or npm publish. Waiting for CI, the release workflow, or registry
     propagation is expected.
   - Credentials stay out of chat, commands, and shell history; CI publishes
     npm with the repository's stored secret.

   ## Done

   The release tool reports `verified <tag>`, which means:

   - the GitHub Release `<tag>` has all seven assets, opens with the
     hand-written `## Highlights`, and keeps a filtered `## Changelog`;
   - all seven npm packages (`bonsai-do` and the six platform packages) point
     their `latest` tag at the new version, the `bonsai-do` README is present,
     and an installed `bonsai` reports that version.

   If the tool has not reached that verdict, say what stage failed; do not
   describe the release as shipped.
   ````

   创建相对符号链接：`ln -s ../../.agents/skills/bonsai-release .claude/skills/bonsai-release`（`TestLocalSkillsStayInRepo` 要求，`git add` 时按 symlink 跟踪）。
   判据：验收 4、6。

4. **CI 的 gofmt 范围加入 scripts。** `.github/workflows/ci.yml` 中
   `run: test -z "$(gofmt -l cmd internal)"` 改为
   `run: test -z "$(gofmt -l cmd internal scripts)"`；其他不变。判据：验收 5、6。

5. **全套验证与验收。** 运行 Verification，全部符合预期后运行 `prd.md` 验收 1–5
   （验收 6 即 Verification；其中验收 2 会用真实网络/gh/npm 对 `v0.1.2` 做只读验证，可能需要几十秒）。

## Verification

整体命令，每行单独运行，行尾注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal scripts)"   # 退出 0；scripts/release 测试通过
node --test "npm/test/*.test.mjs"   # 全部通过，退出 0
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md   # 退出 0；资产树无漂移且无 bonsai-release
```

然后逐条运行 `prd.md` 的验收 1–5。

## Rollback

- 未提交时：删除 `scripts/release/`、`.agents/skills/bonsai-release/` 与 `.claude/skills/bonsai-release`，`git checkout -- .github/workflows/release.yml .github/workflows/ci.yml`。
- 已提交、未合入：在任务分支 `release-automation` 上 `git revert <commit>`。
- 合入后：`git revert <提交>`；本任务未发布任何版本，回滚不涉及 tag 或 npm。若日后使用工具执行过真实发布，回滚工具不会撤回已发布 tag/npm 版本（需按不变量发新版本）。

## Dispatcher notes（subagent 不执行）

- 过程线 `doc review: dispatch · code review: dispatch`：planning 完成后派 `bonsai-doc-reviewer` 审任务文档；coding 完成后派 `bonsai-reviewer` 审 diff。派发只给任务目录指针与一两句会话备注。
- 代码在 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-automation`，分支 `release-automation`，从更新后的 `main` 切出。coding 前由 dispatcher 创建：`git worktree add -b release-automation ../bonsai-worktrees/12-24-release-automation main`，再用 `bonsai task advance --worktree ../bonsai-worktrees/12-24-release-automation release-automation` 记录它（`bonsai task advance --worktree` 只记录已存在的 linked worktree，不会创建目录）。
- 主检出当前有未提交的 `.zcode/agents/bonsai-{coder,doc-reviewer,reviewer}.md` 改动（本地模型/思考等级配置，与本任务无关）：不纳入本任务、不复制进 worktree、不提交/stash/丢弃；worktree 从 `main` 提交切出不受影响。
- 本任务禁止真实发布：不要打 tag、不要调用全量模式 `scripts/release <tag>`、不要编辑任何 GitHub Release 或 npm 版本。验收 2 只允许 `--verify-only v0.1.2`，该模式只读。
- 验收 2 需要本机网络、已登录的 `gh` 与 `npm`（仓库发布验证一直用它们）；工具内所有 npm 调用必须显式使用 `https://registry.npmjs.org`，不要依赖本机 npmmirror 默认配置。若临时网络问题导致 verify-only 失败，重跑即可，注意区分工具缺陷与网络错误。
- 合入 `main`、推 `main`、等三系统 CI 绿（CI 现在会跑 `gofmt -l cmd internal scripts` 并包含 `scripts/release` 单测）；不推任何版本 tag，不发布 npm。之后归档任务目录并提交 `chore(task): archive 12-24-release-automation`。
