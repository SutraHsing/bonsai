# Implement — inline ref 改用 ```ref 围栏块

契约与验收标准见 `prd.md`。按顺序执行：

1. **改提取器为 `ref` 围栏块语法**（`internal/task/refs.go`）。

   ```ref
   {"ref": "internal/task/refs.go#scanDoc", "reason": "围栏状态与 ref 解析都在这里"}
   {"ref": "internal/task/refs.go#ExtractRefs", "reason": "doc comment 描述提取规则，要同步改"}
   ```

   - `scanDoc`：跟踪围栏状态；碰到 trimmed 以 ```` ``` ```` 开头的行时开/关围栏。
     开围栏行 trimmed 恰为 ```` ```ref ```` 时进入 ref 块，其余围栏只跳过不解析。
     ref 块内：trimmed 为空的行忽略；非空行与现在一样做 JSON 解析、切 file/fragment、
     file 为空报 `doc:line` 错；行号为该行在文档里的行号。未闭合的 ref 块延续到
     文件尾，照常提取。围栏外的行一律忽略(不再要求以 `{"ref":` 开头，也不报错)。
   - 更新 `ExtractRefs` 与 `scanDoc` 的注释为新规则。
   - 判据：`go build ./...` 通过。

2. **重写提取测试**（`internal/task/refs_test.go` 的 `TestExtractRefs`）。

   ```ref
   {"ref": "internal/task/refs_test.go#TestExtractRefs", "reason": "用例表结构沿用，内容按新语法改"}
   ```

   覆盖 prd 验收 1 的全部情形：ref 块内多条 ref 且 Line 为 JSON 行号；列表项缩进
   的 ref 块；无语言标签围栏与 `json` 围栏内的 ref 行不提取；围栏外裸
   `{"ref": ...}` 行不提取且不报错；块内空行忽略；块内畸形 JSON 与缺 file 部分
   报 `doc:line`；未闭合块扫到文件尾；多文档顺序 prd/design/implement 与
   design 缺失跳过保留原有用例。
   - 判据：`go test ./internal/task -run TestExtractRefs -v` 全部 PASS。

3. **迁移其余测试夹具到围栏写法**（保持各测试原意，只改文档字符串里的 ref 形态）。

   ```ref
   {"ref": "internal/task/task_test.go#gateFiles", "reason": "planning gate 测试共用的合格文档夹具"}
   {"ref": "cmd/bonsai/advance_test.go#planTask", "reason": "CLI 测试通过 gate 的任务文档夹具"}
   ```

   - `internal/task/task_test.go`：`gateFiles` 与 `TestPlanningGate` 各用例的
     `prd.md`/`implement.md` 内容改成 ```` ```ref ```` 围栏块；「no refs」用例
     保持无 ref 块；「malformed ref line」把畸形行放进 ref 块，期望的 `doc:line`
     行号随之调整。
   - `cmd/bonsai/advance_test.go`：`planTask` 的 `prd.md` 改成 ref 块。
   - 判据：`go test ./internal/task ./cmd/bonsai` PASS，用例名称与断言语义不变。

4. **更新写作指引**（根副本是正本）。

   ```ref
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 4 步的 ref 指引与示例"}
   {"ref": "AGENTS.md", "reason": "harness block 的 inline ref 一句"}
   {"ref": "internal/assets/assets.go", "reason": "根副本为 canonical，tree/ 与 harness.md 由生成器同步"}
   ```

   - `bonsai-plan` 第 4 步：改为「活 ref 写在以 ```` ```ref ```` 开头的围栏块里，
     闭合行 ```` ``` ````；块内一行一条 JSON，允许缩进，空行忽略，块内每非空行
     必须是合法 ref；其他围栏与围栏外文本不提取」；示例本身改成一个 ```` ```ref ````
     块（可展示一两行，含 `reason` 与 `#fragment`）。
   - `AGENTS.md` harness block 的 inline ref 一句改为围栏块表述，保持一句话简洁，
     不新增解释性文字。
   - 判据：两处 grep 可见 ```` ```ref ```` 写法，且无「stand alone ref line」旧表述。

5. **同步生成资产**。

   - 在代码目录运行 `go generate ./internal/assets`。
   - 判据：`go test ./internal/assets` PASS；再次 `go generate ./internal/assets`
     后 `git diff --exit-code` 无新 diff。

6. **用新二进制改本任务自己的文档**（引导的最后一步）。

   - 在代码目录 `go install ./cmd/bonsai` 装入新提取器。
   - 把本任务 `prd.md`、`implement.md` 中的裸 ref 行改写为 ```` ```ref ```` 围栏块
     （每条文的 ref 归入一个块即可），不再保留裸 ref 行。
   - 判据：`bonsai task refs fenced-refs` 退出 0，输出非空 JSONL，每条 ref 的
     文件都存在。

## Verification

- `go build ./...`
- `go vet ./...`
- `go test ./...`
- `gofmt -l cmd internal`（输出为空）
- `go generate ./internal/assets && git diff --exit-code`（生成物无未收 diff）

以上全部通过后，逐条走查 `prd.md` 的 Acceptance criteria 1–5，确认每条都成立。

## Rollback

按步回退：第 6 步把本任务文档写回裸行（或随任务归档不再需要）；第 5 步重跑
`go generate ./internal/assets`；第 4 步还原 skill 与 AGENTS.md；第 1–3 步
`git checkout` 还原 `refs.go` 与测试。整体 `git revert` 本任务 commit 即回到裸行契约。

## Dispatcher notes

- 工作目录：按仓库约定在代码 worktree 里改；`.bonsai/tasks/12-21-fenced-refs/`
  的文档在主检出，第 6 步也在主检出改写并跑 `bonsai task refs`。
- 本任务文档在 planning 阶段故意保留裸行写法——已安装的旧二进制只认裸行，
  planning→coding gate 依赖它；第 6 步完成后再切到 ```` ```ref ````。
- code review 按流程行走 `dispatch`。
