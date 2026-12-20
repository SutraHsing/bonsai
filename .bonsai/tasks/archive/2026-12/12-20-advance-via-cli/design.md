# Design — skill 对 task.json 的写入改走 CLI

本任务不改 Go 代码的行为，改的是 skill、harness block 与 README 的文字，外加一条守住
这些文字的测试。三处取舍记录于此，随后是 coder 逐字采用、reviewer 逐字核对的目标措辞。

## 规则只写在 harness block

- 「task.json 只由 CLI 写」和 `bonsai` 缺失时停下询问写进 AGENTS.md 的 harness block，在
  lifecycle 一行之后加两行；四个 phase skill 的步骤只写要跑的命令。
- 为什么是这里：harness block 常驻上下文，skill 步骤被略读时规则仍在；规则只有一份，
  不会在五个 skill 之间漂移。
- 已否决：每个流转步骤各写一遍失败处理——五处重复，措辞迟早不一致，每个 skill 还多付
  上下文。只改 skill、harness block 不动——规则只在 skill 被完整读到时才成立。

{"ref": "AGENTS.md", "reason": "harness block 的 lifecycle 段，两行的插入位置"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "单一来源与正向表述的依据"}

## 失败不回退手改（访谈已定）

- `bonsai` 命令不存在：停下，询问用户并等待——这一条写进 harness block。
- `bonsai task advance` 被 gate 拦下：按报错修任务文档，重跑——这一条不写：CLI 独占写入
  已经排除手改，按报错修复重跑是默认行为，写出来是 no-op（审查期间用户裁决精简）。
- 已否决：命令缺失时自查 gate 后手改——兼容没有二进制的环境，但留了一条绕开机器 gate
  的路；review 阶段本来就要求 agent 能跑 git，二进制在 PATH 上不是新增一类依赖。
- 已否决：skill 里写 `go run ./cmd/bonsai` 之类的替代调用——那是源仓的开发便利，不是
  消费项目的形态。

{"ref": "internal/task/advance.go", "reason": "报错点名缺什么，是「按报错修文档」的依据"}

## skill 不再复述 gate 条件

- bonsai-plan step 6 去掉复述 gate 条件的那句，改以 `bonsai task advance` 的报错为准；
  条件本身仍由 step 2（prd.md）、step 4（implement.md）、step 5（refs）要求。
- 为什么：复述是环境的缓存，会和 `planningGate` 漂移；命令的报错不会。
- 已否决：保留一句并注明以命令为准——两份说法照样会漂。

{"ref": "internal/task/advance.go#planningGate", "reason": "gate 条件的正本"}

## 目标措辞

**bonsai-plan step 1**（其下的 json 代码块删除）：

> 1. **Open the task.** For new work, run `bonsai task new <slug> <title>`; it creates `.bonsai/tasks/{MM-DD-slug}/` with a `planning` `task.json` and prints the directory.

**bonsai-plan step 6**（标题由 Pass the gate, then advance on approval 改为 Advance on approval）：

> 6. **Advance on approval.** Present all the task docs to the user and ask for approval to start; only on approval run `bonsai task advance <slug>` — it checks the planning gate and moves the task to `coding` — and continue with the bonsai-code skill.

**bonsai-code step 3、bonsai-review step 3**：只替换句尾。`set "status": "reviewing"`
换成 `run bonsai task advance <slug>`；`set "status": "finishing"` 换成
`run bonsai task advance <slug>`。

**bonsai-finish step 2**：

> 2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` (it stamps `finished` and `finishedAt`), then move the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, and commit the move — `chore(task): archive <slug>` — bringing the task docs into the repo with this single commit.

advance 必须先于移目录：`Store.List` 跳过 `archive/`，移走之后 CLI 就找不到这个任务了。

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 1 与 step 6"}
{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "step 3 句尾"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "step 3 句尾"}
{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "step 2"}
{"ref": "internal/task/store.go#Store.List", "reason": "跳过 archive/：advance 先于移目录的原因"}
{"ref": "internal/task/store.go#Store.New", "reason": "task new 的实际行为：建目录、写 planning 的 task.json、返回目录名"}

**harness block**（lifecycle 一行之后插入）：

> `task.json` is written by the bonsai CLI alone: `bonsai task new` opens a task, `bonsai task advance` moves it.
> When `bonsai` is missing, stop and ask the user.

**README**（update 一段之后插入）：

> `bonsai task` owns the task lifecycle: `new <slug> <title>` opens a task,
> `advance [task]` moves it to its next status, refusing the move when its gate
> fails. The phase skills run them for you; when `bonsai` is missing, they stop and
> ask for it. `list`, `status` and `refs` are there for looking.

{"ref": "README.md", "reason": "update 一段之后是插入位置"}

## 守卫测试

- 新文件 `internal/assets/skills_test.go`，测试专用，不加生产代码。辅助函数
  `taskJSONWriters(fsys fs.FS, harness string) []string` 返回问题列表，干净时为空。
- 四条规则：
  1. plan、code、review、finish 四个 SKILL.md 都含 `bonsai task advance`；
  2. plan 的 SKILL.md 含 `bonsai task new`；
  3. `.agents/skills/bonsai-*` 下的 SKILL.md 都不含 `"status":`（writing-for-agents 是引入的
     外部 skill，不在其列）；
  4. harness block 含两个命令。
- `TestSkillsWriteTaskJSONViaCLI` 四个子测试：`embedded assets` 跑真实的 `FS()` 与
  `HarnessBlock()`；其余三个各用一份 `fstest.MapFS` 违规夹具，对应一条规则——读错路径的
  检查会静默通过，反例证明每条规则都咬得住。
- 字面量 `"status":` 只抓得到 JSON 形式的手改，其他措辞靠 review。
- 已否决：不加测试、靠 review——这次要补的缺口正是「文字约定没人守」。断言整句措辞——
  太脆，改一个词就红。

{"ref": "internal/assets/sync_test.go", "reason": "守卫测试的现有风格"}
{"ref": "internal/assets/update_test.go#newTestSet", "reason": "fstest.MapFS 注入夹具的惯例"}
{"ref": "internal/assets/assets.go", "reason": "FS() 与 HarnessBlock()"}

## 契约变化与影响

- **消费项目多了一个运行时依赖**：工作流从纯文件变成「文件 + 会话里可执行的 `bonsai`」。
  已有安装通过 `bonsai update` 拿到新的 skill 与 harness block，不需要迁移代码。
- **版本偏斜是已知风险**：skill 写的是裸命令 `bonsai`，PATH 上若是旧二进制，`advance`
  会写入旧的状态名。本任务不处理。
- **源仓自身**：本机没有安装 `bonsai`，本任务自己的流转由 dispatcher 用
  `go run ./cmd/bonsai task advance` 执行；这是源仓的便利，不进 skill。
- **subagent 不受影响**：coder 与 reviewer 对任务目录只读，不运行 bonsai 命令。

{"ref": ".claude/agents/bonsai-coder.md", "reason": "任务目录只读规则，保持不变"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "任务目录只读规则，保持不变"}

## 审查期间的更正（用户裁决，2026-12-20）

- 措辞精简：README 去掉 `bonsai` 须在 PATH 上的说明，只说 `bonsai` 缺失时 skill 停下询问；
  harness block 第二行相应缩成一句。AGENTS.md 是常驻上下文，尽量简洁。
- reviewer 指出「run both at each approved transition」不准（`new` 只在任务打开时运行），
  随上一条一并改为 run them for you。

## 不变的

CLI 行为、gate 条件、状态链、读取方式（直接读文件）、dispatch 协议、用户闸门、归档历史。
