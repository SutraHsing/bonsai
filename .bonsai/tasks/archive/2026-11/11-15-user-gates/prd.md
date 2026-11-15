# PRD — 阶段流转用户闸门与 dispatch 最小化

## Goal

每个阶段流转处强制用户停顿:总结上一轮产物、供用户查看、获得同意才继续。同时把
dispatch 里的持久信息迁走:恒定约束进 worker standing rules,任务特定的持久信息
本来就属于 task docs(planning 的职责),dispatch 只留任务目录路径与极少量
会话性说明。

目标流程(用户 spec):

```
chat(多轮讨论;回答末尾适时提供「建个 task?」;确认→建,忽视/不用→继续聊)
→ prd.md(无论如何停留:用户查看 prd,确认才 advance;想继续聊就继续聊)
→ design.md + implement.md(必须停留:用户查看 task docs,获得 approval 才 advance)
→ implement agent(停留:逐项总结、提议 commit、询问是否派 check agent)
→ check agent(停留:逐条反馈修复,用户可逐条接受/拒绝)
→(可能多轮 check)询问是否 finish → finish(archive 前再确认一次)
```

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "step 6 目前是自动 advance(gate 过即设 executing),要改为用户批准"}
{"ref": ".claude/agents/bonsai-check.md", "reason": "standing rules 与 dispatch 最小化的落点之一"}

## Non-goals

- Go 代码/CLI 行为变更
- hook 强制闸门(闸门是 skill 协议,由主 session 执行;不做机制化)
- check 修复的自动接受策略(逐条决策权在用户)

## Acceptance criteria

1. `bonsai-plan` skill:prd.md 写完后有停顿步骤——呈现给用户、询问是否继续
   (继续 = 写 design/implement;用户想继续讨论则回到讨论);gate 通过后
   **经用户批准**才设 `executing`,无任何自动 advance 表述。
2. `bonsai-implement` skill:step 3 返回处理为——逐项总结产出、提议 commit
   (既有)、询问是否派 check agent;批准才流转 `reviewing`。
3. `bonsai-review` skill:check 返回后——逐条呈现发现与修复;用户逐条接受/拒绝,
   被拒项由 dispatcher 转回 check agent(恢复对话)回退并重验;修复 commit 提议
   (既有);干净通过后询问是否 finish,批准才流转 `finishing`。
4. `bonsai-finish` skill:归档执行前征得用户确认。
5. AGENTS.md harness block:新增任务前行为(无任务时参与讨论,回答末尾适时提议
   建任务,仅明确确认才建)与「每个阶段流转以用户确认为准」总则。
6. 两个 worker 定义:新增 standing rule——任务目录只读、永不改 task.json(状态
   流转归 dispatcher);dispatch 说明收紧为「任务目录路径 + 至多一两句会话性
   说明,持久信息一律在 task docs 与 AGENTS.md」。
7. `go build ./... && go vet ./... && go test ./...` 与 `gofmt -l cmd internal`
   维持绿(不触 Go 代码)。
8. 本任务自身的 planning 即示范新闸门:docs 写好后停顿,经用户批准才 advance
   (会话内可观察)。
