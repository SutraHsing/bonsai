# Design — finishing → finished 的 advance 顺带归档任务目录

目标、边界与验收判据以 `prd.md` 为准；本文写选定做法、被否的做法、契约与逐字文本。

```ref
{"ref": "internal/task/advance.go#Store.Advance", "reason": "归档移动落在现有转换里"}
{"ref": "internal/task/store.go#Store.List", "reason": "archive 被 List 跳过，决定归档后任务不可解析"}
{"ref": "cmd/bonsai/main.go#runAdvance", "reason": "归档行接在现有输出之后"}
{"ref": "internal/task/task_test.go#TestAdvanceLifecycle", "reason": "唯一要在 finished 后改读路径的现有测试"}
{"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "技能改写后继续通过的守卫"}
```

## 1. 选定的做法

归档是 `finishing` → `finished` 转换的一部分，留在 `Store.Advance` 里，按固定顺序：

1. 计算一次 `now := time.Now()`：`finishedAt = now.Format(time.RFC3339)`，月份
   `now.Format("2006-01")`；目标目录 `.bonsai/tasks/archive/<month>/<name>`。
2. 读原 `task.json` 的字节（`os.ReadFile(s.file(name))`），留作第 6 步回滚。
3. `os.MkdirAll` 归档月份目录；失败报错，任务保持不变。
4. `os.Lstat` 目标路径：存在（文件、目录或符号链接，含悬空链接）报错，任务保持不变；
   其它错误另行报错。
5. 用现有 `Save` 写入 `status: finished` 的 `task.json`。
6. `os.Rename` 把任务目录移到目标路径；失败则把第 2 步的字节写回 `task.json`，再报错。
7. 成功后才 `unbind`，返回新 Task。

进入函数时读到的 `t.Status`（`finishing`）先留一份；除 §3.1 里“回滚也失败”与“`Save` 失败”
那两条外，错误文本都写 `finishing -> finished`，不能在改写 `t.Status` 之后才拼。前三步
（读字节、建目录、查目的）都在写之前，所以最常见的两种失败——月份目录建不了、目的目录
已存在——不会碰 `task.json`。

为什么是这个顺序：

- **写后移**（先 `Save` 再 `Rename`）：`Save` 仍是 `task.json` 唯一的写法，路径仍是活动
  目录，不需要在归档路径再开一条写路径。
- **崩溃窗口留在可发现的一侧**：若进程死在 5 与 6 之间，任务还在活动目录、状态是
  `finished`，`bonsai task status <name>` 仍能找到它；反过来先移后写，同样窗口会留下归档
  目录里状态还是 `finishing` 的任务，而 `List`/`Resolve` 跳过 `archive/`，它从
  `bonsai task` 的世界里消失，只剩手工看文件系统才发现。
- **回滚写原始字节**：第 6 步失败时写回第 2 步读到的原始字节，不是重新序列化，`task.json`
  保证逐字节不变。第 6 步失败时月份目录可能留下一个空目录，无害，重试时 `MkdirAll` 照常
  成功。

## 2. 被否的做法

- **新增 `bonsai task archive` 子命令**：2026-12-21 与用户确认继续用 `advance`；不扩 CLI 面。
- **`advance` 自动提交**：用户 2026-12-21 定为不提交——提交权留在 dispatcher 与用户，也
  避开 git 失败语义（身份缺失、hook 拒绝等）。
- **先移后写**：上面第 1 节说的崩溃窗口不可见；而且 `Save` 按活动目录拼路径，需要另写归档
  目录的写路径。
- **先写临时文件再原子替换 `task.json`**：现有 `Save` 是普通写；只有归档这一步引入另一套
  写法不一致，收益只在一个极窄窗口。
- **CLI 再次 `time.Now()` 算月份**：两次取时间跨月时会输出与目录不同的月份；输出月份从
  `Advance` 写出的 `finishedAt` 前 7 个字符取。
- **`task.json` 加归档路径字段**：位置从 `finishedAt` 和目录名可推，归档文件不需要记机器
  路径。

## 3. 契约

### 3.1 存储与错误文本

- `internal/task` 包内只改 `internal/task/advance.go`（CLI 改动见 §3.2）；`Store.Advance(name, worktree string) (Task, error)` 签名
  不变，`internal/task/task.go` 的 `Task` 不加字段。
- 非 `finishing → finished` 的转换走原来的路径：不建目录、不改输出、错误文本不变。
- 归档失败时错误文本（`<name>` 任务目录名，`<month>` `YYYY-MM`，`<err>` 底层错误）：
  - 目的已存在：`task <name>: finishing -> finished: archive destination already exists: .bonsai/tasks/archive/<month>/<name>`
  - 月份目录建不了：`task <name>: finishing -> finished: creating archive directory: <err>`
  - 检查目的路径时别的失败：`task <name>: finishing -> finished: checking archive destination: <err>`
  - 移动失败且已回滚：`task <name>: finishing -> finished: moving task directory: <err>`
  - 移动失败且回滚也失败：`task <name>: moving task directory: <rename err>; restoring task.json: <restore err>`
  - 写 `task.json`（`Save`）失败：沿用现状，原样返回 `Save` 的错误。
- 归档后的 `task.json` 只有 `status: finished` 与 `finishedAt` 两处变化；`finishedAt` 与原来
  一样是 `time.Now()` 的 RFC 3339。
- 失败时任务仍 `finishing`、活动目录与 `task.json` 逐字节不变、绑定记录不被删除；成功时
  `unbind` 照旧执行。
- 更新 `Advance` 的 doc comment：写明 finishing→finished 会移动目录到归档路径、失败保持原状、
  成功后才清绑定。

### 3.2 CLI 输出与 usage（逐字）

`runAdvance` 在现有状态行、base 行、worktree 行之后，仅当 `t.Status == task.StatusFinished`
时追加：

```
archived: .bonsai/tasks/archive/<YYYY-MM>/<name>
```

`<YYYY-MM>` 取 `t.FinishedAt` 的前 7 个字符（`finishedAt` 由 `Advance` 用同一个 `now` 写成，
必与目录月份一致）；路径用 `filepath.Join` 的相对路径。辅助函数放在 `runAdvance` 附近：

```go
func archivePath(name, finishedAt string) string {
	month := finishedAt
	if len(month) > 7 {
		month = month[:7]
	}
	return filepath.Join(".bonsai", "tasks", "archive", month, name)
}
```

`taskUsage` 的 `advance` 两行改为（描述从第 25 列开始，与其余行对齐）：

```
  advance [--worktree <dir>] [task]
                        move a task to its next status; finished archives the task directory
```

`advanceUsage` 一行不变：`usage: bonsai task advance [--worktree <dir>] [task]`。

### 3.3 技能逐字文本

`.agents/skills/bonsai-finish/SKILL.md` 第 2 步整行换成（只这一行；文件其余不动）：

```markdown
2. **Confirm, then archive.** Ask the user to confirm archiving; on approval run `bonsai task advance <slug>` — it stamps `finished` and `finishedAt` and moves the task directory to `.bonsai/tasks/archive/{YYYY-MM}/`, printing the archived path. Then propose a commit of the archived directory — `chore(task): archive <task dir>` — staging that directory alone, since the directories of other unfinished tasks stay untracked until their own archive; commit on confirmation, skip on refusal. This single commit brings the task docs into the repo.
```

改完运行 `go generate ./internal/assets` 同步嵌入副本。

### 3.4 README 逐字文本

`README.md` 的 `bonsai task` 段落（现第 54–60 行）换成：

```markdown
`bonsai task` owns the task lifecycle: `new <slug> <title>` opens a task,
`advance [task]` moves it to its next status, refusing the move when its gate
fails; moving it to `finished` also moves the task directory into
`.bonsai/tasks/archive/{YYYY-MM}/`. A convention that keeps a task's code in a
linked git worktree passes its directory — `advance --worktree <dir> [task]` —
and the skills work there. The skills run these commands for you; when
`bonsai` is missing, they stop and ask for it. `bind <task>` ties the session
to a task so the hook can name it; `list`, `status` and `refs` are there for
looking.
```

### 3.5 测试契约

- `internal/task/task_test.go`：
  - `TestAdvanceLifecycle`：`finishing → finished` 后从
    `.bonsai/tasks/archive/<got.FinishedAt[:7]>/<name>/task.json` 用 `os.ReadFile` +
    `json.Unmarshal` 读回（`encoding/json` 加入 import）；其余转换照旧 `s.Load`。
  - 新增 `TestAdvanceArchivesTask`：推进一个 finishing 任务（带 `prd.md`、`implement.md`）后，
    活动目录消失、归档目录存在、两份文档内容原样、归档 `task.json` 为 finished 且
    `finishedAt` 与返回值一致、`finishedAt[:7]` 能按 `"2006-01"` 解析、`s.Load` 报错、
    `s.Resolve("demo")` 报错、`s.List` 不含它。
  - 新增 `TestAdvanceArchiveRefusals`（每个子测试各自 `newTestStore` + `addTask` finishing +
    `s.Bind("12-20-demo", platformZCode, "sess_a")`，失败后断言 `readTaskJSON` 逐字节不变、
    `s.Load` 仍为 finishing、`s.LookupBinding(platformZCode, "sess_a")` 仍是
    `12-20-demo`）：目的为目录、目的为普通文件、目的为悬空符号链接三种都得到
    `archive destination already exists`，且目的处原物未被改动；月份路径是普通文件
    （`MkdirAll` 被挡）得到 `creating archive directory`。
  - 新增 `TestAdvanceArchiveRenameFailureRestores`：`addTask` finishing 并
    `s.Bind("12-20-demo", platformZCode, "sess_a")`；预建 `.bonsai/tasks/archive/<month>` 并
    `os.Chmod` 成 `0555`、`t.Cleanup` 恢复 `0755`；先探针写该目录，写得进去就在 root 等环境
    下 `t.Skip`；`Advance` 得到 `moving task directory`，活动目录仍在、`readTaskJSON` 逐字节
    等于原字节、状态 `finishing`、`s.LookupBinding(platformZCode, "sess_a")` 仍是 `12-20-demo`。
- `cmd/bonsai/advance_test.go`：
  - `TestAdvanceUsageText`：按 §3.2 更新期望的 `advance` 描述行。
  - 新增 `TestAdvanceToFinishedArchives`：`gitProject` + `planTask`，经 `run` 从 planning 推到
    finishing 再推到 finished；最后一次 stdout 精确为状态行、base 行、`archived:` 行（月份
    `time.Now().Format("2006-01")`）；活动目录消失、归档目录在、`task list` 输出为空；
    `git rev-list --count HEAD` 仍为 `1`，`git status --porcelain` 含 `?? .bonsai/`。
  - 新增 `TestAdvanceToFinishedOutputOrderWithWorktree`：`--worktree` 进 coding 的任务推到
    finished 时四项输出依次为状态行、base 行、worktree 行、`archived:` 行。
  - 新增 `TestAdvanceToFinishedBare`：`chdirProject` + `newTask` 后把 `task.json` 直接写成
    `finishing`（无 base/worktree），推进只输出状态行与 `archived:` 行。
