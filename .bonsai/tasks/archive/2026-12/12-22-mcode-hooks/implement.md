# Implement — MCode Hooks：把 SessionStart hook 接入 MiniMax Code

按顺序逐项完成；每项完成判据成立才算完成。目标文本逐字采用；其余行为以 design.md 与 prd.md 为准。
任务 worktree 在 `../bonsai-worktrees/12-22-mcode-hooks`，从 `main`（2e92230）切出的分支 `mcode-hooks`；
所有代码修改与提交都在该 worktree 里，验证里的基线用 `main`。任务文档在主 checkout。

1. **skill 通用 frontmatter 与 bind 句**：把 5 个 `.agents/skills/*/SKILL.md` 的第 3 行整行替换为下列逐字文本（不要动 `description:` 这个 key 的冒号）：
   - `bonsai-start`: `description: Start this session's work on a bonsai task — establish the session task, then route on its status to the phase skill. Use when the user wants to start or resume bonsai task work, or new work arrives in a session with no task.`
   - `bonsai-plan`: `description: Planning a task — interview the user and write the task docs later phases execute. Use when the session task is in planning.`
   - `bonsai-code`: `description: Coding phase of an active task — dispatch the bonsai-coder subagent to work the implement.md checklist. Use when task status is coding.`
   - `bonsai-review`: `description: Reviewing phase of an active task — dispatch the bonsai-reviewer subagent to audit the diff against the task docs and fix what it finds, or, after a self-check, ask whether to finish. Use when task status is reviewing.`
   - `bonsai-finish`: `description: Finishing phase of an active task — land the commits, archive the task. Use when task status is finishing.`
   另把 `.agents/skills/bonsai-start/SKILL.md` step 1 的 bind 句逐字换成：
   ``   With the session task settled — new or picked — run `bonsai task bind <task>`, adding `--session <id>` when the harness exports no session id (MCode: this session's id from your context); when it fails for want of a session id, say so and carry on unbound.``
   然后运行 `go generate ./internal/assets` 同步嵌入副本。
   ```ref
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "description 与 step 1 bind 句"}
   {"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
   {"ref": "internal/assets/skills_test.go", "reason": "skill 资产测试"}
   ```
   判据：PRD 验收 2 的 YAML 解析命令全部 OK；`grep -n -- '--session' .agents/skills/bonsai-start/SKILL.md` 命中 step 1；`go test ./internal/assets -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd'` 通过；再跑一次 `go generate ./internal/assets` 无 diff。

2. **平台 `mcode` 基础**：`internal/assets/platforms.go` 加 `PlatformMCode Platform = "mcode"`，`AllPlatforms` 末尾
   追加 `PlatformMCode`。`cmd/bonsai/main.go`：`initUsage` / `updateUsage` 平台列表加 `,mcode`；
   `platformLabel` 加 `PlatformMCode → "MCode"`；`selectPlatforms` 两条 `no platform selected` 文案改为
   `no platform selected: pass --platform claude,opencode,codex,zcode,mcode or --platform all`，
   数字越界文案改为 `invalid platform number %q (choose 1-5 or: claude, opencode, codex, zcode, mcode)`。
   `cmd/bonsai/main_test.go`、`internal/assets/platforms_test.go`、`internal/assets/init_test.go` 里依赖平台集合/数量/菜单顺序的断言同步更新
   （含交互菜单出现 `5) mcode (MCode)`、`all` 含 mcode、`init_test.go:135` 的 `Init(AllPlatforms)` 平台期望加 `mcode`）。`PlatformOf` 不加分支。
   ```ref
   {"ref": "internal/assets/platforms.go", "reason": "平台常量与顺序"}
   {"ref": "cmd/bonsai/main.go", "reason": "usage、label、交互文案"}
   {"ref": "internal/assets/platforms_test.go", "reason": "平台测试"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "CLI 交互测试"}
   {"ref": "internal/assets/init_test.go", "reason": "AllPlatforms 全量初始化测试的平台期望"}
   ```
   判据：`go test ./internal/assets -run 'Platform|Parse' -v` 与 `go test ./cmd/bonsai -run 'Init|Platform' -v` 全部 PASS，覆盖 `--platform mcode` 解析、`all` 含 mcode、重复值折叠、未知名报错列出 mcode；选平台文案有断言：EOF/纯空白输入报错含 `,mcode`，越界数字报 `1-5` 与 `mcode`。

3. **MCode hook 规格**：`internal/assets/hooks.go` 加常量 `MCodeConfig = ".minimax/hooks.json"`；
   `hookSpecFor` 加 `case PlatformMCode`：`file: MCodeConfig`、`parents: []string{"hooks"}`、matcher 空、
   process false。更新注释：MCode 项目文件忽略 `enabled`，注册不写开关也不产生 `HookNotes`；只认 command。
   测试放 `internal/assets/hooks_test.go`（沿用现有风格）。
   ```ref
   {"ref": "internal/assets/hooks.go", "reason": "hookSpec 与注册/摘除实现"}
   {"ref": "internal/assets/hooks_test.go", "reason": "现有 ZCode/Claude hook 测试契约"}
   ```
   判据：`go test ./internal/assets -run Hook -v` 全部 PASS，且已有 ZCode/Claude 断言逐条保留；新增覆盖 MCode：
   空文件注册后逐字节等于 PRD 的期望文件；文件不存在时创建；全空白当 `{}`；已有其它顶层键、其它事件、`SessionStart` 其它分组保留，`1.0`/`1e3`/超 float64 整数/<a&b> 原样，本工具条目追加在数组末尾且无 `events` 层、无新增 `enabled`；顶层 `"enabled": false` 原样保留且不产生提示；条目已在（带额外字段）文件逐字节不变、返回未添加；只认 command 形式——`process` 形式条目不算我们的（`HookRegistered` false、注册会追加 command 条目、摘除不删 process 条目）；摘除只删本工具条目、空组连删、别组保留、无条目不写；`hooks.SessionStart` 非数组、`hooks` 非对象、非法 JSON、根非对象报错并指明 `.minimax/hooks.json` 且不写。

4. **init / update 接线与信任行**：`cmd/bonsai/main.go` 的 `hookTrustLine` 加
   `case assets.PlatformMCode: return "MCode needs this project's hook turned on: Settings → Hooks → Project"`。
   检查 `Init`/`Update` 在 `AllPlatforms` 加 `mcode` 后自动按 spec 读取/注册/摘除；同步更新 `hooks.go`、`init.go`、`update.go` 里列举 hook 配置文件的注释，加入 `.minimax/hooks.json`。按新平台集合修正现有测试：`internal/assets/hooks_test.go` 中现有用 `PlatformCodex` 充当“无 hook 平台”的 codex 用例，以及 `internal/assets/update_test.go` 里旧清单默认仅 claude 的用例，经复核在新平台集合下仍应通过，不改写它们；`init_test.go` 里 `Init(AllPlatforms)` 的 `platforms` 期望加 `mcode`（第 2 项已列）；所有 `--platform all` 相关测试补上 mcode hook 与清单 `hooks` 的期望；`cmd/bonsai/hook_test.go` 加 MCode 信任行测试。
   ```ref
   {"ref": "internal/assets/init.go#Init", "reason": "init 先读校验后写、按 hookSpecs 注册"}
   {"ref": "internal/assets/update.go#Update", "reason": "update 的 hook 计划、冲突、摘除"}
   {"ref": "internal/assets/update_test.go", "reason": "update 现有测试"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "CLI hook 输出与信任行测试"}
   ```
   判据：`go test ./internal/assets -count=1` 与 `go test ./cmd/bonsai -count=1` 全部 PASS；新增覆盖：`Init` 选 mcode 写 `.minimax/hooks.json`、清单 platforms/hooks 为 mcode、不创建 `.claude/settings.json`/`.zcode/config.json`；`Init --platform all` 同时写三个平台配置且 `hooks` 清单按规范顺序含 claude、zcode、mcode；init 输出含 MCode 信任行；update 幂等、手工删除条目报冲突且 `--force` 加回、取消 mcode 摘除条目并清清单、配置不合法时 init/update 都不写任何文件；`PlatformMCode` 的 HooksAdded/HookNotes 行为正确。

5. **会话身份、前缀、输出格式与根锚定**：
   - `internal/task/session.go`：导出 `const PlatformMCode = "mcode"`（可把现有平台常量块改为含它）；`SessionIdentity` 按 design 第 3 节顺序加 MCode 分支（`MCODE_APP_SCHEME`、`MINIMAX_HOOKS_DIR`、`MINIMAX_PROJECT_DIR` 任一非空 → `"", PlatformMCode`）；`ResolveSession` 在 `envPlatform == PlatformMCode` 时总带 `mcode` 前缀；`bindingNames` 候选加 `mcode-<id>.json`（顺序：精确、`<id>.json`、`zcode-<id>.json`、`claude-<id>.json`、`mcode-<id>.json`，排除与精确名重复者）。更新相关注释。
   - `cmd/bonsai/main.go#runSessionStartHook`：根锚定先 `MINIMAX_PROJECT_DIR`，再 `CLAUDE_PROJECT_DIR`，再 cwd；当 `envPlatform == task.PlatformMCode` 时 stdout 输出 `fmt.Fprintln(os.Stdout, line)`（空行静默，写失败 `hookFailed`），`HookErrorLine` 也纯文本；其余平台保持 JSON 信封。
   - 测试修改：`internal/task/session_test.go` 加身份/前缀/候选名用例；`cmd/bonsai/hook_test.go` 的 `sessionVars` 列表加入 `MCODE_APP_SCHEME`、`MINIMAX_HOOKS_DIR`、`MINIMAX_PROJECT_DIR`（并更新其注释：MCode 的 Bash shell 自带 `MCODE_APP_SCHEME`，不隔离会让旧测试进入纯文本/前缀分支而失败）；新 MCode 用例在 `noSession(t)` 之后用 `t.Setenv` 显式设置标志。
   ```ref
   {"ref": "internal/task/session.go#SessionIdentity", "reason": "身份判定表与注释"}
   {"ref": "internal/task/session.go#ResolveSession", "reason": "前缀规则"}
   {"ref": "internal/task/session.go#bindingNames", "reason": "候选名列表"}
   {"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "根锚定与输出格式"}
   {"ref": "internal/task/session_test.go", "reason": "现有会话测试"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "sessionVars 隔离与 hook 输出测试"}
   ```
   判据：`go test ./internal/task -run 'Session|Bind|LookupBinding' -v` 与 `go test ./cmd/bonsai -run 'Hook|Bind' -v` 全部 PASS，覆盖：MCode 三个标志任一存在 → 平台 mcode、id 空；`CLAUDECODE` 仍优先于 MCode 标志；MCode 标志优先于 `ZCODE_SESSION_ID`（避免绑到外层 ZCode id）；`MCODE_APP_SCHEME` 环境变量为空串按没设算；`ResolveSession` 在 mcode 平台对 stdin/--session 来源的合法 id 都带 mcode 前缀，其它平台原规则不变；`bind --session` 在 MCode 环境写 `mcode-<id>.json` 且无无前缀文件；候选名读得到 `mcode-<id>.json`、精确名优先、解析失败不试候选；hook 在 MCode 环境输出纯文本一行且无 `{`、空行静默、错误行纯文本；非 MCode 环境仍输出 JSON 信封；`MINIMAX_PROJECT_DIR` 优先于 `CLAUDE_PROJECT_DIR` 与 cwd 诱饵；两者都无效回退 cwd。

6. **CLI 输出与 README**：`README.md` 的 Install 一节按以下内容改写：
   - 平台列表加 MiniMax Code (`mcode`)，示例加 `bonsai init --platform mcode`；
   - hook 段落把 "When `claude` or `zcode` is selected ... `.zcode/config.json`" 扩成三个平台并加入 `.minimax/hooks.json`；在 ZCode 句之后补一句逐字：
     以下逐字一句：
     MiniMax Code reads its project hook from `.minimax/hooks.json` and injects its plain-text output; turn the hook on once in MCode's Settings → Hooks → Project — editing the entry switches it off again.
   - 提交清单句改成：Commit `.bonsai/assets.json`, and when `claude` or `mcode` is selected `.claude/settings.json` or `.minimax/hooks.json`: ...（保留其后的解释文字）。
   不要写用户级 hooks 的注册。
   ```ref
   {"ref": "README.md", "reason": "Install 一节"}
   {"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 输出信任行"}
   ```
   判据：PRD 验收 3、4、6、7、8、9、10、11、12 的 shell 检查逐条符合；`grep -n 'mcode\|\.minimax/hooks.json\|Settings → Hooks → Project\|switches it off again' README.md` 各有命中。

7. **全套验证**：逐条跑 PRD 的 Acceptance criteria 1–12 与下面的 Verification，结果记入最终汇报；真实 hook 探针结论已写在 design 第 1 节，无需重跑。

## Verification

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets && git diff --exit-code internal/assets/tree internal/assets/harness.md   # 无输出
git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive   # 无输出
```

每条验收判据见 `prd.md` 的 “Acceptance criteria” 1–12，逐条按其命令与预期结果执行。

## Rollback

- 未提交时：`git checkout -- cmd internal README.md .agents/skills`，再删掉新增的测试文件（若有），重跑 `go generate ./internal/assets`。
- 已提交后：`git revert <commit>`；生成的 `.minimax/hooks.json` 中各平台条目由 update 摘除或手工删。
- 探针残留：已删除 `~/.minimax/hooks.json`、`/tmp/mcode-hook-probe*`，无需回滚。

## Dispatcher notes

- 实测探针（2026-12-22，00:11）：临时用户级 `~/.minimax/hooks.json` + 新会话得到 stdin
  `{"source":"startup","hook_event_name":"SessionStart","session_id":"mvs_d6aab468b54d4585bc4838f3e9c7e31c",...}`，
  与 `session_create` 返回的 session id 一致；hook 环境含 `MINIMAX_HOOKS_DIR`、`MINIMAX_HOOKS_DATA`、
  `MINIMAX_PROJECT_DIR`、`CLAUDE_PROJECT_DIR`、`CODEX_PROJECT_DIR`，**不含 `MCODE_APP_SCHEME`**；
  plain stdout `BONSAI-PROBE-CONTEXT-7Q3` 在新会话首条回复被逐字引用。
- 已清理探针文件；探针新建的两个测试会话留在 MCode 历史里，不影响仓库。
- `go test` 在 MCode 的 Bash 工具里跑，shell 自带 `MCODE_APP_SCHEME=minimax-cn`；所以测试必须按第 5 项清掉三个 MCode 标志，否则旧用例会进 MCode 分支。
- worktree：`../bonsai-worktrees/12-22-mcode-hooks`（分支 `mcode-hooks`）；任务目录在主 checkout。
- 收尾与落地 dogfood（2026-12-22，用户要求继续收尾并让当前项目有可验证环境）：确认 `mcode-hooks` 提交
  （`00b357c`、`6d2bad2`）与归档 `1a31b37` 均已在 `main`，删除 worktree
  `../bonsai-worktrees/12-22-mcode-hooks` 与分支 `mcode-hooks`（was `6d2bad2`），清掉 `/tmp`
  验收与探针临时文件。`.gitignore` 的 “Dogfood runtime artifacts” 加入 `.minimax/hooks.json`
  （与 `.claude/settings.json`、`.zcode/config.json` 同列），生成的 hook 配置不入库。
  `go install ./cmd/bonsai`（main `e0500e3`，含 MCode 平台）后在仓库根目录
  `bonsai update --platform claude,opencode,zcode,mcode`：退出 0，输出
  `AGENTS.md: harness block unchanged`、`manifest: .bonsai/assets.json (version dev)`、
  `platforms: claude, opencode, zcode, mcode` 与信任行 `MCode needs this project's hook turned on:
  Settings → Hooks → Project`；写出 `.minimax/hooks.json`（sha256
  `09b3d415d270da842cf3fb41bf213afedf3fc5d47d6577b72bd47049f25d70a8`），清单 `platforms` 为
  `claude, opencode, zcode, mcode`、`hooks` 为 `claude, zcode, mcode`；重跑无文件写入、无冲突。
  在仓库根目录按 MCode SessionStart 环境（`env -i PATH HOME MINIMAX_HOOKS_DIR=$PWD/.minimax
  MINIMAX_PROJECT_DIR=$PWD CLAUDE_PROJECT_DIR=$PWD`，stdin `session_id=mvs_demo`）跑
  `bonsai hook session-start`：退出 0，纯文本一行 `[bonsai] no session task · 5 unfinished ·
  /bonsai-start`；带 shell 自带 `MCODE_APP_SCHEME` 的同一命令输出相同；非 MCode 环境（`ZCODE_SESSION_ID`）
  仍是 `hookSpecificOutput` JSON 信封。当前项目因此有可验证的 `.minimax/hooks.json` 与项目根输出；
  MCode 真实会话里触发仍须在 Settings → Hooks → Project 手工打开一次（未读写 MCode 设置状态）。
