# PRD — CLI 核心：任务状态机

## Goal

`bonsai` CLI 拥有 task.json 生命周期的读写与流转：`task new` / `task list` /
`task status` / `task advance` 四个命令。CLI 是 task.json 的唯一写入口；状态严格单向
（planning → executing → reviewing → finishing → finished），advance 强制 gate 校验。

流程上不回退：计划或代码在后续阶段被发现有问题时，在当前状态下修订 docs/代码，
不引入状态回退命令。

## Non-goals

- archive 目录搬迁、journal 记录（留在 bonsai-finish skill 手工流程，后续任务再 CLI 化）
- current session 指针、hook 机制、`bonsai init`
- 把四个 phase skills 改为调用 CLI（紧随其后的下一个任务）

## Acceptance criteria

每条都可由命令或文件内容验证：

1. `go build ./...`、`go vet ./...`、`go test ./...` 全部通过。
2. `bonsai task new foo 标题文字` 创建 `.bonsai/tasks/{MM-DD-foo}/task.json`，
   内容为 `{"status":"planning","title":"标题文字"}`。
3. `bonsai task list` 逐行输出未完成任务：目录名、status、title。
4. `bonsai task status [task]` 输出单个任务的 status 与 title；省略参数且只有一个
   未完成任务时选中它，否则报错并列出候选。
5. `bonsai task advance` 在 planning 任务缺少 prd.md / implement.md / context.jsonl
   条目时失败，退出码非零，错误信息点名缺什么。
6. gate 文件齐备时，advance 将 planning → executing 并写回 task.json。
7. executing → reviewing、reviewing → finishing 无文件 gate，直接流转；
   finishing → finished 时写入 `finishedAt`（RFC 3339）。
8. advance 对 finished 任务报错（终态不可流转）。
9. 任务寻址：参数可为完整目录名（`11-15-foo`）或唯一 slug 后缀（`foo`）；
   歧义或无匹配时报错。
