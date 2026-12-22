# Implement — MCode Subagents：把 bonsai subagents 适配成 MiniMax Code custom agents

按顺序逐项完成；每项完成判据成立才算完成。目标文本与格式以 design.md 为准，验收以 prd.md 为准。
任务 worktree 在 `../bonsai-worktrees/12-23-mcode-subagents`，分支 `mcode-subagents`，从 `main` 切出；
所有代码修改与提交都在该 worktree 里，验证基线用 `main`。任务文档与 `bonsai` 命令留在主 checkout。

1. **渲染 MCode custom agent**（`internal/assets/render.go`）：
   - 新增 `yamlQuoted(s string) string`：返回 `'` + 把 `s` 中每个 `'` 换成 `''` + `'`。
   - 新增 `agentDisplayName(name string) string`：`strings.Split(name, "-")`，对每个非空段首 rune 用
     `unicode.ToUpper` 大写，`strings.Join(parts, " ")`（`bonsai-doc-reviewer` → `Bonsai Doc Reviewer`）。
   - `RenderAgentFiles` 保留现有三个输出，另输出 key `.minimax/agents/` + `def.name` + `/agent.md`，内容逐字模板：

     ```
     ---
     name: <def.name>
     description: <yamlQuoted(def.description)>
     x-mavis:
       displayName: <yamlQuoted(agentDisplayName(def.name))>
     ---
     ```
     后接一个空行（`\n\n`）与 `def.body`（与现有 opencode 输出同样的 `fmt.Sprintf("---\n...\n---\n\n%s", ...)`）。
   - 更新 `RenderAgentFiles` 注释为四平台布局。
   - `internal/assets/render_test.go`：更新 `TestRenderAgentFiles` 的期望 key 集合为 8 个（含
     `.minimax/agents/demo/agent.md`、`.minimax/agents/other/agent.md`），断言 demo 的 MCode 输出逐字为：

     ```markdown
     ---
     name: demo
     description: 'Demo "agent"'
     x-mavis:
       displayName: 'Demo'
     ---

     Line one.
     Line two.
     ```
     另加测试：`agentDisplayName("bonsai-doc-reviewer") == "Bonsai Doc Reviewer"`；`yamlQuoted("It's: ok")` 得到
     `'It''s: ok'`（或等价通过 `RenderAgentFiles` 断言单引号转义）。

   ```ref
   {"ref": "internal/assets/render.go", "reason": "RenderAgentFiles 与 parseAgentFile"}
   {"ref": "internal/assets/render_test.go", "reason": "渲染输出测试风格"}
   {"ref": ".claude/agents/bonsai-coder.md", "reason": "canonical agent 正本格式"}
   ```
   判据：PRD 验收 2 的测试与文件检查成立；`go test ./internal/assets -run 'TestRender' -count=1` 通过。

2. **平台归属与过滤**（`internal/assets/platforms.go`）：
   - `PlatformOf` 增加 `case strings.HasPrefix(path, ".minimax/"): return PlatformMCode, true`。
   - `internal/assets/platforms_test.go`：`TestPlatformOf` 加 `.minimax/agents/bonsai-coder/agent.md` → `PlatformMCode`；
     `TestFilterFilesByPlatform` 的 files 加 `.minimax/agents/a/agent.md`，断言 opencode,codex 与 claude 选择
     都过滤掉它，并增加 mcode 保留它的期望（共享 skill 仍保留）。
   ```ref
   {"ref": "internal/assets/platforms.go", "reason": "PlatformOf 前缀表与 FilterFiles"}
   {"ref": "internal/assets/platforms_test.go", "reason": "平台归属与过滤测试"}
   ```
   判据：PRD 验收 11 通过。

3. **MCode 路径映射与 update 语义**（新文件 `internal/assets/mcode.go` + `init.go` + `update.go`）：
   - `mcode.go` 实现 design 第 3 节：`MCodeAgentsPrefix`、`mcodeDataDir()`、`isMCodeAgent()`、`assetPath()`。
     `mcodeDataDir` 依序 trim 判空 `MINIMAX_DATA_DIR`、`MAVIS_DATA_DIR`，否则 `os.UserHomeDir()/.minimax`；
     `os.UserHomeDir` 错误包装为含 `locating MCode data directory` 的错误。
   - `init.go`：`Result` 增加 `MCodeAgentsDir string`；`Init` 在选中 mcode 时、写任何文件前调用
     `mcodeDataDir()` 预检并记录 `filepath.Join(dataDir, "agents")`；写资产循环改用 `assetPath(dir, f.Path)`。
   - `update.go`：`Result` 的 `MCodeAgentsDir` 仅在本 pass 的 `res.Files` 含 `isMCodeAgent` 时设置为
     `filepath.Join(dataDir, "agents")`；live 读取/写入与退役删除都用 `assetPath`；live 循环前若存在
     MCode agent 先预检数据目录；按 design 第 4 节：
     * live：`disk == f.SHA256` 跳过；仅当 `!force && disk != baseSHA[f.Path] && !(disk == "" && isMCodeAgent(f.Path))`
       才记 conflict；否则写新内容。
     * retired：`isMCodeAgent(f.Path)` 时直接 `continue`（不删、不冲突、不 carried，manifest 丢弃该条）；其余保持原逻辑。
   - 更新 `init.go` / `update.go` / `assets.go` 顶部注释，说明 MCode 用户级路径映射与退役保留规则。
   ```ref
   {"ref": "internal/assets/init.go", "reason": "写入循环、预检顺序、Result 字段"}
   {"ref": "internal/assets/update.go", "reason": "live/retired 循环、冲突判定、Result"}
   {"ref": "internal/assets/assets.go", "reason": "Manifest 与嵌入 FS 约定"}
   ```
   判据：`go test ./internal/assets -run 'TestUpdate' -count=1` 通过（含下面第 6 项新增用例）。

4. **嵌入树、同步测试与 frontmatter 守卫**：
   - `internal/assets/sync_test.go` 的 `isRenderedPath` 加 `strings.HasPrefix(path, ".minimax/agents/")`，并更新
     “three rendered prefixes” 注释为四个。
   - `internal/assets/frontmatter_test.go`：在 `frontmatterProblems` 的 walk 回调开头，若是
     `isMCodeAgent(path)`（或 `strings.HasPrefix(path, MCodeAgentsPrefix)`）则直接返回 nil 跳过；更新
     `frontmatterProblems` 与 `yamlIndicators` 附近注释，说明 MCode canonical agent 用嵌套 `x-mavis:` 与
     单引号标量、由 `TestRenderAgentFiles` 精确模板和 `TestRenderedAgentsMatchRoot` 钉住格式，所以不套用
     通用 plain-scalar 子集；不要豁免 `.opencode/agents/` 或 `.zcode/agents/`。在
     `TestShippedFrontmatterUniversalYAML` 增加 fixture：path `.minimax/agents/demo/agent.md`，doc 含
     `description: 'Demo: x'` 与两行 `x-mavis:\n  displayName: 'Demo'`，want nil；保留现有
     `.claude/agents/demo.md` 反例。
   - 运行 `go generate ./internal/assets`，生成 `internal/assets/tree/.minimax/agents/bonsai-{coder,doc-reviewer,reviewer}/agent.md`。
   - 检查生成文件符合 design 第 2 节模板（frontmatter 用单引号，displayName 三条正确）。
   ```ref
   {"ref": "internal/assets/sync_test.go", "reason": "isRenderedPath 与渲染集一致性测试"}
   {"ref": "internal/assets/sync/main.go", "reason": "生成器清空重写 tree/"}
   {"ref": "internal/assets/frontmatter_test.go", "reason": "通用 frontmatter 守卫与反例测试"}
   ```
   判据：PRD 验收 2 成立；`go test ./internal/assets -run 'TestRenderedAgentsMatchRoot|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestShippedFrontmatterUniversalYAML' -count=1` 通过。

5. **CLI 输出**（`cmd/bonsai/main.go`）：
   - `runInitWith` 与 `runUpdate` 在 `platforms: ...` 输出之后加：

     ```go
     if res.MCodeAgentsDir != "" {
         fmt.Printf("MCode custom agents: %s (user-level, outside the project)\n", res.MCodeAgentsDir)
     }
     ```
   - `cmd/bonsai/main_test.go`：`TestRunInitOutput` 在开头自己 `t.Setenv("MINIMAX_DATA_DIR", t.TempDir())`，
     断言输出包含 `MCode custom agents: <该目录>/agents (user-level, outside the project)`；
     `TestRunInitPlatformFlags/all` 的 manifest 文件计数由 23 改为 26；新增用例（各自
     `t.Setenv("MINIMAX_DATA_DIR", t.TempDir())`，不依赖包级 TestMain 目录）覆盖 `init --platform claude`
     不含该行且自己的数据目录未创建 `agents`、`init --platform mcode` 含该行。
   ```ref
   {"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 输出位置"}
   {"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 输出位置"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "CLI 输出测试"}
   ```
   判据：PRD 验收 3、8 的 CLI 输出成立。

6. **测试隔离与现有测试适配**：
   - 在 `internal/assets` 与 `cmd/bonsai` 各加一个 `TestMain`（新建 `internal/assets/mcode_test.go` 可放前者；
     `cmd/bonsai/testmain_test.go` 放后者）：`os.MkdirTemp("", ...)`，`os.Setenv("MINIMAX_DATA_DIR", dir)`，
     `code := m.Run()`，`os.RemoveAll(dir)`，`os.Exit(code)`。
   - `internal/assets/init_test.go`：`diskSum` 改为读 `assetPath(dir, rel)`（可用 `t.Helper()` 帮助函数）；
     `TestInitFreshProject` 文件计数 23 → 26、注释改为五个平台、检查列表加三个 `.minimax/agents/...` 逻辑路径，
     并断言实际文件在 `<MINIMAX_DATA_DIR>/agents/...` 且项目根无 `.minimax/agents`；
   - `internal/assets/update_test.go`：`writePreLicenseBaseline` 等写真实嵌入资产的地方改用 `assetPath`
     落盘；调用方与 `TestUpdateAgentRename` 各自用 `isolateMCodeData(t)`（`t.Setenv("MINIMAX_DATA_DIR", t.TempDir())`
     并 `t.Setenv("MAVIS_DATA_DIR", "")`）确保与执行顺序无关；`TestUpdateAgentRename` 的基线不含 platforms
     默认 claude，实际不触及 mcode，加隔离后仍验证 `res.Files` 三项 claude agents 不变。
   - `internal/assets/hooks_test.go`：使用真实嵌入集的 `Init(AllPlatforms)` 等用例继续使用包级隔离数据目录；
     需要清理或断言数据目录时调用 `isolateMCodeData(t)`。
   - 新增 `internal/assets/mcode_test.go` 用例（全部用 `t.Setenv` 指定独立数据目录，避免顺序依赖）：
     * 数据目录解析优先级：`MINIMAX_DATA_DIR` trim 后非空优先于 `MAVIS_DATA_DIR`；仅 `MAVIS_DATA_DIR`；
       两者未设时（`t.Setenv("MINIMAX_DATA_DIR", "")`、`t.Setenv("MAVIS_DATA_DIR", "")`、
       `t.Setenv("HOME", ...)`）用 `$HOME/.minimax`；空白 trim 视为未设。
     * `init --platform mcode`（`Init`）：三个 agent 写到 `<data>/agents/<name>/agent.md`、非 symlink、
       字节等于嵌入副本；项目无 `.minimax/agents`；manifest 平台/文件/哈希正确；`res.MCodeAgentsDir` 正确。
     * `update`：缺失重装（删 `<data>/agents` 后 `Update` 无 conflict、写回三个文件、manifest 不变）；
       修改 → conflict 且保留，`--force` 覆盖，随后干净；基线外已有同名用户文件 → conflict，`--force` 覆盖；
       取消选择 mcode → 不删文件、不报错、manifest 去掉三项；另一独立数据目录的项目依次 deselect/reselect
       mcode（未修改文件）→ 第二次无冲突重新记录基线；保留被改文件的项目直接 reselect mcode → conflict，
       `--force` 后覆盖。
   ```ref
   {"ref": "internal/assets/init_test.go", "reason": "Init 测试的 manifest 计数与磁盘校验"}
   {"ref": "internal/assets/update_test.go", "reason": "Update 测试与 writePreLicenseBaseline"}
   {"ref": "internal/assets/hooks_test.go", "reason": "使用真实嵌入集的 Init/Update 用例"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "CLI 测试的 init/update 调用"}
   ```
   判据：PRD 验收 5、6、7、9 成立；`go test -count=1 ./...` 全绿且不触碰真实 `~/.minimax`。

7. **README**（`README.md`）：在 hook 说明段之后、`Restart your agent session and run` 之前插入一段，
   内容至少逐字包含以下短语：`bonsai-coder`、`bonsai-doc-reviewer`、`bonsai-reviewer`、
   `~/.minimax/agents/<name>/agent.md`、`MINIMAX_DATA_DIR`、`MAVIS_DATA_DIR`、`.minimax/agents/`、
   `shared by every Bonsai project`、`leaves the files in place`、`Restart MCode sessions`。
   语义覆盖：默认路径与 env 覆盖顺序；manifest 逻辑路径与 update 冲突/缺失重装；用户级共享与取消选择保留；
   重启 MCode 会话加载；删除 agent 可手工清理。不要写 symlink 或项目级 agents。
   ```ref
   {"ref": "README.md", "reason": "Install 一节"}
   ```
   判据：PRD 验收 10 的 grep 全部命中；README 段落与 design 第 5 节一致。

8. **全套验证与记录**：在 worktree 逐条跑 PRD Acceptance criteria 1–12 与 Verification，把结果摘要、
   失败/修复记录与命令输出要点写入本任务 `implement.md` 的 Dispatcher notes（主 checkout 的任务目录，
   由调度者维护）。

## Verification

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md
git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive .agents/skills .claude/agents
```

每条验收判据见 `prd.md` 的 “Acceptance criteria” 1–12，逐条按其命令与预期结果执行。

## Rollback

- 未提交时：在 worktree `git checkout -- internal cmd README.md`，删除新增的 `internal/assets/mcode.go`、
  `internal/assets/mcode_test.go`、`cmd/bonsai/testmain_test.go`（若有），再 `go generate ./internal/assets`
  恢复嵌入树。
- 已提交后：`git revert <commit>`；测试隔离用临时目录随进程清理，不会触碰真实 `~/.minimax`。
- 若 dogfood 阶段执行过真实安装，手工删除 `~/.minimax/agents/bonsai-*` 三个目录即可恢复。

## Dispatcher notes

- 会话：MCode 会话 id `mvs_2400e42f892f4f58ac7738c6fd08e39b`，已用
  `bonsai task bind --session ... 12-23-mcode-subagents` 绑定（MCode 无环境会话 id）。
- 任务文档在主 checkout 的 `.bonsai/tasks/12-23-mcode-subagents/`；代码在 worktree
  `../bonsai-worktrees/12-23-mcode-subagents`（分支 `mcode-subagents`），从 `main` 当前 HEAD 切出。
- 本任务开工时 MCode 还没有 `bonsai-doc-reviewer` / `bonsai-reviewer` / `bonsai-coder` custom agent；
  doc review 与 code review 的 dispatch 会用 MCode `task` 工具按相应 role 说明执行（doc review 只读审核；
  code review 为 repair pass），并在返回后记录。
- doc review 已 dispatch（2026-12-23，verifier 按 `bonsai-doc-reviewer` 规则只读审核）。采纳并修订：
  (1) 通用 frontmatter 守卫会检查新嵌入的 `.minimax/agents/*/agent.md`，决策为仅跳过该前缀并加 fixture，
  写入 design §2、implement 步骤 4 与 PRD 验收 2；(2) PRD 验收 7 的重新选择场景改为独立项目/数据目录，
  并补充保留修改文件直接重选的 conflict 分支；(3) cmd/bonsai 新 CLI 用例与优先级测试用独立 `t.Setenv`；
  (4) `writePreLicenseBaseline` 与 `TestUpdateAgentRename` 加 `isolateMCodeData`；(5) `cmd/bonsai/main_test.go`
  的清单计数 23 → 26 纳入 implement 步骤 5；(6) design 修正 live 冲突的 manifest 语义（记录新目标哈希，
  仅退役冲突 carried）。doc review 指出的 `TestUpdateAgentRename` 平台集合问题经复核：该用例 `writeBaseline`
  不写 platforms，`readManifest` 默认 claude，live 本不含 mcode；仍加隔离消除潜在顺序依赖。
- 测试必须在包级 TestMain 隔离 `MINIMAX_DATA_DIR`，否则现有 `Init(AllPlatforms)` / UPDATE 用例会把
  agents 写进用户真实 `~/.minimax/agents`。
- 编码：`bonsai-coder` 角色由 worker 携带规则执行；checklist 1–7 全部完成，实现在 worktree 提交
  `4baeb5b Adapt Bonsai subagents for MiniMax Code`（分支 `mcode-subagents`，基线 `9889372`）。
  改动 22 个文件（新增 `internal/assets/mcode.go`、`mcode_test.go`、`cmd/bonsai/testmain_test.go` 与
  三个嵌入 MCode agent）。
- 本地复核与 code review：`bonsai-reviewer` 角色由 worker 携带规则做 repair pass，未发现缺陷、未改代码；
  复跑 `go build ./... && go vet ./... && go test -count=1 ./...` 全绿，`gofmt -l cmd internal` 空，
  `go generate ./internal/assets` 后无 diff，范围守恒 diff 为空，AC 2/11 定向测试通过，Ruby YAML 解析
  三个 MCode agent 成功；AC 3–8 黑盒脚本 105 条断言全部通过；AC 9 隔离核验 `go test` 前后真实
  `~/.minimax/agents/bonsai-*` 为空；AC 10 README 9 个短语全部命中。
- 收尾与落地 dogfood（2026-12-23）：`mcode-subagents`（`4baeb5b`）已快进合入 `main`，删除 worktree
  `../bonsai-worktrees/12-23-mcode-subagents` 与分支；在 `main` 复跑全套 Verification 全绿。
  `go install ./cmd/bonsai` 后，在仓库根执行 `bonsai update --platform claude,opencode,zcode,mcode`：退出 0，
  输出三个 `.minimax/agents/bonsai-{coder,doc-reviewer,reviewer}/agent.md` 逻辑路径与
  `MCode custom agents: /Users/sutra/.minimax/agents (user-level, outside the project)`；真实用户目录
  `~/.minimax/agents/bonsai-*/agent.md` 均已写入普通文件（非 symlink），manifest 23 个文件含 3 个 mcode
  agents；仓库 tracked 文件无意外改动（`git status --short` 仍只有其它未跟踪任务目录与 `.workbuddy/`）。
  未在真实 MCode 会话中重启验证加载（需重启 MCode 会话；当前会话不动态刷新 custom agent 列表）。
- 相关实证细节见 design.md 第 1 节（2026-12-23 从 MCode app.asar 核验）。
