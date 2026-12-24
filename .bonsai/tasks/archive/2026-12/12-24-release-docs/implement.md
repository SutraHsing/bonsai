# Implement — release-docs

目标、边界与验收判据在 `prd.md`，设计取舍在 `design.md`。代码在任务 worktree
`/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-docs`（分支 `release-docs`），
下面的相对命令都在那里运行；`bonsai` 命令与合入、打 tag、回填 Release 由 dispatcher 执行。
派发 coding 前 dispatcher 会先建好 worktree，并把主检出 `README.md` 上用户未提交的 Install 段排版改动复制进去作为起点；
第 1 项把它替换为最终文本。

```ref
{"ref": "README.md", "reason": "第 1 项替换 Install 段"}
{"ref": "npm/bonsai-do/package.json", "reason": "第 2 项确认入口包清单无需改 files"}
{"ref": "npm/publish.mjs", "reason": "第 2 项 README 经 cpSync 随入口包暂存"}
{"ref": "npm/test/publish.test.mjs", "reason": "第 3 项添加 README 暂存断言"}
{"ref": ".goreleaser.yaml", "reason": "第 4 项加 release.header 模板与 changelog 过滤"}
{"ref": ".github/workflows/release.yml", "reason": "确认发布工作流无需修改；验收 7–8 的发布路径"}
{"ref": ".agents/skills/writing-for-users/SKILL.md", "reason": "用户文档措辞判据；三种安装方式保留为例外"}
```

1. **重写 `README.md` 的 `## Install` 段。** 把 `## Install` 节（到 `Then run` 之前）替换为下面的原文（注意代码块闭合、无行尾空格、`Or install it with npm:` 后空一行再开代码块）。用户明确要求三种安装方式都直接可见，覆盖 `writing-for-users` 里替代安装方式压缩成一句的默认规则，不要合并或删减：

   ````markdown
   ## Install

   The command is `bonsai`. Install it with Go:

   ```sh
   go install github.com/SutraHsing/bonsai/cmd/bonsai@latest
   ```

   Or install it with npm:

   ```sh
   npm install --global bonsai-do
   ```

   Or download a prebuilt archive from the
   [latest release](https://github.com/SutraHsing/bonsai/releases/latest).
   ````

   从 `Then run` 开始的段落及之后各节保持原样。判据：验收 1。

2. **新增 `npm/bonsai-do/README.md`。** 写入以下原文（全部链接用 GitHub 绝对地址，不用相对路径）：

   ````markdown
   # Bonsai 🌳

   A meticulous, agent-native workflow toolkit for coding agents.

   Bonsai gives a coding agent a task lifecycle to follow — planning, coding,
   reviewing, finishing — written down in your repository and driven by skills,
   subagents, and task docs instead of a long chat history.

   ## Install

   Requires Node.js 18 or newer.

   ```sh
   npm install --global bonsai-do
   ```

   This installs the `bonsai` command with prebuilt binaries for macOS, Linux,
   and Windows on arm64 and x64.

   To install with Go or a prebuilt archive instead, see the
   [installation section](https://github.com/SutraHsing/bonsai#install) of the
   repository README.

   ## Quick start

   Run `bonsai init` in your project's root and choose the coding-agent platforms
   to install for — Claude Code, OpenCode, Codex, ZCode, and MiniMax Code. Restart
   your agent session and run `/bonsai-start`.

   ## Commands

   ```text
   bonsai init    install the workflow assets into the current directory
   bonsai update  sync installed assets against .bonsai/assets.json
   bonsai task    task lifecycle: new, list, status, advance, bind
   bonsai hook    SessionStart hook: one line naming the session task, or silence
   ```

   ## Links

   - [Repository](https://github.com/SutraHsing/bonsai)
   - [Releases](https://github.com/SutraHsing/bonsai/releases)
   - [License](https://github.com/SutraHsing/bonsai/blob/main/LICENSE)
   - [Third-party licenses](https://github.com/SutraHsing/bonsai/blob/main/THIRD_PARTY_LICENSES.md)
   ````

   `npm/bonsai-do/package.json` 与 `npm/publish.mjs` 不改：`cpSync` 会复制整个目录，npm 也总是打包包根 README.md。判据：验收 2。

3. **发布测试断言 README 随入口包暂存。** 在 `npm/test/publish.test.mjs` 的 dry-run 用例里（入口包检查处，`assert.ok(statSync(path.join(entryDir, "bin", "bonsai.js")).mode & 0o111);` 之后）加：

   ```js
       assert.equal(
         readFileSync(path.join(entryDir, "README.md"), "utf8"),
         readFileSync(path.join(repoRoot, "npm", "bonsai-do", "README.md"), "utf8"),
       );
   ```

   其余测试不动。判据：验收 3。

4. **GoReleaser 增加 Highlights 头与 changelog 过滤。** 改 `.goreleaser.yaml`：
   - `changelog` 段改为：

     ```yaml
     changelog:
       sort: asc
       filters:
         exclude:
           - '^chore\(task\):'
     ```

   - 文件末尾追加（注释说明约定，模板里的路径相对仓库根）：

     ```yaml
     release:
       # Hand-written highlights for a tag: .github/release-notes/<tag>.md
       header: '{{ with readFile (printf ".github/release-notes/%s.md" .Tag) }}{{ . }}{{ "\n" }}{{ end }}'
     ```

   改完在 worktree 运行 `/tmp/gr-owam09/goreleaser check`（v2.20.7；若临时二进制不存在，从 GitHub Releases 下载 v2.20.7 到同路径再跑），预期退出 0 并输出 `1 configuration file(s) validated`。`.github/workflows/release.yml` 不改。判据：验收 4。

5. **新增三个版本的 Highlights 文件。** 目录 `.github/release-notes/`，每个文件只有 `## Highlights` 段与列表项，末尾保留换行。

   `.github/release-notes/v0.1.0.md`：

   ````markdown
   ## Highlights

   - First public release: install Bonsai with `go install github.com/SutraHsing/bonsai/cmd/bonsai@latest` or unpack a prebuilt archive for macOS, Linux, or Windows (arm64 and x64).
   - Ships the four-phase workflow — `bonsai-plan`, `bonsai-code`, `bonsai-review`, and `bonsai-finish` — with subagents, task docs, inline refs, and a SessionStart hook.
   - `bonsai init` installs the workflow assets for Claude Code, OpenCode, Codex, ZCode, and MiniMax Code; `bonsai update` keeps them in sync.
   ````

   `.github/release-notes/v0.1.1.md`：

   ````markdown
   ## Highlights

   - `bonsai-do` is now published on npm: `npm install --global bonsai-do` installs the `bonsai` command on macOS, Linux, and Windows (arm64 and x64).
   - The Windows platform packages are published as `bonsai-do-windows-arm64` and `bonsai-do-windows-x64`, completing support for all six targets.
   ````

   `.github/release-notes/v0.1.2.md`：

   ````markdown
   ## Highlights

   - The [`bonsai-do` npm package](https://www.npmjs.com/package/bonsai-do) now has a README with install steps, a quick start, and the command overview.
   - GitHub Release notes now open with hand-written highlights before the automatic changelog, which no longer lists internal task-archive commits.
   ````

   判据：验收 5。

6. **全套验证。** 运行 Verification，全部符合预期后逐条走 `prd.md` 的验收 1–6（7–8 由 dispatcher 在合入并发布后执行）。

## Verification

整体命令，每行单独运行，行尾注释是预期。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 退出 0；测试各包 ok
node --test "npm/test/*.test.mjs"   # 全部通过，退出 0
node --check npm/bonsai-do/bin/bonsai.js && node --check npm/publish.mjs   # 退出 0
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md   # 退出 0；资产树无漂移
```

然后逐条运行 `prd.md` 的验收 1–6；验收 7–8 留给合入后的回填与发布。

## Rollback

- 未提交时：`git checkout -- README.md .goreleaser.yaml npm/test/publish.test.mjs`，删除 `npm/bonsai-do/README.md` 与 `.github/release-notes/`。
- 已提交、未合入：在任务分支 `release-docs` 上 `git revert <commit>`。
- 合入后、未推 `v0.1.2`：`git revert <提交>`（若已回填 `v0.1.0`/`v0.1.1` 且要撤销，用 `gh release edit --notes-file` 写回原正文）。
- 已推 `v0.1.2` 并发布：npm 版本不可撤回，需升版本修复；GitHub Release 正文可用 `gh release edit` 修正。

## Dispatcher notes（subagent 不执行）

- 过程线 `doc review: dispatch · code review: dispatch`：planning 完成后派 `bonsai-doc-reviewer` 审任务文档；coding 完成后派 `bonsai-reviewer` 审 diff。每次派发只给任务目录指针与一两句会话备注。
- 代码在 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-docs`，分支 `release-docs`，从更新后的 `main` 切出；`bonsai task advance --worktree <dir> release-docs` 记录它。
- 主检出的 `README.md` 有用户未提交的 Install 段排版改动：建好 worktree 后先把主检出的 `README.md` 复制到 worktree（保住用户改动作为 coder 的起点），再在主检出 `git checkout -- README.md` 保持 `main` 干净；不要丢弃用户改动进提交历史。worktree 内最终文本由第 1 项覆盖。
- 本地已下载 GoReleaser v2.20.7 到 `/tmp/gr-owam09/goreleaser`；coder 在清单第 4 项用 `goreleaser check` 验证 `.goreleaser.yaml`。design.md 已记录 `release.header` 的 `readFile` 与换行行为依据 v2.20.7 源码 `internal/pipe/release/body.go`、`internal/tmpl/tmpl.go`。
- 合入 `main`、推 `main`、等三系统 CI 绿。若在打 tag 前有其他任务合入 `main`（如 `12-23-workflow-polish`、`12-24-modern-go-cleanups`、`12-22-workbuddy-platform`），先看 `git log v0.1.1..HEAD --oneline`，把它们的用户可见改动补进 `.github/release-notes/v0.1.2.md` 并提交到 `main`，再打 tag。
- 回填历史 Release（在 `main` 上、notes 文件合入后，幂等守卫防重复）：

  ```sh
  for tag in v0.1.0 v0.1.1; do
    if [ "$(gh release view "$tag" -R SutraHsing/bonsai --json body --jq .body | head -1)" != "## Highlights" ]; then
      gh release view "$tag" -R SutraHsing/bonsai --json body --jq .body > "/tmp/$tag-body.md"
      { cat ".github/release-notes/$tag.md"; printf '\n'; cat "/tmp/$tag-body.md"; } > "/tmp/$tag-notes.md"
      gh release edit "$tag" -R SutraHsing/bonsai --notes-file "/tmp/$tag-notes.md"
    fi
  done
  ```

  然后跑验收 7。
- 推 tag：`git tag -a v0.1.2 -m "v0.1.2" && git push origin v0.1.2`。Release 工作流用仓库 secret `NPM_TOKEN` 发布 GitHub Release `v0.1.2`（7 个资产）与 7 个 npm 包 `0.1.2`。等 Release 工作流成功（`gh run list` / `gh run view`），再跑验收 8；npm 新版本元数据（含 README 字段）可能有数分钟延迟，期间不要重复发布。
- 若 `v0.1.2` 发布失败：按失败步骤记录；GoReleaser 模板错误会在创建 Release 前失败且 npm 不发布，修好后重新打 tag（已推旧 tag 需先处理）或升 `v0.1.3`；npm 网络/2FA 问题按已记入记忆的本地发布兜底方法处理，不在聊天或 shell 历史暴露 token。
- 验证收尾与发布结果后，按 bonsai-finish 流程提交归档并推 `main`。
- 过程记录（2026-12-24）：`bonsai-doc-reviewer` 审阅任务文档提出 9 条（GoReleaser 正文换行、验收判据加强、`goreleaser check` 编入清单、ref 编号等）已全部修订；`bonsai-coder` 完成清单 1–6，验收 1–6 与 Verification 全绿，dispatcher 复跑验收 1–6 通过（readme-install / npm-readme / npm-readme-staged / goreleaser-release-notes / release-notes-files / verification-ok，`goreleaser check` 输出 `1 configuration file(s) validated`）；`bonsai-reviewer` 审阅 diff 干净通过、无需修复。编码提交 `4c026ce Add the npm package README and release highlights` 快进合入 `main`（`d52fb50..4c026ce`），worktree 与分支已删除，任务目录归档到 `.bonsai/tasks/archive/2026-12/12-24-release-docs`。随后推 `main` 等 CI 绿，执行历史 Release 回填与 `v0.1.2` 发布验收。
