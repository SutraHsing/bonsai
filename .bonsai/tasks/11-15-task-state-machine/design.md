# Design — CLI 核心：任务状态机

本任务引入两处边界：`internal/task` 包（状态机的唯一实现）和 task.json 的 schema
（skills、hooks、未来所有工具的共同契约）。故留此 design。

## 包布局

- `internal/task` — 状态机核心。`Store` 负责定位 `.bonsai/`、加载/列出/保存任务；
  `Advance` 按 gate 表校验并流转。不依赖 cmd，未来 hook 子命令直接复用。
- `cmd/bonsai` — 只做参数解析与输出。stdlib `flag`，每个子命令一个 FlagSet。

已否决的替代：

- 逻辑写在 `cmd/bonsai`：hook 机制（下一批任务）需要以子命令形式复用状态机，
  放 cmd 里无法 import。
- 引入 CLI 框架（cobra 等）：四个子命令用 stdlib flag 足够，违反 stdlib-first 约定。

## task.json schema（契约）

```json
{"status": "planning", "title": "one line", "finishedAt": "2026-11-15T12:00:00+08:00"}
```

- `status`：五态之一，必填。
- `title`：一行，必填。
- `finishedAt`：仅 finished 时存在，RFC 3339。

写文件一律经 `Store.Save`（ Marshal + 重写 task.json），CLI 外不写。

## 项目根定位

从 cwd 向上找含 `.bonsai/` 的目录为项目根；找不到则报错。
`task new` 允许 `.bonsai/tasks/` 不存在（自动创建），其余命令要求其存在。

## Gate 表

`Advance` 查表执行，gate 函数签名 `func(dir string) error`，错误信息点名缺什么：

| 转换 | gate |
|---|---|
| planning → executing | prd.md、implement.md 存在；context.jsonl ≥1 行合法 JSON |
| executing → reviewing | 无（清单完成度不可机器校验，由 skill 把关） |
| reviewing → finishing | 无（Verification 绿由 review 环节证明） |
| finishing → finished | 无；流转时写入 finishedAt |

gate 只覆盖「文件齐备性」这类可机器校验的规则；语义判断留在 skills。

## 任务寻址

`Resolve(arg string)`：空参数 → 恰好一个未完成任务则选中，否则报错列候选；
非空 → 先精确匹配目录名，再按「去掉 MM-DD 前缀的 slug」唯一后缀匹配，
歧义/无匹配报错。
