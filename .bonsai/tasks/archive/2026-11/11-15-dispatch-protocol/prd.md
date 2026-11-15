# PRD — commit 检查点与 pointer 式 dispatch

## Goal

两项工作流协议变更,全部落在工作流资产(skill + worker 定义),不改 Go 代码:

1. **commit 检查点**:每轮 worker 产出落地后(implement 返回、check 修复后),dispatcher
   立即向用户提议一次 commit(含推荐 message),用户确认则提交、拒绝则跳过。理由:
   implement 与 check 都改代码、check-fix 还会触发复审迭代,不尽快 commit 则
   「有效修改的基线」与「当下 diff」不可归因。finish 的分组提交计划退役。

2. **pointer 式 dispatch**:dispatch 不再全文内嵌任务文档与 ref 文件,只携带任务
   目录路径与编排说明;worker 按协议自行读取(AGENTS.md → 任务文档 → 文档中的
   ref → ref 指向的文件),渐进式披露由 agent 协议承载,不引入 hook。

{"ref": ".agents/skills/bonsai-implement/SKILL.md", "reason": "step 1 的 in-full 组装与 step 3 的返回处理都是被改对象"}
{"ref": ".claude/agents/bonsai-implement.md", "reason": "dispatch 携带内容的定义所在地"}

## Non-goals

- Go 代码与 CLI 行为变更(`task refs` 保持现状,作为可选校验工具)
- hook 机制(明确不做;注入通道将来若做,pointer 协议即其回退通道)
- worker 获得 git 权限("Git stays with the dispatcher" 不变;提议与执行 commit 的都是 dispatcher)

## Acceptance criteria

1. `bonsai-implement` skill:step 3 返回处理中,checklist 完成后先提议 commit
   (推荐 message、用户确认/跳过)、再流转 reviewing;step 1 组装表述为 pointer 式
   (任务目录路径 + 编排说明,不含「in full」类全文内嵌要求)。
2. `bonsai-review` skill:step 1 同为 pointer 式;step 3 在修复后提议 commit 修复、
   复审一轮的逻辑不变,干净通过后流转 finishing。
3. `bonsai-finish` skill:不再有分组提交计划;改为「若工作树尚有未提交变更,提议
   一次收尾 commit(确认/跳过)」;归档时任务文档随归档 commit 一次性入库
   (无单独的 live 路径落档 commit)。
4. 两个 worker 定义:dispatch 描述改为「任务目录路径 + 编排说明」;新增第 0 步
   读取协议(AGENTS.md → 任务文档 → ref 指向的文件,工作开始前完成);返回格式
   增加所读文件确认;全文不出现 inlined 式 dispatch 表述。
5. AGENTS.md harness block 无需变更时保持逐字不动(其表述本就不含内嵌语义)。
6. `go build ./... && go vet ./... && go test ./...` 与 `gofmt -l cmd internal`
   维持绿(本任务不触 Go 代码)。
7. 本任务自身的 implement dispatch 采用 pointer 式(会话内可观察)。
