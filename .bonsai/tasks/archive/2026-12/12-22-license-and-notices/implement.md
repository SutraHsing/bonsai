# Implement — LICENSE 与第三方声明

目标、边界与验收判据在 `prd.md`，逐字文本在第 1、6 项。按顺序逐项完成，每项的完成判据
成立才算完成。任务的代码在 worktree `/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-license-and-notices`
里，下面的相对命令都在那里运行；bonsai 命令只在主检出里运行，由 dispatcher 执行。

```ref
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "第 2 项：SyncedFiles 加在它旁边"}
{"ref": "internal/assets/sync/main.go", "reason": "第 2 项加复制逻辑，第 3 项运行它"}
{"ref": "internal/assets/sync_test.go#TestTreeMatchesCanonicalCopies", "reason": "第 2 项要改的守卫测试"}
{"ref": "internal/assets/init_test.go#TestInitFreshProject", "reason": "第 4 项：写死的文件个数"}
{"ref": "cmd/bonsai/main_test.go#TestRunInitPlatformFlags", "reason": "第 4 项：写死的文件个数"}
{"ref": "internal/assets/update_test.go#TestUpdateAgentRename", "reason": "第 5 项：旧基线的搭法，但平台处理见该项的说明"}
{"ref": "README.md", "reason": "第 6 项的改写位置"}
```

1. **根目录的两份声明文件**：都是新建，结尾都是一个换行。
   (a) `LICENSE`，内容为文本 A，共 21 行。
   (b) `THIRD_PARTY_LICENSES.md`，内容为文本 B，共 32 行。从 `MIT License` 那一行到文件末尾，
   必须与上游的 LICENSE 逐字节相同。
   判据：验收 1；验收 2。

   文本 A：

   ```text
   MIT License

   Copyright (c) 2026 Sutra Hsing

   Permission is hereby granted, free of charge, to any person obtaining a copy
   of this software and associated documentation files (the "Software"), to deal
   in the Software without restriction, including without limitation the rights
   to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
   copies of the Software, and to permit persons to whom the Software is
   furnished to do so, subject to the following conditions:

   The above copyright notice and this permission notice shall be included in all
   copies or substantial portions of the Software.

   THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
   IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
   FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
   AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
   LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
   OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
   SOFTWARE.
   ```

   文本 B：

   ```text
   # Third-party licenses

   Bonsai ships the files below under their own licenses.

   ## writing-for-agents

   The skill installed at `.agents/skills/writing-for-agents/`: `SKILL.md`,
   `SKILL-MECHANICS.md`, and `agents/openai.yaml`.

   From https://github.com/mattpocock/skills, unmodified.

   MIT License

   Copyright (c) 2026 Matt Pocock

   Permission is hereby granted, free of charge, to any person obtaining a copy
   of this software and associated documentation files (the "Software"), to deal
   in the Software without restriction, including without limitation the rights
   to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
   copies of the Software, and to permit persons to whom the Software is
   furnished to do so, subject to the following conditions:

   The above copyright notice and this permission notice shall be included in all
   copies or substantial portions of the Software.

   THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
   IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
   FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
   AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
   LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
   OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
   SOFTWARE.
   ```

2. **生成器与守卫测试。**
   - `internal/assets/assets.go`：在 `SyncedDirs` 之后新增 `SyncedFiles`——根目录路径到安装路径
     的映射，`"LICENSE"` 到 `.bonsai/LICENSE`，`"THIRD_PARTY_LICENSES.md"` 到
     `.bonsai/THIRD_PARTY_LICENSES.md`。注释写明：这些是根目录文件，`sync` 把它们复制进 `tree/`
     的另一个路径，`init` 把许可声明装进 `.bonsai/`，提交这个目录的项目就带上了声明。
   - `internal/assets/sync/main.go`：复制完 `SyncedDirs` 之后，把 `SyncedFiles` 里的每个根目录
     文件复制到 `tree/` 下的安装路径，父目录不存在就创建；最后打印的文件数包含它们。
   - `internal/assets/sync_test.go`：`TestTreeMatchesCanonicalCopies` 找正本时，嵌入路径命中
     `SyncedFiles` 的某个安装路径，就取对应的根目录文件（加一个小 helper）。`TestEveryCanonicalAssetIsEmbedded`
     增加一条检查：`SyncedFiles` 的每个安装路径都必须出现在嵌入集合里。
   这时 `TestEveryCanonicalAssetIsEmbedded` 是红的，因为嵌入副本还没有重新生成；第 3 项解决。
   判据：`go build ./... && go vet ./...` 通过。

3. **重新生成嵌入副本**：`go generate ./internal/assets`。`internal/assets/tree/.bonsai/` 下出现
   两个文件。此后根目录的 `LICENSE` 或 `THIRD_PARTY_LICENSES.md` 再有改动，都重新运行一次。
   判据：验收 3；Verification 里输出 `idempotent` 的那一行。

4. **写死的文件个数**：嵌入集合多了两个文件，三处断言连同注释和消息各加 2。
   - `internal/assets/init_test.go` 的 `TestInitFreshProject`：注释开头的 `20 files` 改成 22，
     并在注释里写上多出的是 `.bonsai/` 下的两份声明；断言与消息里的 `20` 改成 `22`。
   - `internal/assets/init_test.go` 的 `TestInitPlatformSubset`：注释 `8 shared skill files + 3
     opencode + 3 codex.` 里加上 `+ 2 license notices`；断言与消息里的 `14` 改成 `16`。
   - `cmd/bonsai/main_test.go` 的 `TestRunInitPlatformFlags`：断言与消息里的 `20` 改成 `22`。
   判据：
   `grep -o -E 'want (20|14|16|22)' internal/assets/init_test.go cmd/bonsai/main_test.go | LC_ALL=C sort`
   输出恰好三行：`cmd/bonsai/main_test.go:want 22`、`internal/assets/init_test.go:want 16`、
   `internal/assets/init_test.go:want 22`；
   `go test -count=1 -run 'TestInitFreshProject|TestInitPlatformSubset|TestRunInitPlatformFlags' ./internal/assets ./cmd/bonsai`
   输出两行 `ok`。

5. **`update` 的两个测试**：在 `internal/assets/update_test.go` 末尾新增。
   旧基线两个测试共用，由嵌入集合拼出来：`Manifest()` 里 `.bonsai/` 之外的每个文件写到磁盘
   并记入清单；`AGENTS.md` 带着 `HarnessBlock()`。清单用
   `writePlatformBaseline(t, dir, sha256Hex([]byte(harness)), platformNames(AllPlatforms), base)`
   写，把五个平台都记上。不能照抄 `TestUpdateAgentRename` 的 `writeBaseline`：清单里没有平台
   列表时，`Update` 按"只装了 Claude"处理，另外三个平台的九个 agent 文件会被当作退役资产
   删掉，这个基线里却有它们。`Update` 的 `platforms` 参数传 nil，其余三个参数用真的 `FS()`、
   `Manifest()` 和那段 harness。
   - `TestUpdateInstallsLicenseNotices`：断言 `res.Platforms` 等于 `AllPlatforms`；没有冲突、
     没有删除；`res.Files` 的路径恰好是 `.bonsai/LICENSE` 与
     `.bonsai/THIRD_PARTY_LICENSES.md`；两个文件在磁盘上与嵌入副本相同；新清单列出了全部
     嵌入文件。
   - `TestUpdateKeepsForeignLicenseFile`：同样的基线，但事先在 `.bonsai/LICENSE` 放一段别的
     内容，不记入清单。断言 `res.Conflicts` 恰好是 `.bonsai/LICENSE`；那个文件的内容没变；
     `.bonsai/THIRD_PARTY_LICENSES.md` 已经装上。
   判据：验收 5；验收 6。

6. **README**：两处。
   (a) 把以 ``Commit `.bonsai/assets.json`, and when`` 开头、以
   `(this repository gitignores its own copies; the asset source keeps no install record).`
   结尾的那一句，换成文本 C（六行）。
   (b) 在文件末尾、Philosophy 第 4 条之后，加上文本 D（一节，前面空一行）。
   判据：验收 7。

   文本 C：

   ```text
   Commit `.bonsai/assets.json` and the two license files beside it, and when
   `claude` or `mcode` is selected `.claude/settings.json` or
   `.minimax/hooks.json`: the manifest is the baseline `bonsai update` syncs your
   installed assets against when a newer binary ships changes — locally modified
   files are kept and reported, `--force` overwrites them (this repository
   gitignores its own manifest; the asset source keeps no install record).
   ```

   文本 D：

   ```text
   ## License

   MIT. `bonsai init` installs this license as `.bonsai/LICENSE`, with
   `THIRD_PARTY_LICENSES.md` beside it — the notice for the one third-party skill
   it ships, Matt Pocock's `writing-for-agents` (MIT). Commit both with the
   manifest: they carry the notices for the assets a project installs.
   ```

7. **全套验证**：运行 Verification。
   判据：Verification 全部符合预期；验收 1–8。

## Verification

整体命令，行尾注释是预期，每行单独运行。跑完再逐条运行 `prd.md` 的验收标准 1–8。

```sh
cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-22-license-and-notices && go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 退出 0；go test 逐个包打印 ok 行
cd /Users/sutra/dev/ai/go/bonsai-worktrees/12-22-license-and-notices && [ "$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)" = "$(go generate ./internal/assets >/dev/null && find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)" ] && echo idempotent   # 输出 idempotent；go generate 失败时右半边为空，这一行不输出
```

## Rollback

- 未提交时：`git checkout -- README.md cmd/bonsai/main_test.go internal/assets`，再删除
  `internal/assets/tree/.bonsai/`、`LICENSE`、`THIRD_PARTY_LICENSES.md`。
- 已提交、未落地：在任务的分支上 `git revert <commit>`。
- 落地后：`git revert <提交>`，重装二进制并运行 `bonsai update`——它把两份安装副本当作已退役的
  资产删除；这两份副本若已被跟踪，把它们的删除提交进去。

## Dispatcher notes（subagent 不执行）

- subagent 不运行 bonsai 命令，本任务自身的流转由 dispatcher 执行。coder 和 reviewer 都在
  worktree 里工作，分支是 `license-and-notices`。
- 按第一行走：文档审核派 `bonsai-doc-reviewer`，代码审核派 `bonsai-reviewer`。
- 计划期间 `main` 前进了（`3acb26d`、`c7e302b`、`ae9f8c3`），都是别的任务落地：MiniMax Code 的
  hook 注册、advance 到 finished 时归档、一条归档记录。对本任务要改的 11 个文件都没有碰。
  worktree 从 `ae9f8c3` 切出。
- 文档审核（2026-12-22，派 `bonsai-doc-reviewer`）：10 条发现，9 条成立并已改进文档。下面的
  项号是改进之后的。
  (1) 第 5 项的旧基线若照抄 `writeBaseline`，`Update` 会把另外三个平台的九个文件当作退役资产
  删掉，两个断言必然失败；已改成 `writePlatformBaseline` 记上全部五个平台，并说明原因。
  (2) 验收 4 原来在临时目录里用 `go run <绝对路径>`，这台机器的 Go 会因为没有 `go.mod` 退出；
  dispatcher 复现后改成先 `go build -C` 再运行二进制。(3) Non-goals 里"不改 Install 一节"与
  第 6 项 a 矛盾（那句就在 Install 里）；已收窄。(4) 验收 7 原来看不出第 6 项 a 做没做；加了
  两个计数。(5) `LICENSE` 原来只核对了头三行和正文；两份文件现在各由 blob id 钉死，dispatcher
  从文档里抽出文本重算过，与审核者给的一致。(6) 第 4 项的 grep 把断言删掉也能通过；改成一条
  既查旧值不在、也查新值在的命令。(7) `idempotent` 那一行原来在 `go generate` 失败时照样输出；
  分号改成了 `&&`。(8) 一条备注说上游许可证变了验收 2 会失败，其实不会；已改。(9) 落地后的
  两份安装副本没有说由哪个提交收进去；已写明是单独的一个提交，Rollback 同步。
  第 10 条——README 的提交说明里没有列 `zcode` 的 `.zcode/config.json`——是原有写法，不在本任务
  里定，已写进 Non-goals 并在批准时提给用户。
- dispatcher 自己改的两处：第 1 项原拆成两项，但验收 1 一条命令核对两份文件，前一项做完时
  判据不可能成立，所以合并；文本 C 是六行，原写五行。
- 编码完成（2026-12-22）：coder 完成 7 项，没有卡住的地方，没有提交。dispatcher 在 worktree 里
  重跑了验收 1–8 和 Verification 的两行，全部成立。改动与计划一致：11 个文件，+272 −16，
  没有超出计划的改动；第 5 项的两个测试共用一个 helper `writePreLicenseBaseline`。coder 指出、
  清单没有覆盖的一处：`internal/assets/assets.go` 的包注释和 `FS` 的注释仍只把 `.agents/`、
  `.claude/` 与 harness block 列为正本，没有列两份根目录的声明文件（dispatcher 读 diff 时确认了
  这两处）。怎么处理见下一条。
- 编码 → 审核的暂停（2026-12-22）：dispatcher 对照计划读了 diff，改动全部在计划之内，建议按
  第一行派 `bonsai-reviewer`，两段过时的注释交给 reviewer 修。用户问 `THIRD_PARTY_LICENSES.md`
  是不是必须写的：必须的只是上游的声明随副本走，文件名和单独成文件是做法之一，建议保留；用户
  说"可以，提交并审核"。提交 `d46ccff`，在 worktree 的分支 `license-and-notices` 上。
- 代码审核（2026-12-22，派 `bonsai-reviewer`）：一条发现，就是上面那两段过时的注释，reviewer
  已改并提交为 `607ceb3`（只改注释，`internal/assets/assets.go`，4 增 3 删）。其余全部成立：
  验收 1–8 和 Verification 在提交后的状态上重跑通过；守卫测试在该失败的三种情况下确实失败；
  两份声明与文档逐字相同；对着上游核对过——上游 LICENSE 仍是那个 blob id，三个技能文件与上游
  逐字节相同，上游目录恰好只有这三个文件，`go.mod` 没有第三方依赖。偏离流程的一处：按
  bonsai-review，修复应在用户逐条接受之后才提交，而 dispatcher 的派发备注写了"修复也提交在
  那里"，所以 reviewer 先提交了；提交只在本地分支上，没有推送，用户若拒绝就让 reviewer 回退。
- 用户对这条修复的裁决（2026-12-22）：不接受照原样的修法。用户的原则——不注释 code base 本身
  能说明自己、而且可能腐坏的部分，免得注释和实现漂移；这种逐个列出文件的注释不要写，直接去除。
  dispatcher 据此让 reviewer 改做（把原则也用到包注释那一段是 dispatcher 的延伸，已向用户
  说明）：`FS` 的注释去掉括号里的路径清单；包注释去掉正本清单，改成指向 `SyncedDirs` 和
  `SyncedFiles`。reviewer 把 `607ceb3` 改写并 amend 成 `c2968cd`（只改注释，5 增 5 删），
  分支是 `ae9f8c3` → `d46ccff` → `c2968cd`，没有推送。dispatcher 重跑两行 Verification 与
  验收 8，成立；reviewer 报告验收 1–7 也都成立。用户看过两段注释的最终文本后说"继续"：
  修复 `c2968cd` 接受，按 bonsai-review 对修过的 diff 再派一次复核（新派，不是续做修复的那个
  reviewer）。下面一条是它的结果。
- 复核（2026-12-22，第二次派 `bonsai-reviewer`，新派）：全部成立，另发现一处注释并修了、没有
  提交——`internal/assets/update_test.go` 里 `writePreLicenseBaseline` 的注释写的是 "all five
  platforms"，而代码传的是 `platformNames(AllPlatforms)`，按用户的原则改成 "every platform"
  （一行）。它还用基线和 HEAD 各编了一个真二进制对跑：旧安装上 `update` 恰好写出两份声明，重跑
  什么都不写；用户自己的 `.bonsai/LICENSE` 被报为冲突、退出 1、文件不动，`--force` 才覆盖；旧
  二进制的 `update` 把两份声明当作退役资产删除，与 Rollback 所写一致。守卫测试在它试的五种破坏
  下都会红。留着没动的两处，都归到发布前：`init` 在从未初始化的项目里覆盖受管路径上的已有
  文件（原有行为）；README Install 一段列举 `init` 装什么时没有提两份声明文件——PRD 把 Install
  的改动限定为一句，`## License` 一节已经说明，第二个任务本来就要重写安装一节。
- 审核 → 收尾（2026-12-22）：用户看了那一行注释的原文和改后的文本后说"接受并收尾"——修复接受，
  并进审核修复提交：`c2968cd` amend 为 `3950294`，信息是 "Remove comments that restate what the
  code defines"；第三次复核按 dispatcher 的建议省掉，用户的同意就是这句话；分支是
  `ae9f8c3` → `d46ccff` → `3950294`。dispatcher 在最终提交上重跑两行 Verification 与验收 8，
  成立。
- reviewer 顺带指出、没有动的：`internal/assets/init_test.go` 里两条解释文件个数的注释也逐项
  列出了构成（"22 files: 8 under .agents/skills …"、"8 shared skill files + 3 opencode + …"）。
  第 4 项规定了它们的措辞，而且它们解释的是紧挨着的那个写死的数字——集合变了，测试本身会红，
  不会悄悄过时。
- reviewer 指出、不在本任务范围的一处：`init` 在从未初始化的项目里会直接覆盖受管路径上已有的
  文件（包括 `.bonsai/LICENSE`），只有 `update` 才报冲突。这是原有行为，PRD 把改 `init` 列为
  不做的事；留给发布前的检查清单或第二个任务。
- 验收 2 的 blob id 取自 2026-12-22 上游 `main` 上的 `LICENSE`
  （`gh api repos/mattpocock/skills/contents/LICENSE`）。这一条只和写死的值比，不查上游。
- `TestUpdateAgentRename` 不用改：它的旧基线由"嵌入集合减去若干文件"拼出，会连带包含两份声明，
  期望写入的文件仍然只有三个 agent。
- 落地后（dispatcher）：先 `go install ./cmd/bonsai`，再在主检出里运行 `bonsai update`。它会写出
  `.bonsai/LICENSE` 与 `.bonsai/THIRD_PARTY_LICENSES.md`。归档提交只收任务目录，这两份安装副本
  由其后的单独一个提交进入 `main`。
- 第二个任务 `release-pipeline`：让发布压缩包和 npm 包带上根目录的这两个文件。
- 上游的 `writing-for-agents` 或它的许可证更新时没有自动检查：`THIRD_PARTY_LICENSES.md` 的
  版权行要对照上游的 LICENSE 人工复核。
- 落地与 dogfood（2026-12-22，用户批准执行上面那条的四步）：主检出 `git merge --ff-only
  license-and-notices`，快进 `d46ccff`、`3950294`（`main` 自 `ae9f8c3` 未前进，无需变基）。
  `go install ./cmd/bonsai` 后在仓库根目录 `bonsai update`：退出 0，写出
  `.bonsai/LICENSE` 与 `.bonsai/THIRD_PARTY_LICENSES.md`，`AGENTS.md: harness block
  unchanged`、`platforms: claude, zcode`，无冲突；`.bonsai/assets.json` 追加两条 SHA256，
  本仓库 gitignore 它，不进提交。归档用刚安装的二进制跑 `bonsai task advance
  12-22-license-and-notices`：输出 `-> finished` 与
  `archived: .bonsai/tasks/archive/2026-12/12-22-license-and-notices`，`finishedAt` 写入
  归档 `task.json`，活动目录消失，`bonsai task list` 不再列出本任务。归档提交 `aebfe2c`
  只收任务目录，安装副本提交 `0002b57` 只收两份 `.bonsai/` 声明。
- 落地后复核：`main` 上重跑验收 1、2、3、5、6、7 全部成立；两份声明在根目录、`.bonsai/`、
  嵌入树三处逐字节相同；`bonsai update` 重跑无文件写入。验收 8 的路径范围以原
  `merge-base main HEAD` 为准，归档后 `main` 前移，其字面命令不再适用；两个代码提交本身
  仍是那 11 个文件。未推送 `origin/main`（用户说先别推），分支与 worktree 保留。
  三件遗留照旧：`init` 在从未初始化的项目里覆盖受管路径、README Install 一段未提两份声明、
  上游许可证更新靠人工复核。
- 收尾（2026-12-22，用户随后批准）：先清理后推送。删前确认 worktree 干净、分支提交全部已在
  `main`，然后 `git worktree remove ../bonsai-worktrees/12-22-license-and-notices` 与
  `git branch -d license-and-notices`（was `3950294`）。上面"未推送 `origin/main`、分支与
  worktree 保留"记的是当时的状态，这一步之后不再成立。`git fetch origin` 确认 0 behind /
  5 ahead，`git push origin main` 快进 `ae9f8c3..a55edf6`，本地 `main` 与 `origin/main`
  同为 `a55edf6`；本条 dogfood 补记另起一个提交推到远端。
