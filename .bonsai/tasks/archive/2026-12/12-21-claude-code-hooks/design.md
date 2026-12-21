# Design — Claude Code Hooks 适配

本文给出契约与取舍；逐字文本与验收步骤在 implement.md。PRD 的目标、边界与验收判据不变。

## 1. 代码落点

| 职责 | 位置 |
|---|---|
| 平台布局与注册逻辑（校验、合并、识别、摘除、序列化） | `internal/assets/hooks.go` |
| init 注册多个平台的 hook、清单记录 | `internal/assets/init.go` |
| update 的注册、摘除、冲突与提示 | `internal/assets/update.go` |
| 平台对应的信任提示、hook 取根 | `cmd/bonsai/main.go` |
| 从指定目录向上找 `.bonsai/` | `internal/task/store.go`（`FindRootFrom`） |
| README、`.gitignore` | 仓库根 |

{"ref": "internal/assets/hooks.go", "reason": "现有 ZCode 注册逻辑，本任务把它按平台参数化"}
{"ref": "internal/assets/init.go#Init", "reason": "先读校验、后写文件的顺序与注册落点"}
{"ref": "internal/assets/update.go#Update", "reason": "update 的冲突、摘除、清单规则"}
{"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init/update 输出提示的位置"}
{"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "hook 取项目根的位置"}
{"ref": "internal/task/store.go#FindRoot", "reason": "现有的 cwd 向上查找"}

## 2. 平台布局：一个 spec 描述差异

注册逻辑只看一份平台布局，其余共用：

| 字段 | ZCode | Claude Code |
|---|---|---|
| 配置文件 | `.zcode/config.json` | `.claude/settings.json` |
| SessionStart 数组的父路径 | `hooks.events` | `hooks` |
| 新分组的 matcher | 无（不写 `matcher` 键） | `startup\|resume\|compact` |
| 本工具的条目 | `command` 形式，或 `process` 形式 `bonsai hook session-start` | 只认 `command` 形式（Claude Code 不运行 `process`） |
| 全局开关 | `hooks.enabled`：缺失写 `true`，已有别的条目时提示；为 `false` 时提示 | 根的 `disableAllHooks`：从不写；为 `true` 时提示 |

```go
type hookSpec struct {
    platform Platform
    file     string   // 配置文件相对项目根，如 ".claude/settings.json"
    parents  []string // SessionStart 上面的对象层级：{"hooks"} 或 {"hooks","events"}
    matcher  string   // 新分组的 matcher；空则分组只有 hooks
    process  bool     // 是否也把 process 形式认作本工具的条目
}
```

导出函数都按平台取 spec：

```go
func RegisterHook(dir string, p Platform) (HookResult, error)
func HookRegistered(dir string, p Platform) (bool, error)
func UnregisterHook(dir string, p Platform) (removed bool, err error)
```

`hookSpecFor(p Platform) (hookSpec, bool)` 只对 `claude`、`zcode` 返回 true；
`hookSpecs(platforms []Platform) []hookSpec` 返回其中带 spec 平台的 spec，保持规范顺序
（`claude` 在 `zcode` 前），去重。

`HookResult` 保持 `{Added bool, Notes []string}`。提示文案仍由 `hooks.go` 生成（配置路径
已知）；信任提示在 `main.go`（安装器对用户的交代，与配置无关）。

### 读写与校验（两平台共用）

- 读文件，不存在或全空白从空对象开始；`UseNumber` 解码；顶层须为对象；第二个 `Decode`
  必须恰为 `io.EOF`（保留现有的多余内容检查）。
- 沿 `parents` 逐层检查：该处存在则必须是对象，报错标签是该层路径
  `strings.Join(parents[:i+1], ".")`；SessionStart 存在则必须是数组，标签是
  `strings.Join(append(parents, "SessionStart"), ".")`；报错文案里的文件名用 `spec.file`。
  即 ZCode 仍是 `hooks`、`hooks.events`、`hooks.events.SessionStart` 三条原文，Claude Code 是
  `hooks must be an object` 与 `hooks.SessionStart must be an array`。
- `groups(spec)`：沿 `parents` 取 SessionStart 数组；缺失或类型不对（只在读取校验后不会发生）
  当作没有。
- 写：仅当树被改且序列化结果与原字节不同才写回 `filepath.Join(dir, FromSlash(spec.file))`；
  `SetEscapeHTML(false)`、两空格缩进、结尾换行、键排序。与 ZCode 现在完全一致。

### 合并（`add`）

1. `hasHook(spec)`：在 SessionStart 的所有分组里找本工具条目（按上表的识别规则）。
2. 没有：先沿 `parents` 按需创建缺失的对象层级（`hooks`、`events`），再在 SessionStart
   数组末尾追加一个分组：
   - ZCode：`{"hooks":[hookEntry()]}`
   - Claude Code：`{"matcher":"startup|resume|compact","hooks":[hookEntry()]}`
   已有时什么都不改，文件不需要变时不写。
3. 平台提示：
   - ZCode：保持现有 `hooks.enabled` 两条提示，逐字不变。
   - Claude Code：若根 `disableAllHooks` 是布尔 `true`，附
     `disableAllHooks is true in .claude/settings.json; the SessionStart hook stays off until you set it to false`；
     不写、不改该键。与 ZCode 的 `hookOffNote` 一样，`add` 每次被调用都返回这条提示——
     条目已存在、`Added` 为假的注册通过也一样。
4. `otherEntries(other)` 只在 ZCode 的"缺失写 true"提示里用：数遍 `parents` 之下所有事件
   分组的条目（ZCode 即 `hooks.events` 下所有事件，与现状一致；不含本工具）。Claude Code
   不需要。

`hookEntry()` 不变，仍是
`map[string]any{"type": "command", "command": HookCommand, "timeout": 10}`；`timeout` 在
Claude Code 里单位也是秒（默认 600，10 秒足够）。

### 摘除（`remove`）

两平台同一段代码：遍历 SessionStart 分组，去掉本工具的条目；某组因此变空就连组删掉；
没有本工具条目时不动（不写文件）。`SessionStart` 数组本身留在原处（与 ZCode 现状一致）。
`hooks.enabled`、`disableAllHooks` 与其它内容都不动。

## 3. init 与 update

### init

```go
specs := hookSpecs(platforms)               // claude, zcode 规范顺序
configs := []*hookConfig{}
for _, spec := range specs {                // 先读并校验全部，任何错都在第一个写之前返回
    c, err := readHookConfig(dir, spec); ...
    configs = append(configs, c)
}
// ... 写资产、链接、AGENTS.md、CLAUDE.md ...
for i, spec := range specs {                // 再注册全部
    registered, err := configs[i].register(dir, spec)
    res.HookNotes = append(res.HookNotes, registered.Notes...)
}
// 清单的 hooks = specs 的平台；res.HooksAdded = specs 的平台（init 视为选中的都注册了）
```

`res.HooksAdded` 与清单 `hooks` 都按规范顺序，两个平台都选时是 `["claude","zcode"]`。

### update

按 `AllPlatforms` 顺序遍历每个带 spec 的平台 `p`，`hooked := hasPlatform(effective, p)`，
`recorded := slices.Contains(base.Hooks, string(p))`；`hooked || recorded` 的平台在**写任何
文件之前**都 `spec, ok := hookSpecFor(p)` 并 `readHookConfig(dir, spec)`，任何一份不合法都
返回错误、不写任何东西（包括另一平台已经合法的那份配置）。

写文件循环之后，对每个平台：

| 情况 | 配置文件 | 清单 `hooks` |
|---|---|---|
| `hooked`，条目已在或本次添加 | 不动，或追加 | 记该平台 |
| `hooked`，`recorded` 且条目被手工删掉 | 冲突（路径 `spec.file`），不加回；`--force` 加回 | 照旧记 |
| `hooked`，旧清单没记录而条目在 | 不动，收编 | 记该平台 |
| `hooked`，`disableAllHooks` 为 `true`（ZCode：`hooks.enabled` 为 `false`） | 不动该键，附提示 | 记该平台 |
| 不 `hooked`，`recorded` | 摘除条目与空组 | 去掉 |
| 不 `hooked`，未记录 | 不读不写 | 不记 |

`res.HooksAdded` 只收本次 `registered.Added` 为真的平台；`res.HookNotes` 按平台顺序
追加各配置的提示。冲突项与现有文件冲突一样进 `res.Conflicts`，汇总行照旧是最后一行。

## 4. CLI 输出与 hook 取根

### 信任提示

`main.go` 里把单一常量换成按平台取：

```go
func hookTrustLine(p assets.Platform) string {
    switch p {
    case assets.PlatformClaude:
        return "Claude Code holds the hook until you accept this workspace's trust prompt; review it with /hooks"
    case assets.PlatformZCode:
        return "ZCode will ask you to trust this workspace's hook at the next session start"
    }
    return ""
}
```

`runInitWith` 与 `runUpdate` 都改为：

```go
for _, p := range res.HooksAdded {
    if line := hookTrustLine(p); line != "" {
        fmt.Println(line)
    }
}
```

位置不变：在 `HookNotes` 之后、`Restart the session`（init）或冲突汇总（update）之前。
ZCode 文案与输出条件都保持原样。

### hook 取项目根

`internal/task/store.go`：

```go
// FindRootFrom walks up from dir...
func FindRootFrom(dir string) (string, error)   // 先把 dir 转成绝对路径再向上找
func FindRoot() (string, error)                 // os.Getwd() 后调 FindRootFrom
```

`runSessionStartHook`（在读完 stdin、确认有会话 id 之后取根，或之前取都行）改为：

```go
var root string
if dir := os.Getenv("CLAUDE_PROJECT_DIR"); dir != "" {
    if r, err := task.FindRootFrom(dir); err == nil {
        root = r
    }
}
if root == "" {
    r, err := task.FindRoot()
    if err != nil {
        return nil // not a bonsai project: nothing to say
    }
    root = r
}
line, err := task.NewStore(root).SessionLine(prefix, id)
```

只有 hook 子命令读 `CLAUDE_PROJECT_DIR`；`task bind` 等命令不用它。输出、静默、错误处理
（`hookFailed`）不变。

### 为什么用 `CLAUDE_PROJECT_DIR` 而不是别的

- **问题**：Claude Code 的 hook 在调用时的当前目录运行，会跟随会话的 cd / 新版的 `/cd`；
  worktree 检出里存在一个 `.bonsai/`（因为 `.bonsai/tasks/archive` 受 git 跟踪），
  所以 cwd 漂到 `../<repo>-worktrees/<task>` 后，从 cwd 向上找会停在 worktree；那里没有
  未跟踪的当前任务目录、也没有 gitignored 的 `.runtime/sessions` 绑定记录，hook 静默，
  compact/resume 后本该注入的那一行丢失。
- **锚点**：Claude Code 在 hook 子进程环境里提供 `CLAUDE_PROJECT_DIR`，是会话启动的目录
  （或项目根），不随 cd 变。从它向上找 `.bonsai/` 能回到主 checkout，也兼容会话开在项目
  子目录的情况。会话启动目录不是项目根时，向上找仍然找得到，所以不假设该变量本身就是根。
- **为什么不用 stdin 的 `cwd`**：它和 hook 进程 cwd 一样跟随会话漂移。
- **为什么不改注册条目**（如写绝对路径或 `--root "$CLAUDE_PROJECT_DIR"`）：条目要保持两平台
  同一份、逐字节不变，也不引入对 shell 展开的依赖；由 CLI 自己读环境变量即可。
- **失败退回**：变量未设、目录不存在或向上找不到 `.bonsai/` 都退回从 cwd 找，ZCode 行为与
  现有测试不变。

## 5. 不做什么与已知风险

- **ZCode hook 的 cwd 行为未实测，本任务不改 ZCode**：如果 ZCode 的会话 cwd 也能漂进
  worktree，同一类静默可能存在于 ZCode；没有测试或证实，当前任务不调查、不修，不改变
  `.zcode/config.json` 的形状、提示与注册规则。将来若证实，需要先探针 ZCode hook stdin 是否
  带可用的 `cwd` 或 runner 的实际目录，再决定锚点。
- **会话直接开在 linked worktree 里仍不支持**：`CLAUDE_PROJECT_DIR` 也会是那个 worktree，
  `FindRoot` 仍停在 worktree；再加上每个 worktree 要各自 workspace trust、各自有提交过的
  `.claude/settings.json`。按现有约定会话留在主 checkout。若以后要支持，应另做一项改动：
  `FindRoot`/`FindRootFrom` 识别 linked worktree（`git worktree` 的 common dir）回到主
  checkout 找 `.bonsai/`，影响所有命令，不在本任务。

### 被否的方案

- **写 `.claude/settings.local.json`**：个人、不进 git；hook 注册应与项目资产一样可提交、
  对团队一致。选 `.claude/settings.json`。
- **在 ZCode 也写 matcher 来统一分组形状**：ZCode 没有 matcher 字段，改了就是另一个格式；
  保持 ZCode 原样。
- **matcher 用 `*` 或省略、或带上 `fork`**：用户已定 `clear` 不触发；`fork` 与 ZCode 的触发点
  无关，先不含，将来加只改这一个词。
- **写 `"disableAllHooks": false` 来"确保开启"**：会覆盖用户或上层设置里的关闭决定，也从
  不写全局开关；只在 `true` 时提示。
- **把注册逻辑复制成第二份**：两份校验、合并、序列化会漂移；用 spec 抽出差异共用一套。
- **把 `CLAUDE_PROJECT_DIR` 锚定放进 `FindRoot` 全局**：会让所有命令受该环境变量影响，且
  `bind` 等命令在 Bash 子进程里并不保证有这个变量；只有 hook 需要它。
