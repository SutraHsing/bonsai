Process: prd.md + implement.md · doc review: skipped (规则单一、文档短) · code review: dispatch (ref 语法是长期契约，planning gate 依赖提取器)

# PRD — inline ref 改用 ```ref 围栏块

## Goal

任务文档里的 inline ref 从裸 JSON 行改为写在带 `ref` 语言标签的围栏块里
(```` ```ref ```` ... ```` ``` ````)，markdown 预览时渲染成代码块而不是正文段落。
提取器只从 `ref` 围栏块提取；其他围栏(无标签 ```` ``` ````、```` ```json ```` 等)
和围栏外的行一律不提取。bonsai-plan skill 与 AGENTS.md harness block 同步改为
围栏写法。

```ref
{"ref": "internal/task/refs.go#scanDoc", "reason": "提取器现状：围栏内一律跳过"}
{"ref": "internal/task/refs_test.go#TestExtractRefs", "reason": "现有提取用例与写法"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 4 步的 ref 写作指引与示例"}
{"ref": "AGENTS.md", "reason": "harness block 的 inline ref 表述"}
{"ref": "internal/assets/assets.go", "reason": "根副本是正本，tree/ 与 harness.md 由 go generate 同步"}
```

## 契约(ref 语法)

- 活 ref 写在一个以 ```` ```ref ```` 开头的围栏块内，闭合行为 ```` ``` ````；
  块内每行一个 JSON 对象，允许行首缩进(列表项内)，空行忽略；一个块可容纳多条 ref。
- 块内每个非空行都必须是以 `{"ref":` 起、能解析的 JSON 对象，且 `ref` 的 file
  部分(第一个 `#` 之前)非空；否则报错点名 `doc:line`，行号是块内该行在文档中的行号。
- 未闭合的 ```` ```ref ```` 块扫到文件尾，照常提取。
- 所有其他围栏以及围栏外的行一律不提取：围栏外的裸 `{"ref": ...}` 行是普通文本，
  不报错也不是 ref。
- `ref` / `reason` 字段、`#fragment` 语义、`bonsai task refs` 的 JSONL 输出格式、
  planning gate 的判定均不变。

## Non-goals

- 无语言标签围栏的启发式区分(已否决：规则 tricky)
- 归档任务文档的迁移(历史原样保留)
- fragment 的机器解析与校验
- README、子代理各自的重述(仍以 `{"ref": ...}` 行表述，与新写法相容)

## Acceptance criteria

1. `go test ./internal/task -run TestExtractRefs -v` 全部 PASS，用例覆盖：
   ```` ```ref ```` 块内多条 ref 全部提取且 Line 为 JSON 行号；列表项缩进的
   ```` ```ref ```` 块可提取；无标签围栏与 ```` ```json ```` 围栏内的 ref 行不提取；
   围栏外裸 `{"ref": ...}` 行不提取也不报错；块内空行忽略；块内畸形 JSON 或缺
   file 部分报错并点名 `doc:line`；未闭合块扫到文件尾。
2. `go test ./...`、`go vet ./...` 通过；`gofmt -l cmd internal` 为空。
3. `.agents/skills/bonsai-plan/SKILL.md` 第 4 步与 `AGENTS.md` harness block 改为
   `ref` 围栏写法，示例本身用 ```` ```ref ```` 块；`go generate ./internal/assets`
   后 `go test ./internal/assets` 通过(副本已同步，且重新生成无 diff)。
4. 既有行为不回退：`go test ./internal/task` 中 Refs、planning gate 相关测试通过；
   `bonsai task refs` 输出结构不变。
5. 本任务文档自身以 ```` ```ref ```` 写法书写，新二进制下
   `bonsai task refs fenced-refs` 退出 0、输出非空 JSONL。
   引导说明：planning 阶段旧二进制只认裸行，故文档暂用裸行、advance 通过后再
   落地代码；代码完成后 `go install` 新二进制并把本任务文档改写为 ```` ```ref ````。

## Rollback

- 代码与文档改动集中在提取器 `internal/task/refs.go`、其测试、bonsai-plan skill、
  AGENTS.md 及 go generate 产物；整体 revert 该任务 commit 即恢复裸行契约。
