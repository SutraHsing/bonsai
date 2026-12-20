# Design — 术语统一

## 三层各司其职

- **status**（`task.json` 持久化）：阶段状态名，供路由与工具读取。
- **skill**（`bonsai-<phase>`）：阶段协议的所有者，由主会话执行——负责用户闸门、
  提交时机、状态推进、review 的逐条裁决。它可以对话用户，也可以操作 git。
- **subagent**（`bonsai-<phase>er`）：该阶段的无人值守 worker。不能问用户，
  不碰 git 与任务目录，只按任务文档与 refs 干活。

同一阶段在三层用同一词根；skill 是阶段名，worker 加 `-er` 区分角色。只有
implement 与 review 有 worker——plan 需要访谈用户、finish 需要确认归档与 git
操作，都归主会话，不硬凑对称。

| 阶段 | status | skill | subagent |
|---|---|---|---|
| 1 | `planning` | `bonsai-plan` | — |
| 2 | `implementing` | `bonsai-implement` | `bonsai-implementer` |
| 3 | `reviewing` | `bonsai-review` | `bonsai-reviewer` |
| 4 | `finishing` | `bonsai-finish` | — |
| 终态 | `finished` | — | — |

## 拒绝的替代方案

- **`bonsai-go-code` skill + `bonsai-coder` agent**：`go-code` 英文不自然；且
  coder 与 status/skill 的 implement 仍是两个词根，翻译层没消失；成对命名还暗示
  每个 skill 都配一个 agent，与 plan/finish 无 worker 的事实冲突。
- **保留 `bonsai-code` / `bonsai-check`**：diff 最小，但 implement↔code、
  review↔check 两处错位保留。
- **只改 status**：skill↔agent 错位仍在。

## 契约变化与影响

- **`task.json` status 值**：`executing` → `implementing`。这是 skill/hooks/工具
  共享的契约；项目未发布、无消费项目，不做旧值兼容——遇到 `executing` 时
  `advance` 自然报 `cannot advance from "executing"`。归档任务保持历史原样。
- **嵌入资产路径**：`.claude/agents/bonsai-code.md` → `bonsai-implementer.md`，
  `bonsai-check.md` → `bonsai-reviewer.md`。既有安装的升级由 `bonsai update`
  现行逻辑承担：旧文件未改则按退役资产删除，新文件安装；旧文件被改过则报告冲突
  保留。无需额外迁移代码。
- **源仓自身**：本任务执行中它的 `task.json` 会被旧二进制写成 `executing`；
  实现期间需由 dispatcher（非 subagent，任务目录对 coder 只读）改为
  `implementing`，否则新二进制的 `advance` 无法继续。

## 不变的

skill 名、流程语义、gate 条件、dispatch 协议、归档历史。
