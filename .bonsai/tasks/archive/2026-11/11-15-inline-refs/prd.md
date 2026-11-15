# PRD — 内嵌 ref 取代 context.jsonl

## Goal

任务文档(prd/design/implement)用固定语法的内嵌 ref 行锚定上下文,context.jsonl 退役:
三个 phase skills 与 AGENTS.md harness block 同步改为 inline ref 表述;CLI 的 planning
gate 改为「任务文档提取出的 ref ≥1 条且 file 部分全部存在」;新增 `bonsai task refs`
提取命令供 dispatch 组装与未来 hook 复用。

{"ref": "internal/task/advance.go#planningGate", "reason": "被改造的 gate 现状:只数 context.jsonl 行数、不校验路径"}
{"ref": "AGENTS.md", "reason": "harness block 目前描述 context.jsonl,需改为 inline ref 表述"}

## Non-goals

- hook 机制(后续任务)
- fragment 的机器解析与校验(`#` 之后由 agent 按文件类型解释,gate 只校验 file 部分)
- 归档任务的 context.jsonl 迁移(历史原样保留)
- 非 repo 相对路径 ref(绝对路径、URL)

## Acceptance criteria

1. `go build ./...`、`go vet ./...`、`go test ./...` 通过;`gofmt -l cmd internal` 为空。
2. ref 语法提取:任务文档中行首 `{"ref": "..."}` 形态的 JSON 对象行被识别;
   `ref` 必填(repo 相对路径,可带 `#fragment`)、`reason` 可选;fenced code block
   内的示例行不被提取。
3. `bonsai task refs [task]` 以 JSONL 输出提取结果(doc/line/ref/fragment/reason);
   ref 指向的文件不存在时退出码非零并点名。
4. planning gate 变为:prd.md、implement.md 存在;任务文档 ref ≥1 条;每条 ref 的
   file 部分存在于项目根。context.jsonl 不再被要求。
5. gate 错误按序点名:missing prd.md → missing implement.md → no refs →
   missing ref path <path>。
6. 三个 phase skills 与 AGENTS.md harness block 改为 inline ref 表述;live 文档
   `grep -r context.jsonl` 无命中(归档目录除外)。
7. 本任务文档自身使用 inline ref;实现完成后删除本任务的 context.jsonl,且
   `./bonsai task refs` 在本任务上输出非空、路径全部存在。
