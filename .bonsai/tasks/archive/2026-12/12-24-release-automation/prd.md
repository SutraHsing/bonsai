Process: prd.md + design.md + implement.md · doc review: dispatch · code review: dispatch

# PRD — release-automation

## Goal

把 Bonsai 的发版流程拆成“自动化负责机械步骤、repo-local skill 只负责目标与判断”两层：

1. **发布前硬校验**：`.github/workflows/release.yml` 在 GoReleaser 之前检查 `.github/release-notes/<tag>.md` 存在且首行是 `## Highlights`，缺失或格式不对则整个 Release 工作流失败（不创建 Release、不发布 npm）。
2. **Go 发布工具**：新增独立 Go 工具 `scripts/release`（`package main`，用 `go run ./scripts/release` 运行，不增加 `bonsai` CLI 子命令），自动化以下步骤并给出清晰阶段输出与失败原因：
   - 全量模式 `go run ./scripts/release <tag>`：校验 tag 格式；preflight（在 `main`、无已跟踪改动、与 `origin/main` 同步、notes 文件已提交到 HEAD 且首行 `## Highlights`、tag 本地与远端均不存在）→ 等待该提交的 CI 成功（若仍在排队/运行则轮询）→ 创建并推送 annotated tag → 等待 tag 对应的 Release 工作流成功 → 验证 GitHub Release 与 npm 发布结果 → 验证临时安装产物版本正确。
   - 验证模式 `go run ./scripts/release --verify-only <tag>`：不校验本地 git 状态、不打 tag、不等待工作流，只验证给定版本的 GitHub Release、7 个 npm 包、README 与临时安装版本，用于发布后复核或失败恢复后重查。
   - 验证内容：GitHub Release 正文去掉开头空行后的首个非空行（TrimSpace 后）为 `## Highlights`、存在一行（TrimSpace 后）等于 `## Changelog`、且无任何行包含 `chore(task):`；资产共 7 个且含 `checksums.txt`；7 个 npm 包（入口包与六个平台包）`dist-tags.latest` 均为目标版本；`bonsai-do@<version>` 的 README 含 `npm install --global bonsai-do`；临时目录安装 `bonsai-do@<version>` 后 `bonsai --version` 输出 `bonsai v<version>`。npm registry 传播延迟只对验证等待做轮询重试（默认最多 5 分钟、每 10 秒），不对已失败的 tag/工作流/发布做自动重试。
   - 成功时最后一行输出 `verified <tag>`；失败时非零退出并标明失败阶段（preflight / ci / tag / workflow / release / npm / install）。
3. **Repo-local 发版 skill**：新增 `.agents/skills/bonsai-release/SKILL.md`，不加 `bonsai-distribute: true`，只在 Bonsai 仓库内使用、不随 `bonsai init` 分发；并按仓库现有约定在 `.claude/skills/bonsai-release` 创建指向 `../../.agents/skills/bonsai-release` 的相对符号链接（现有 `TestLocalSkillsStayInRepo` 要求，也便于本仓库 Claude Code 发现）。内容面向 agent 与维护者，采用 goal-driven 风格：只写目标、人工决策（版本号、是否发版、Highlights 内容可由 agent 起草但需维护者确认）、不变量（发布后的 tag 与 npm 版本不可变、失败不回退重打 tag、修复发新版本、历史 Release 回填只改正文不动 tag、凭据不进聊天或历史）、完成标准与失败处理；除指向仓库发布自动化外，不写具体 `git`/`gh`/`npm` 命令步骤。
4. **CI 覆盖新 Go 代码**：`.github/workflows/ci.yml` 的 Linux 格式检查范围从 `cmd internal` 扩到 `cmd internal scripts`；`go vet ./...`、`go build ./...`、`go test ./...` 自动覆盖 `scripts/release` 及其测试。

背景：`v0.1.2` 的发版由维护者手工串起“等 CI 绿、打 tag、等 Release 工作流、核对 Release 正文与资产、轮询 npm latest/README、临时安装验证、回填历史 Release 正文”等步骤；本次把可自动化的部分固化为 Go 工具与工作流预检，把判断与例外留给精简 skill。仓库是 Go 项目，维护者更熟悉 Go，且用户不希望为发布增加 JS/TS 或扩大 `bonsai` CLI 表面。

## 现状与改后

| 位置 | 现状 | 改后 |
|---|---|---|
| `scripts/release/` | 不存在 | 新增 Go 发布工具与单测（fake 外部命令、注入 sleep/时钟，`go test ./...` 离线可跑） |
| `.github/workflows/release.yml` | tag 触发后直接 GoReleaser 再发布 npm；缺少 notes 时不报错，只生成无 Highlights 的正文 | GoReleaser 之前增加 Highlights 预检步骤，失败即停止 |
| `.agents/skills/bonsai-release/SKILL.md` | 不存在 | 新增 repo-local 发版 skill（无 `bonsai-distribute`，不嵌入 `internal/assets/tree`） |
| `.claude/skills/bonsai-release` | 不存在 | 指向 `../../.agents/skills/bonsai-release` 的相对 symlink（与现有 repo-local skill 一致） |
| `.github/workflows/ci.yml` | 格式检查只覆盖 `cmd internal` | 覆盖 `cmd internal scripts` |
| `bonsai` CLI、`npm/publish.mjs`、`.goreleaser.yaml` | — | 不改 |

```ref
{"ref": ".github/workflows/release.yml", "reason": "第 1 项加 Highlights 预检，必须排在 GoReleaser 之前"}
{"ref": ".goreleaser.yaml", "reason": "release.header 读取 .github/release-notes/<tag>.md；不变"}
{"ref": ".github/workflows/ci.yml", "reason": "第 4 项扩 gofmt 覆盖 scripts"}
{"ref": "internal/assets/assets.go", "reason": "DistributeTag 与 SyncedDirs：无 bonsai-distribute 的 skill 不嵌入 tree、不随 init 分发"}
{"ref": "internal/assets/sync_test.go", "reason": "TestLocalSkillsStayInRepo 要求本地 skill 有 .claude/skills 相对链接并通过 frontmatter 校验"}
{"ref": "internal/assets/sync/main.go", "reason": "package main 工具放在仓库内用 go run 执行的先例"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "第 3 项 skill 的目标/指针/完成标准写法判据"}
{"ref": "npm/publish.mjs", "reason": "npm 发布验证需绕开本机 npmmirror 默认 registry，显式指定 registry.npmjs.org"}
```

## Non-goals

- 不增加或修改 `bonsai` CLI 的命令、参数与用户文档（README 不改）。
- 不改 `npm/publish.mjs`、`.goreleaser.yaml`、npm 包结构或平台包命名；不在本任务中发布新版本、打新 tag、修改任何已有 GitHub Release 或 npm 版本。
- 不把版本号选择或 Highlights 撰写自动化；工具只校验并发布维护者已提交的版本与 notes 文件。
- 不自动重试已失败的 tag 推送、Release 工作流或 npm 发布；不对已存在 tag 强推或覆盖。
- 不将新 skill 分发到用户项目，不改变嵌入资产清单（`internal/assets/tree` 文件数保持 26）。
- 不引入第三方 Go/Node 依赖；不改其他 workflow。

## Acceptance criteria

1–6 在任务 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-24-release-automation` 运行，改动范围相对 `git merge-base main HEAD`。

1. 发布工具单测通过（覆盖全量成功路径、`--verify-only` 不打 tag/不等待工作流、preflight 各类拒绝、CI 失败、Release 工作流失败、验证失败/重试、Release 正文与资产校验）：`go test ./scripts/release -count=1 >/dev/null && echo release-tool-tests` 输出 `release-tool-tests`。
2. 工具对现有已发布版本做只读验证成功且不产生副作用：`out="$(go run ./scripts/release --verify-only v0.1.2)" && [ "$(printf '%s\n' "$out" | tail -1)" = "verified v0.1.2" ] && echo release-verify-only` 输出 `release-verify-only`。
3. Release 工作流在 GoReleaser 之前硬校验 Highlights 文件且该检查真能拦住缺失文件：`grep -q 'release-notes/\$GITHUB_REF_NAME.md' .github/workflows/release.yml && awk '/Check release highlights/{a=NR} /goreleaser-action/{g=NR} /Publish npm packages/{p=NR} END{exit !(a&&g&&p&&a<g&&g<p)}' .github/workflows/release.yml && guard="$(awk '/- name: Check release highlights/{f=1} f&&/run: \|/{g=1;next} g&&/^      - /{exit} g{sub(/^          /,""); print}' .github/workflows/release.yml)" && GITHUB_REF_NAME=v0.1.2 sh -c "$guard" && ! GITHUB_REF_NAME=v9.9.9 sh -c "$guard" >/dev/null 2>&1 && echo release-preflight` 输出 `release-preflight`。
4. Repo-local skill 存在、frontmatter 正确、有 `.claude/skills` 相对链接且不嵌入分发资产：`test -f .agents/skills/bonsai-release/SKILL.md && grep -q '^name: bonsai-release$' .agents/skills/bonsai-release/SKILL.md && grep -q '^description: ' .agents/skills/bonsai-release/SKILL.md && ! grep -q '^bonsai-distribute:' .agents/skills/bonsai-release/SKILL.md && [ "$(readlink .claude/skills/bonsai-release)" = ../../.agents/skills/bonsai-release ] && [ ! -e internal/assets/tree/.agents/skills/bonsai-release ] && echo release-skill` 输出 `release-skill`。
5. CI 格式检查覆盖 `scripts`：`grep -q 'gofmt -l cmd internal scripts' .github/workflows/ci.yml && echo ci-gofmt` 输出 `ci-gofmt`。
6. Verification 全套通过：`go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal scripts)" && node --test "npm/test/*.test.mjs" >/dev/null && go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md && echo verification-ok` 输出 `verification-ok`。
