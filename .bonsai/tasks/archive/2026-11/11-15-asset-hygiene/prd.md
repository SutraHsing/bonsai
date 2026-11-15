# PRD — 工作流资产卫生:worker 改名、step-0 保底、symlink 说明

## Goal

三项小改,消除命名歧义与重复读取,全部落在工作流资产:

1. **worker agent 改名**:agent `bonsai-implement` → `bonsai-code`,与 `bonsai-check`
   形成平行动词对。理由:现与同名 phase skill 冲突,会话与报告被迫到处消歧
   (「the bonsai-implement skill / agent」);phase skill 名与 task.json 状态一一
   对应保持不变,agent 名描述其动作。
2. **worker step-0 保底句**:两个 worker 定义的 step-0 首句 "read `AGENTS.md`"
   改为「AGENTS.md(或 CLAUDE.md)若未自动注入上下文则先读」——Claude Code 注入
   symlink 的 CLAUDE.md(=AGENTS.md 同文),显式重读是纯浪费;不注入的 harness
   保留兜底。
3. **AGENTS.md 说明行**:Conventions 区加一行——"CLAUDE.md is a symlink to
   AGENTS.md — one guide, whichever your harness loads."(两个文件名显式写出,
   经任一文件加载的 agent 都能理解关系)。防 ls 双读诱惑。

{"ref": ".claude/agents/bonsai-implement.md", "reason": "被改名与改 step-0 的 worker 定义本体"}
{"ref": ".agents/skills/bonsai-implement/SKILL.md", "reason": "step 2 dispatch 措辞引用旧 agent 名,要同步改名"}

## Non-goals

- phase skill 改名(与状态映射保持)
- writing-for-agents 前缀(通用方法论,无 bonsai 耦合)
- 已归档任务文档中的旧名(历史原样)

## Acceptance criteria

1. `go build ./... && go vet ./... && go test ./...` 通过,`gofmt -l cmd internal`
   为空,`go generate ./internal/assets` 幂等(`git diff --exit-code`)。
2. `.claude/agents/bonsai-code.md` 存在(frontmatter `name: bonsai-code`),
   `.claude/agents/bonsai-implement.md` 不存在;嵌入树同步(regen 后一致)。
3. live 资产中 agent 引用全部改名:两个 phase skill 的 dispatch 措辞、check
   agent 定义中若有互引;`grep -rn "bonsai-implement" AGENTS.md .agents .claude
   cmd internal README.md` 仅命中 **phase skill 本体**(bonsai-implement skill
   的文件名/frontmatter/自述),无 agent 语义的命中。
4. 两个 worker 定义 step-0 首句为保底句(仅未注入时读),其余协议(任务文档 →
   ref 文件)不变;返回格式不变。
5. AGENTS.md Conventions 恰加一行 symlink 说明(显式双名措辞);
   `git diff AGENTS.md` 仅此一行。
6. init 安装集随之更新(改名后 worker 两文件名变化,清单仍 10 条);临时目录
   init 烟测:无 bonsai-implement.md、有 bonsai-code.md、`task list` 可跑。
