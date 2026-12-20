# Design — 任务基线：进入 coding 时记下 base 与分支

本任务改 CLI（`internal/task`、`cmd/bonsai`）、三份资产文字与 AGENTS.md 的一行约定，外加
两组守住它们的测试。取舍记录于此，随后是 coder 逐字采用、reviewer 逐字核对的目标措辞。

## 审查对象：基线之后的全部改动，而不是先审查后提交

- 已选：提交检查点的位置不动（编码完成提交一次、审查修复提交一次），reviewer 的审查
  对象改成 `git diff <base>` 加未跟踪文件。
- 为什么：提交之后，审查修复期间的 `git diff` 恰好就是 reviewer 的改动——逐条裁决时
  用户直接看到它改了什么，被拒的修复也能用 git 精确还原；coder 的产出先落进提交，审查
  阶段出事不波及整份实现。错位本身不需要动检查点就能修。
- 已否决：先审查后提交——只改两个 skill 的文字、CLI 不动，但推翻了提交检查点的原始
  取舍（见已归档任务 11-15-dispatch-protocol 的 design），裁决与回退也失去上面两个性质。
- 已否决：二次审查只审上一轮之后的增量——要另记「上次审到哪」，而修复可能碰坏同一份
  改动里的别处。每轮都审 base 之后的全部改动：一条命令，没有额外状态。

{"ref": ".agents/skills/bonsai-code/SKILL.md", "reason": "第 3 步：派发 reviewer 之前的提交检查点，位置不动"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 2 步的审查对象；第 3 步的修复提交与二次审查"}

## 基线由 CLI 在 planning → coding 时记录

- 已选：`task.json` 增加 `base` 与 `branch`，`bonsai task advance` 在 planning → coding
  过了文件 gate 之后读 HEAD 与当前分支并写入；之后的流转不改写。
- 为什么是这个时点：coding 从这里开始改代码，此刻的 HEAD 就是任务改动之前的最后一个
  提交，规划期间落进来的提交（比如归档别的任务）不会被扫进审查范围。
- 为什么记在 `task.json`：它是任务特定的持久状态，该落在任务状态里而不是 dispatch；
  换会话接手一个 `reviewing` 任务时它还在。只由 CLI 写，和 status 一样。
- 已否决：`task new` 时记录——规划期间的无关提交会进审查范围。
- 已否决：继续靠 dispatch 备注指明基线——备注只活在当前会话，换会话就丢；这次的错位
  正是两处文字各说各话而没人守住。备注只留作回退：没有 `base` 时才用。
- 已否决：CLI 开分支、切分支——分支是开发者的决定，由 dispatcher 在用户同意后执行。
  CLI 只读 git。

{"ref": "internal/task/task.go#Task", "reason": "task.json 的 schema"}
{"ref": "internal/task/advance.go#Store.Advance", "reason": "planning → coding 的流转；文件 gate 之后、Save 之前是记录的位置"}
{"ref": ".claude/agents/bonsai-coder.md", "reason": "Git stays with the dispatcher：分支操作归 dispatcher"}

## HEAD 解析不了时闸门失败

- 已选：不在 git 仓库、没有 git、仓库还没有提交——`advance` 报错退出，`task.json` 不变。
- 为什么：留空继续会回到「审查对象没定义」，正是要修的缺陷；报错点名原因，开发者处理后
  再跑，和其他 gate 拦下时一样。
- git 的报错随系统语言变。命令环境加 `LC_ALL=C`，输出保持英文。
- 已否决：仓库没有提交时记一个空树哨兵——新仓库先做一次提交是合理的要求，哨兵是多一种
  要解释的状态。

## 分支检查放在 bonsai-plan 末尾的批准停顿点

- 已选：进入 coding 前的批准步骤拆成两步——先确定改动落在哪个分支，再呈现并请求批准。
  没有约定或分支状态异常时问一句，带推荐项。
- 为什么是这里：这次批准本来就是停顿点，`base` 也在这时记录，不增加新的停顿；`base`
  必须在分支操作之后记录，所以分支的决定只能在它前面。
- 约定由项目自己写进 AGENTS.md 的项目约定，一行；Bonsai 不带默认约定。harness block
  不动——这是 phase 的行为，不是会话级行为。
- 分支名不限格式（用户裁决）：约定里写了格式就照它命名，没写就由开发者按自己的习惯
  命名。skill 只负责问，推荐用 slug。
- 推荐的依据是「让 reviewer 审的 diff 等于分支带进主干的 diff」：从主干出发，两者相等；
  叠在未合并的工作上时只有任务自己的改动进审查，所以只在任务依赖它时才推荐。

{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 6 步：批准进入 coding 的停顿点，拆成两步"}
{"ref": "AGENTS.md", "reason": "项目约定，分支约定的落点"}
{"ref": ".agents/skills/writing-for-agents/SKILL.md", "reason": "措辞依据：正向表述、单一来源、不复述环境"}

## task.json 改为展开格式

- 已选：`Store.Save` 改用两个空格缩进、末尾换行，与 `.bonsai/assets.json` 一致。
- 为什么：字段从三个变成五个，单行 JSON 的 diff 读不出改了哪个字段；会话也直接读这个
  文件。
- 已否决：迁移已有文件——归档任务不动；其余文件在下一次写入时自然变成新格式，读取
  本来就不分单行与展开。

{"ref": "internal/task/store.go#Store.Save", "reason": "task.json 的唯一写入口"}
{"ref": "internal/assets/init.go#writeManifest", "reason": "展开格式的参照"}

## 契约

**`task.json`**——字段顺序即文件顺序，`base`、`branch` 进入 coding 时写入一次：

```json
{
  "status": "coding",
  "title": "<one line>",
  "base": "<full commit SHA>",
  "branch": "<branch name>",
  "finishedAt": "<RFC 3339, finished only>"
}
```

`base`、`branch`、`finishedAt` 为空时不出现：planning 的任务只有前两个字段，detached HEAD
下进入 coding 的任务没有 `branch`。

**`bonsai task advance`（planning → coding）**，依次：

1. 文件 gate——prd.md、implement.md、refs，不变。
2. 读完整提交 SHA 与当前分支名。失败即
   `task <目录名>: planning -> coding gate failed: cannot resolve HEAD: <原因>`，不写文件。
3. 写入 status、base、branch。

分支名在 detached HEAD 时为空。取分支名不用 `git rev-parse --abbrev-ref HEAD`：它在
detached 时输出 `HEAD`。

**输出**——任务有 `base` 时，状态行之后多一行；detached 时写作 `(detached HEAD)`：

```console
$ bonsai task advance demo
12-20-demo -> coding
base: 0d6ba2677a0630d1b431a382b1f230df574ea850 on task-base
$ bonsai task status demo
Status: coding
Title: …
Base: 0d6ba2677a0630d1b431a382b1f230df574ea850
Branch: task-base
```

**审查对象**——reviewer 规则的正本：`git diff <base>` 加 `git status` 列出的未跟踪文件，
任务目录除外；没有 `base` 时用 dispatch 指明的提交；有 `branch` 时先核对所在分支。

{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "advance 的输出"}
{"ref": "cmd/bonsai/main.go#runStatus", "reason": "status 的输出"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "审查对象规则的正本"}

## 目标措辞

代码块里的内容逐字采用，缩进照抄。

**AGENTS.md 项目约定**（Conventions 末尾加一行；harness block 不动）：

```text
- Tasks branch from `main`.
```

**bonsai-plan 第 6 步**（新增）与**第 7 步**（原第 6 步，改写）：

```text
6. **Settle where the work lands.** Read the branch state: the current branch, HEAD, what is uncommitted. Ask one question, with your recommendation, whenever:

   - AGENTS.md states no branch convention → a branch, named by the user (recommend the slug); a convention line settles it for later tasks;
   - on another branch → switch back to an updated main branch, unless this task builds on its unmerged work; a branch still owned by an unfinished task → resolve that task first;
   - unrelated changes are uncommitted → commit or stash them first: they would enter the review;
   - HEAD is detached → a branch.

   Then follow the convention where AGENTS.md states one — asking only for the branch name where it leaves naming to the developer — and run the agreed git commands yourself, before advancing.

7. **Advance on approval.** Present the task docs and where the work lands, and ask for approval to start; only on approval run `bonsai task advance <slug>` — it checks the planning gate, records the base commit and branch, and moves the task to `coding` — and continue with the bonsai-code skill.
```

**bonsai-review 第 2 步**：

```text
2. **Dispatch the `bonsai-reviewer` agent.** It audits the task's diff — everything since the base commit, committed or not — against the task docs and their refs, fixes issues directly, and runs the implement.md Verification commands.
```

**bonsai-reviewer**——description：

```text
description: Audits a bonsai task's diff — everything since its base commit — against its task docs, fixes issues directly, and proves the result with the Verification commands. Dispatched by the bonsai-review phase skill.
```

Rules 里 `Run \`git status\` and \`git diff\` yourself` 那一条换成两条：

```text
- Check the checkout is on the task's `branch` where `task.json` records one; on another branch, stop and report it.
- The task's diff is everything since its base commit — `base` in `task.json`, or the commit your dispatch names when none is recorded: `git diff <base>` plus the untracked files `git status` lists, the task directory aside. Audit it against the task docs and their ref'd files.
```

**`taskUsage`**（`status` 那一行）：

```text
  status [task]         print a task's status, title, base and branch
```

{"ref": "AGENTS.md", "reason": "Conventions 列表"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 6 步"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 2 步"}
{"ref": ".claude/agents/bonsai-reviewer.md", "reason": "description 与 Rules"}
{"ref": "cmd/bonsai/main.go", "reason": "taskUsage"}

## 守卫测试

- 新文件 `internal/assets/base_test.go`，测试专用。`baseContract(fsys fs.FS) []string`
  返回问题列表，干净时为空。
- 四条规则：
  1. `.claude/agents/bonsai-reviewer.md` 含 `git diff <base>`；
  2. `.agents/skills/bonsai-review/SKILL.md` 含 `base commit`；
  3. `.agents/skills/bonsai-*/SKILL.md` 与 `.claude/agents/bonsai-*.md` 都不含
     `working-tree diff`；
  4. `.agents/skills/bonsai-plan/SKILL.md` 含 `branch convention`，且第一次出现早于第一次
     `bonsai task advance`。
- `TestTaskBaseContract` 六个子测试：`embedded assets` 跑真实的 `FS()`；其余五个各用一份
  `fstest.MapFS` 夹具，每个只违反一条规则——读错路径的检查会静默通过，反例证明每条规则
  都咬得住。
- 字面量只守得住措辞，行为靠 review；这次的错位正是「没人守措辞」。

{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "现有守卫的写法：问题列表、干净夹具、逐条反例"}
{"ref": "internal/assets/assets.go", "reason": "FS()：嵌入资产的读取入口"}

## 契约变化与影响

- **task.json**：新增两个字段，文件由单行变展开。读取方按 JSON 读，两种格式都认；
  `bonsai update` 不涉及这个文件。
- **CLI 首次依赖 git**：只在 planning → coding 读两个值，git 缺失或 HEAD 解析不了时闸门
  失败。测试因此依赖 git，机器上没有 git 时跳过。
- **版本偏斜**：新 skill 配旧二进制时 `advance` 不记录 `base`。reviewer 规则里的回退
  （没有 `base` 时由 dispatch 指明）覆盖这种情况，本任务自身就是。
- **源仓自身**：本任务进入 coding 用的是已安装的旧 CLI，它的 `task.json` 没有 `base`、
  `branch`，也还是单行。新 CLI 以 `go build -o` 到临时路径做实跑验证，不替换已安装的
  `bonsai`。
- **subagent 不受影响**：coder 与 reviewer 对任务目录只读，不运行 bonsai 命令。

## 不变的

状态链、planning gate 的文件条件、`task new`、`list`、`refs`、提交检查点的位置、
dispatch 协议、用户闸门、归档任务、harness block、README（编码期间用户裁决：行为改动
较小，README 不必逐项记）。
