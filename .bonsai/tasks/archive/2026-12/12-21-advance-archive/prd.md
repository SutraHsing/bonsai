Process: prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch

# PRD — finishing → finished 的 advance 顺带归档任务目录

## Goal

把收尾时的手工搬移收进 CLI：`bonsai task advance` 从 `finishing` 到 `finished` 时，除写
`finished` / `finishedAt`、清会话绑定外，把任务目录移到
`.bonsai/tasks/archive/<YYYY-MM>/<任务目录>`。命令不提交、不碰 git——归档提交仍由 dispatcher
在用户确认后做，消息 `chore(task): archive <任务目录>`。

现状：`advance` 到 finished 只改 `task.json` 并清绑定；移动目录与提交是 `bonsai-finish` 第 2 步
的手写步骤。

| 位置 | 现状 | 改后 |
|---|---|---|
| `internal/task/advance.go` `Store.Advance` | finishing→finished 只 Save + unbind | 同一个时间点定 `finishedAt` 与归档月份；把任务目录移到 `archive/<YYYY-MM>/<任务目录>`，`task.json` 带新状态随目录过去；移动成功后才清绑定。目的目录已存在或归档目录建不了时失败：任务保持 `finishing`，活动目录的 `task.json` 逐字节不变 |
| `cmd/bonsai/main.go` `runAdvance` | 输出状态行、base、worktree | finished 时在末尾多输出 `archived: .bonsai/tasks/archive/<YYYY-MM>/<任务目录>`；`advance` 的 usage 描述补一句 finished 会归档任务目录 |
| `.agents/skills/bonsai-finish/SKILL.md` 第 2 步 | 写着手动移动目录、再提交 | 只调用 `bonsai task advance <slug>`（它连目录一起归档并打出路径），再提议归档提交，消息对齐为 `chore(task): archive <task dir>`，只暂存归档目录 |
| `README.md` | `advance` 一句 | 提到进入 `finished` 时任务目录移进 `.bonsai/tasks/archive/{YYYY-MM}/` |

```ref
{"ref": "internal/task/advance.go#Store.Advance", "reason": "finishing→finished 的现有逻辑与归档移动的落点"}
{"ref": "internal/task/store.go#Store.Save", "reason": "task.json 的规范写法与按活动目录拼路径"}
{"ref": "internal/task/store.go#Store.List", "reason": "archive 目录被列表与解析跳过，归档后任务不再出现在 list/status 中"}
{"ref": "internal/task/session.go#unbind", "reason": "任务结束时清会话绑定的现有函数"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "现有输出行与新输出行的接线"}
{"ref": ".agents/skills/bonsai-finish/SKILL.md", "reason": "第 2 步要改写的现状"}
{"ref": "README.md", "reason": "task 命令一段"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "改写 bonsai-finish 后必须继续通过的守卫"}
```

### 归档行为

- **只在 `finishing` → `finished` 时归档。** 其它状态的 `advance` 行为逐字节不变：不创建归档
  目录，不改输出。
- **路径与月份。** `.bonsai/tasks/archive/<YYYY-MM>/<任务目录>`。`<YYYY-MM>` 取完成时刻的本地
  月份，与 `finishedAt` 来自同一个 `now`。月份是完成月、不是创建月：归档里 `11-16-update`
  在 `2026-12/` 下。
- **整个目录移动。** 任务目录连同 `prd.md`、`design.md`、`implement.md` 等文件一起移走；
  `task.json` 更新为 `status: finished` 与 `finishedAt`（RFC 3339，与现状相同）。活动目录
  `.bonsai/tasks/<任务目录>` 不再存在。
- **不提交。** `advance` 不调用 git、不 `git add`、不创建 commit：归档目录留在工作区，由
  dispatcher 在用户确认后只暂存该目录并提交。
- **成功后才清绑定。** `unbind` 在移动成功之后照旧执行；失败时不删任何绑定记录。
- **失败不清状态。** 目的目录已存在（文件、目录或符号链接）时失败，任务保持 `finishing`，
  活动目录与 `task.json` 逐字节不变；归档目录无法创建时同样。错误信息说出是哪一种，退出
  非 0，stdout 为空。
- **输出。** finished 时在现有状态行、base 行、worktree 行之后输出一行
  `archived: .bonsai/tasks/archive/<YYYY-MM>/<任务目录>`（相对项目根）。月份取刚写出的
  `finishedAt` 的前 7 个字符（`YYYY-MM`），与目录一致。
- **usage 描述。** `bonsai task` 顶层的 `advance` 描述从 `move a task to its next status` 改为
  `move a task to its next status; finished archives the task directory`；一行 usage 不变。

### 技能与 README

- `bonsai-finish` 第 2 步逐字文本写在 `design.md`；要点：`advance` 现在负责状态与移动并打印
  归档路径；提交由 dispatcher 提议、确认后做，只暂存归档目录，消息
  `chore(task): archive <task dir>`。
- README 的 `bonsai task` 段落补半句：到达 `finished` 时任务目录移入
  `.bonsai/tasks/archive/{YYYY-MM}/`。

### 默认采用、可在此否决

1. **归档由 `advance` 承担，不新增 `bonsai task archive` 子命令**（2026-12-21 已定）。
2. **命令不自动提交**，提交权交还给 dispatcher 与用户（2026-12-21 已定）。
3. **输出多一行 `archived:`**，agent 不用自己拼月份；usage 描述与 README 各改一句。
4. **写 `design.md`**：移动与改写的先后、失败回滚是真实取舍；流程取
   `prd.md + implement.md + design.md · doc review: dispatch · code review: dispatch`——核心
   生命周期加失败语义，两项审核都派。可在确认时否决其中任何一项。

## Non-goals

- 不做 landing 与收尾约定：`bonsai-finish` 加 Landing 一步、本仓 AGENTS.md Conventions 的约定行
  是后续单独任务。
- 不自动提交、不 `git add`、不引入 git 失败语义。
- 不加 `bonsai task archive` 子命令；不改其它状态的 `advance` 行为与 `--worktree` 行为；不给
  `task.json` 加字段，不改 `internal/task/task.go`。
- 不改 harness block（`internal/assets/harness.md` / `AGENTS.md`）、其他阶段技能与子代理定义。
- 不迁移已留在活动目录里的 `finished` 任务，不改归档任务。
- 不为月份边界加时钟注入或测试钩子：同一个 `now` 即保证一致。

## Acceptance criteria

`bonsai` 指本仓库 `go build` 出的二进制；`<base>` 取本任务 `task.json` 的 `base`。黑盒检查在
临时 git 仓库里做；`<T>` 是 `bonsai task new demo Demo` 打出的目录名（`MM-DD-demo`），`<M>`
是 `date +%Y-%m`。

1. 走到 finishing：在临时目录建 git 仓库（`git init -q -b main`，`git add README.md` 后
   `git -c user.name=t -c user.email=t@example.com commit -q -m init`），先
   `mkdir -p .bonsai/tasks`（`bonsai task new` 要从已有的 `.bonsai/` 找项目根），再
   `bonsai task new demo Demo`，写 `prd.md` 与 `implement.md`（各含一个指向 `README.md` 的
   ref 围栏块），依次 `bonsai task advance <T>` 三次。每次退出 0；三次之后
   `.bonsai/tasks/archive` 不存在，`<T>` 仍在 `.bonsai/tasks/` 下，`bonsai task status <T>`
   以 `Status: finishing` 开头。
2. 归档：接第 1 条运行 `bonsai task advance <T>`：退出 0；stdout 含 `<T> -> finished`、base 行
   与 `archived: .bonsai/tasks/archive/<M>/<T>`，且 `archived:` 是最后一行；`.bonsai/tasks/<T>`
   不再存在；`.bonsai/tasks/archive/<M>/<T>/` 下 `prd.md`、`implement.md`、`task.json` 都在且
   前两份与移动前逐字节相同；归档的 `task.json` 中 `status` 为 `finished`，`finishedAt` 是
   RFC 3339 且前 7 个字符等于 `<M>`；`bonsai task list` 输出为空，`bonsai task status <T>`
   退出非 0。
3. 不提交：接第 2 条，`git rev-list --count HEAD` 输出 1，`git log -1 --format=%s` 输出 `init`，
   `git status --porcelain` 含 `?? .bonsai/`。
4. 目的目录已存在时失败且不动：另一个临时仓库里把任务推进到 finishing 并
   `bonsai task bind --session s1 <T>`；`mkdir -p .bonsai/tasks/archive/<M>/<T>` 并放入一个
   `keep.txt`；复制 `.bonsai/tasks/<T>/task.json` 为 `before`；运行 `bonsai task advance <T>`：
   退出非 0，stderr 含 `archive destination already exists`，stdout 为空；`cmp before
   .bonsai/tasks/<T>/task.json` 退出 0；`bonsai task status <T>` 以 `Status: finishing` 开头；
   `.bonsai/tasks/archive/<M>/<T>/keep.txt` 仍在；`.bonsai/.runtime/sessions/s1.json` 仍在且
   含 `<T>`。
5. 归档目录建不了时失败且不动：同第 4 条的 setup（绑定 `s1`；不建目的目录），
   `mkdir -p .bonsai/tasks/archive` 后在它下面建一个普通文件 `<M>`；运行
   `bonsai task advance <T>`：退出非 0，stderr 含 `creating archive directory`，stdout 为空，
   `cmp before .../task.json` 退出 0，`bonsai task status <T>` 仍以 `Status: finishing` 开头，
   `.bonsai/.runtime/sessions/s1.json` 仍在且含 `<T>`。
6. 输出与 usage：`bonsai task 2>&1 | grep -c "move a task to its next status; finished archives the task directory"`
   输出 1；`go test -count=1 -run 'TestAdvance' ./cmd/bonsai -v` 通过，其中覆盖：带
   `--worktree` 的任务走到 finished 时 `archived:` 行在 `worktree:` 行之后；不带基线的任务
   只输出状态行与 `archived:` 行。
7. 技能：`grep -c "printing the archived path" .agents/skills/bonsai-finish/SKILL.md`、
   `grep -c "chore(task): archive <task dir>" .agents/skills/bonsai-finish/SKILL.md` 各输出 1；
   `grep -c "^2\. .*commit on confirmation, skip on refusal" .agents/skills/bonsai-finish/SKILL.md`
   输出 1（第 1 步原本也含这句，所以锚定到第 2 步）；
   `grep -c "then move the task directory" .agents/skills/bonsai-finish/SKILL.md` 为 0；
   `go test ./internal/assets -run "TestSkillsWriteTaskJSONViaCLI|TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded"`
   通过。
8. README：`grep -c ".bonsai/tasks/archive/{YYYY-MM}/" README.md` 至少为 1，且命中的段落是
   `bonsai task` 那一段。
9. 不该动的没动：`git diff --name-only <base> -- internal/task/task.go internal/assets/harness.md
   AGENTS.md .bonsai/tasks/archive .agents/skills/bonsai-start .agents/skills/bonsai-plan
   .agents/skills/bonsai-code .agents/skills/bonsai-review .claude/agents` 无输出。
10. dogfood（dispatcher 与用户一起做，落地后）：`go install ./cmd/bonsai` 后在仓库根目录运行
    `bonsai update`（技能文本变了）；下一个真实任务的收尾用 `bonsai task advance` 归档，目录
    自动进 `.bonsai/tasks/archive/<YYYY-MM>/`，dispatcher 确认后提交归档。如实记录；卡住的地方
    写进 Dispatcher notes。
