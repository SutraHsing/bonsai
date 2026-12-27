Process: coder: skip (改的是测试里两行断言和一个小函数，改动很小，主会话直接写) · doc-reviewer: skip (只写 prd.md 的小任务，一处改动，没有顺序问题，也没有要单独留档的东西) · code-reviewer: self-check (改动是两行断言和一个小函数，有模拟脚本和 CI 两道验证)

# PRD — Windows 的 CI：发布测试不再查 Windows 上没有的可执行位

## Goal

让 `sh scripts/verify.sh` 在 Windows 上也全过。

改的是 `npm/test/publish.test.mjs`。把“文件可执行”的判断收成一个小函数 `isExecutable`：在 Windows 上直接算通过，在别的系统上照旧查 `mode & 0o111`。两处断言改用它。发布脚本 `npm/publish.mjs` 不动。

## Non-goals

- 不改 `npm/publish.mjs`。CI 失败在测试，脚本在各个系统上做的是同一件事。
- 不把另外两个在 Windows 上跳过的测试改成能跑。它们用的假 npm 是 POSIX shell 脚本，这是发布自动化任务当时的设计，要改是另一件事。
- 不改 CI 的工作流。Windows 上照旧跑 npm 测试。
- 不动 `implement.md` 和 `design.md` 的更名，那是另一个任务。

## 现状与事实

- CI 在 `.github/workflows/ci.yml` 里，在 ubuntu、macos、windows 三个系统上各跑一次 `sh scripts/verify.sh`。Node 只在 Linux 上显式安装，但 GitHub 的 Windows 和 macOS 镜像自带 Node，所以 npm 测试三个系统都跑。`scripts/verify.sh` 找不到 node 时会跳过 npm 测试。
- 最近一次 CI 是运行 `52116090591`（2026-12-27）。Ubuntu 和 macOS 成功。Windows 上 gofmt、go vet、go build、go test 都是 ok，npm 测试失败，只有一处：`npm/test/publish.test.mjs` 第 93 行 `assert.ok(statSync(…bin/bonsai.js).mode & 0o111)`，实际值 0。第 109 行对每个平台的二进制有同样的断言，测试在前一处停下，没有走到。
- 原因是 Windows 的文件系统没有可执行位。Node 在 Windows 上 `statSync` 返回的 `mode` 不带 `0o111`，`chmodSync` 只能切换只读属性。`npm/publish.mjs` 第 134 行和第 148 行的 `chmodSync(…, 0o755)` 在 Windows 上不报错，也没有能查到的效果。
- 同一个测试文件里，两个 “real publish …” 测试写着 `{ skip: process.platform === "win32" }`。
- 模拟脚本在本任务目录：`simulate-no-exec-bit.mjs`。它用 Node 的 `--import` 预加载，做两件事：把 `process.platform` 改成 `win32`；把 `fs.statSync` 返回的 `mode` 去掉 `0o111`，再调用 `syncBuiltinESMExports()`，让测试文件里按名字导入的 `statSync` 也换成改过的这一个。两件事都要做，因为修复按平台名判断，而 Windows 上看到的现象是没有可执行位。第一版脚本只做了第二件，在修好的文件上仍然失败，编码时补上了第一件。
- 2026-12-27 实测，本机 Node 是 v26.7.0。在没有改动的 `main`（`606dad5`）上：不带模拟跑这个测试文件，7 个测试，7 过 0 败；带模拟跑，4 过 1 败 2 跳过，败的是第 93 行，实际值 0，和 CI 的日志一致。在改过的 worktree 里带模拟跑：5 过 0 败 2 跳过。跳过的两个是 “real publish …” 测试，它们在真的 Windows 上也跳过。
- 项目的验证是 `sh scripts/verify.sh`，它跑 `node --test "npm/test/*.test.mjs"`。没有别的测试读这个文件。

```ref
{"ref": "npm/test/publish.test.mjs", "reason": "要改的文件，第 93 行和第 109 行"}
{"ref": "npm/publish.mjs", "reason": "两处 chmodSync 所在，不改"}
{"ref": ".github/workflows/ci.yml", "reason": "三个系统各跑一次 verify.sh"}
{"ref": "scripts/verify.sh", "reason": "项目的验证，含 npm 测试"}
```

## 决定与理由

**用户定的（2026-12-27）**

1. 改法：可执行位的判断收成一个小函数，在 Windows 上直接算通过，其余系统照旧查；断言本身留着，第一个测试的其余检查照旧在 Windows 上跑。

   ```js
   // Windows has no executable bit: statSync never reports one, and chmodSync only toggles read-only.
   const isExecutable = (p) => process.platform === "win32" || Boolean(statSync(p).mode & 0o111);
   ```

   被否的做法有三个。整个第一个测试在 Windows 上跳过：那样 Windows 上连“七个包按顺序装好、内容对”都不查了，而这些在那里本来能查。把断言整个删掉：macOS 和 Linux 上这个检查有效，不该一起丢。CI 在 Windows 上不跑 npm 测试：那样这个失败以后不会再被发现。

2. 用模拟脚本在本地证明。改之前，带模拟跑要败在第 93 行；改之后，带模拟跑要全过。真正的确认是推送之后 CI 的 Windows 作业成功。

**我的提议（在 PRD 暂停里请用户过目）**

3. 判断写成一个小函数，不在两处各写一个条件。理由：原因只写一次，就是注释那一句；两处断言读起来一样。被否的做法是两处各写一行 `if (process.platform !== "win32")`。
4. 注释一行，只说代码说不出的那件事，也就是 Windows 为什么没有可执行位。两处断言各带一句说明，失败时报出是哪个文件。
5. 模拟脚本留在任务目录，不加进 `npm/test/`。理由：它只为这一次证明而写；长期的检查是 CI 的 Windows 作业。任务目录随归档进仓库，脚本跟着留下。
6. 只写 `prd.md`，四条理由都成立。顺序不是约束，只有一处要改。撤销就是 revert 这一个提交。没有要单独留档的决定或契约：那段代码记在第 1 条里。项目的验证覆盖了这个改动需要的检查：`verify.sh` 保持全过，模拟脚本和 CI 证明 Windows 上的结果。
7. Process 行三个级别都取轻的：coder 不派，文档评审不派，代码评审由主会话自查。理由写在行上括号里；按规矩，不派和自查要用户点头，用户 2026-12-27 批准了。批准前用户提了一条写法上的要求：不用任何比喻和暗喻，这份文档里原有的三处已经改成直说的句子。

**编码时定的（2026-12-27）**

8. 模拟脚本要改两件事，平台名和 `mode`，理由记在“现状与事实”里。验收标准第 3 条原来的数法有错：定义那一行写的是 `isExecutable = `，后面没有括号，按 `isExecutable(` 数不到它。改成定义和使用分开数。

## 验收标准

命令都在代码所在的 worktree 里运行。`base` 是 `task.json` 记下的提交。`sim` 是模拟脚本的绝对路径：主检出里本任务目录下的 `simulate-no-exec-bit.mjs`。

1. `sh scripts/verify.sh` 输出 `verify.sh: gofmt ok · go vet ok · go build ok · go test ok · npm tests ok`。
2. 可执行位的判断只剩一处，在小函数里：`grep -c 'mode & 0o111' npm/test/publish.test.mjs` 输出 1。
3. 小函数定义一处、使用两处：`grep -c 'const isExecutable = ' npm/test/publish.test.mjs` 输出 1；`grep -c 'assert.ok(isExecutable(' npm/test/publish.test.mjs` 输出 2。
4. 模拟 Windows 时这个文件没有失败：`node --import "$sim" --test npm/test/publish.test.mjs >/dev/null 2>&1; echo "exit $?"` 输出 `exit 0`，并且 `node --import "$sim" --test npm/test/publish.test.mjs 2>&1 | grep 'ℹ fail'` 输出 `ℹ fail 0`。改之前同一条 `echo` 命令输出 `exit 1`，2026-12-27 在 `606dad5` 上试过。
5. 不模拟时也全过，其余系统的行为没有变：`node --test npm/test/publish.test.mjs >/dev/null 2>&1; echo "exit $?"` 输出 `exit 0`。
6. 只改了这一个文件：`git diff "$base" --name-only -- . ':(exclude).bonsai'` 只输出 `npm/test/publish.test.mjs` 这一行。
7. 改动里没有不该进仓库的名字：`git diff "$base" -- . ':(exclude).bonsai' | grep -c -i -E 'tre''llis|gra''b'` 输出 0。
8. 推送之后才能查，推送后补记结果：最近一次 CI 的三个作业都成功，`gh run list --branch main --limit 1 --json conclusion --jq '.[0].conclusion'` 输出 `success`。
