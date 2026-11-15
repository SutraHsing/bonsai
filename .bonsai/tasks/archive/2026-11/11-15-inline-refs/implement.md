# Implement — 内嵌 ref 取代 context.jsonl

按序执行;每项后面是完成判据。

1. **`internal/task/refs.go`**:提取器——遍历任务目录的 prd.md / design.md /
   implement.md(存在者),逐行匹配 ref 行(行首空白容忍),跳过 fenced code block,
   解析 JSON,拆出 file 与 fragment。判据:`go build ./internal/task` 通过。
2. **`internal/task/refs_test.go`**:表驱动——基本提取、reason 可选、fragment 拆分、
   fenced block 跳过、坏 JSON 行报错点名 doc:line、行首空白容忍、design.md 缺席时
   只扫 prd/implement。判据:`go test ./internal/task` 通过。
3. **`internal/task/advance.go` gate 改造**:planningGate 用提取器——ref ≥1 条、
   file 部分全部存在于项目根(gate 需要拿到项目根,注意 Store 与 gate 的接线);
   错误顺序 missing prd.md → missing implement.md → no refs → missing ref path。
   旧 context.jsonl 检查删除。`task_test.go` 的 TestPlanningGate 重写覆盖新分支。
   判据:`go test ./internal/task` 通过。
4. **`cmd/bonsai/main.go`**:`task refs [task]` 子命令——JSONL 输出
   doc/line/ref/fragment/reason,missing path 退出 1 并点名。判据:
   `go build ./cmd/bonsai` 通过。
5. **文档**:`.agents/skills/bonsai-plan/SKILL.md` step 5 改为「写作时在散文旁内嵌
   ref」+ 语法说明 + fragment 约定 + 行号 fallback 不鼓励;step 6 gate 措辞同步;
   `bonsai-implement`/`bonsai-review` step 1 dispatch 表述改为「任务文档 + 全部
   inline ref 指向的文件」;AGENTS.md harness block 改 inline ref 表述。
   判据:`grep -r "context.jsonl" AGENTS.md .agents/skills/` 无命中。
6. **自举**:删除本任务目录的 context.jsonl;在仓库根重建二进制后
   `./bonsai task refs inline-refs` 输出非空、路径全部存在、退出码 0。
   判据:命令输出即证明。
7. **手测**:临时项目根中过一遍 AC 2–5(gate 各错误分支、refs 的 missing path、
   fenced block 不提取),测完清理。判据:AC 逐条符合。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal
```

加步骤 6/7 的命令输出贴在 review 交接里。

## Rollback

- 步骤 1–4:`git checkout -- internal/ cmd/ && git clean -fd internal/task/`
- 步骤 5:`git checkout -- AGENTS.md .agents/`
- 步骤 6:`git checkout -- .bonsai/tasks/11-15-inline-refs/`
