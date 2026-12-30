Process: coder: skip (改动是两个测试文件里给构建出的二进制名加平台后缀、启动器里一段 Windows 上的前置检查，做法已经从代码和 CI 日志里核实，改动小到子代理的干净上下文帮不上忙) · doc-reviewer: skip (只有 prd.md 一份文档，事实全部读自代码与 CI 日志) · code-reviewer: self-check (改动小且用户在规划的暂停点名先跳过，2026-12-30)

# PRD — 修好扩展测试在 Windows 上的失败

## Goal

让 12-28-zcode-extension 任务加进来的扩展测试在 Windows 上通过，让 CI 的 Windows 测试作业恢复绿色；同时修掉启动器在 Windows 上失去的那句「bonsai 未安装」提示。测试本身放宽的地方一处都没有：不跳过、不断言变松，Windows 上和另外两个系统跑的是同一批检查。

## Non-goals

- 不改 OpenChamber 服务怎么找到并启动 `bonsai`。产品在 Windows 上能否运行由 npm 包的布局决定（包里有 `bonsai.exe` 和 `.cmd` 垫片），这个任务不动它。
- 不改 npm 包、不改 CI 工作流（`ci.yml` 原样）、不改 `scripts/verify.sh`、不改共享视图测试和两个 manifest 测试。
- 不改启动器在非 Windows 上的行为：还是直接 spawn、靠 ENOENT 分支报错。
- 不做任何 Go 代码改动。

## Current state and facts

**CI 现状（run 52679283043，由推送 884133f 触发）**

- `test (windows-latest)` 的 Verify 步骤失败；macOS 和 Ubuntu 通过。
- 失败的 20 条全部来自这次推送新加的测试：service 测试的父测试加它的 17 条子测试，加 ZCode 启动器测试的 2 条。其余扩展测试（shared view、两个 manifest）和全部 Go、npm 测试在 Windows 上都过了。

**service 测试为什么败（`extensions/openchamber/test/service.test.mjs`）**

- `buildBonsai` 把两个二进制都构建成没有后缀的名字：`<临时目录>/real/bonsai` 和 `<目录>/bin/bonsai`。`go build -o` 原样使用给定的文件名，Windows 上没有扩展名的文件不能被执行。
- CI 日志里第一条报错就是 `spawn C:\...\real\bonsai ENOENT`：测试的 `bonsaiState` 直接 spawn 这个绝对路径，CreateProcess 找不到可执行文件。之后级联——服务自己对 `spawn("bonsai")` 的每次尝试都失败，`/state` 和 `/artifact` 一律答 `bonsai-not-found`（和测试期望的正常答案、`not-found`、`file-too-large` 相反），文件变化事件全部落空（`no bonsai/changed emit ... within 2s`），wrapper 的日志文件从未写出（`ENOENT ... spawns.log`），node 数出 17 条子测试失败。

**launcher 测试为什么败（`extensions/zcode/test/launcher.test.mjs`）**

- `buildBinary` 同样构建成没有后缀的 `bonsai`。第一条测试等不到 JSON-RPC 行，stderr 是 cmd 的报错 `'bonsai' is not recognized as an internal or external command`；第二条测试拿到退出码 1，期望 127（`1 !== 127`）。

**启动器在 Windows 上为什么会丢那句提示（`extensions/zcode/bonsai/server.mjs`）**

- 启动器在 Windows 上用 `shell: true` 启动 `bonsai`，因为 npm 装的 `bonsai` 是 `.cmd` 垫片，Node 不经 shell 不能 spawn 它。命令找不到时，失败方是 cmd 本身：它打印自己的报错、退出 1，启动器的 `error` 事件（ENOENT）根本不发生，所以「install Bonsai」那句提示和退出 127 在 Windows 上都不会出现。cmd 的报错文字还是跟着系统语言走的，靠匹配文字或退出码来补救不可靠。

**验证路径**

- `ci.yml` 在三个系统上跑同一条 `sh scripts/verify.sh`，并且对每个 pull request 也跑。本机没有 Windows，所以 Windows 的验证只能发生在 CI：分支推上去开 PR，三个系统的作业都绿了才进 `main`。
- `verify.sh` 逐个点名五个扩展测试文件；它们需要 node 和 go，不需要 node_modules。

```ref
{"ref": "extensions/openchamber/test/service.test.mjs#buildBonsai", "reason": "两个没有 .exe 后缀的构建输出，Windows 失败的根子"}
{"ref": "extensions/zcode/test/launcher.test.mjs#buildBinary", "reason": "没有 .exe 后缀的构建输出，两条启动器测试失败的根子"}
{"ref": "extensions/zcode/bonsai/server.mjs", "reason": "Windows 上的 shell spawn 与 ENOENT 分支，这句提示要在这里补上 Windows 的路径"}
{"ref": ".github/workflows/ci.yml", "reason": "三个系统同一份 verify.sh，pull_request 也跑，PR 是 Windows 验证的通路"}
{"ref": "scripts/verify.sh", "reason": "逐个点名五个扩展测试文件；验收标准第一条就是它"}
```

## Decisions and reasons

1. **两个测试文件给构建出的二进制名加平台后缀。** 按 `process.platform === "win32"` 决定 `.exe`，其余平台不变；service 测试里两处（`real` 和 wrapper）、launcher 测试里一处。原因：Windows 只能经扩展名执行文件，显式命名让测试不依赖任何 Go 版本对 `-o` 的补名行为。放弃的做法：在 Windows 上跳过这些测试——那会把这一类失败重新藏起来，用户要的是它们在 Windows 上跑通。

2. **启动器在 Windows 上先查一遍 `bonsai` 是否存在，再走 shell spawn；查不到就打印同一句安装提示、退出 127。** 检查用 Windows 自带的 `where.exe`（`spawnSync("where", ["bonsai"], { stdio: "ignore" })`，`status === 0` 即存在）。`where` 沿 PATH 加 PATHEXT 找，和 cmd 解析 `bonsai` 用的正是同一套规则，所以启动器对「找不找得到」的判断和 spawn 本身一致；npm 的 `bonsai.exe` 和 `.cmd` 垫片都查得出来。非 Windows 完全不走这段，行为保持今天的样子；Windows 上查到之后的 spawn 原样保留，查不到的竞争窗口仍由现有的 ENOENT 分支兜底。放弃的做法：匹配 cmd 的报错文字或退出码——文字随系统语言变，退出码不稳定；手写一遍 PATH × PATHEXT 扫描——Node 没有公开的 PATH 查找 API，重写 `where` 徒增会写错的代码；拿 `bonsai --version` 之类去探测——`.cmd` 垫片不经 shell 照样 spawn 不了，绕回原地。

3. **只有 prd.md，不写 design.md 和 implement.md。** 四个条件都成立：步骤顺序不构成约束（两个测试文件加一段守卫，本地检查由项目脚本覆盖）；撤销这个改动就是 revert 提交；没有值得单独记录的东西；Windows 上的检查在 CI 里跑，本地没有可写的多步验证。

4. **落地走 pull request。** 分支推上去、开 PR，PR 的 CI 在三个系统上跑 `verify.sh`，三个都绿之后把 `main` 快进到分支并推送；归档提交照旧落在 `main` 上。原因：本机没有 Windows，`ci.yml` 对 pull_request 也运行，PR 让 `main` 在吸收改动之前先看到 Windows 的结果——这是与惯常落地方式唯一的差别，目的就是不再让 `main` 带着坏的 Windows 运行落地。

5. **分支名用 `windows-ci-tests`，不带日期前缀。** AGENTS.md 说分支按 slug 命名，归档任务里记录的分支名（`windows-ci`、`task-doc-division` 等）都没有日期前缀，照此对齐。

6. **启动器的「找不到」提示收进一个 `missing()`，两个触发点共用。** 前置检查和原有的 ENOENT 分支打印同一句提示、退出同一个码，两处各写一份会让这句提示有两个来源；收进一处后，改措辞只改一个地方。

7. **service 测试收尾删构建目录改用 `rmSync` 的 `maxRetries` / `retryDelay`。** 首次 PR CI（run 52686118744）里 52 条过、1 条败：全部 23 条子测试都通过了，败在收尾钩子——`EPERM: operation not permitted, unlink ...\real\bonsai.exe`。原因是服务被 `child.kill()` 终止后，它的 wrapper 子进程和 wrapper 启动的 `bonsai.exe` 要靠 stdin 关闭自行退出，是异步的；Windows 不允许 unlink 正在运行的 exe。`rmSync` 的 `maxRetries`/`retryDelay` 是 Node 为 EBUSY/EPERM 这类锁定错误准备的，重试整个删除直到进程退出。放弃的做法：`taskkill /T` 杀树或手写等待循环——都是额外机制，`rmSync` 自带即可。

## Acceptance criteria

1. 本地 `sh scripts/verify.sh` 六项全过，最后一行是 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok · extension tests ok`，退出码 0。
2. 任务的 PR 上，CI 的三个测试作业全部通过——`test (windows-latest)` 与 ubuntu、macOS 一起绿。Windows 作业覆盖两处：`extensions/openchamber/test/service.test.mjs` 的全部子测试通过，`extensions/zcode/test/launcher.test.mjs` 的两条测试通过（包括「找不到 bonsai 时打印提示并退出 127」这条在 Windows 上成立）。
