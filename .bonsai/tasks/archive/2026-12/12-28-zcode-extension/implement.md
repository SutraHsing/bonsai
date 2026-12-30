# Implement — ZCode 侧栏面板与两个面板共用的 Go 核心

## Checklist

每一步做完单独提交。括号里是这一步满足的验收标准（prd.md）或本文件的检查行。

1. `internal/task`：增加导出的 `PhaseSkill`，`SessionLine` 改用它或者继续直接查表。（prd 2、9）

2. `internal/mcp`：换行分帧、按 `id` 对应、方法分派、五个错误码、每个 URI 的订阅计数，以及计数从 0 变成 1 和从正数变成 0 时的回调；测试覆盖这些，不碰文件系统。（prd 2）

3. `internal/panel` 的读取部分：`task.json` 的宽松解码、列任务、一个会话的绑定、记录文件名解析、按任务和平台分组、任务文档、文档读取和大小上限、轨迹、阶段技能、`baseShort`、`worktreePath`。在删除 `state.test.mjs` 之前，先从提交 `fae6241` 读它，把每一条断言写成 Go 测试里的一条；只读的断言（过期记录仍在、快照前后目录树一致）也在这一步。（prd 2）

4. `internal/panel` 的变更检测：指纹、500 毫秒、按订阅数启动和停止、`revision`；测试用真实的文件改动和不超过 2 秒的等待。（prd 2）

5. `internal/panel` 的处理函数和 `cmd/bonsai` 的 `mcp` 子命令：两个工具、两个资源、从 `_meta` 取会话、`--directory`、`--page`、stdin 结尾和信号时退出、用法文字；协议测试把请求行写进服务、从服务读应答行；`cmd/bonsai` 的测试覆盖参数和用法。（prd 2、11）

6. `extensions/shared`：元素树的 `h`、`mount`、`cards`、样式文件；测试在没有 DOM 的 Node 里断言 design.md 第 8 节列出的每一种情形。（prd 5）

7. `extensions/zcode`：清单、市场清单、启动器、页面源码、构建脚本、`package.json` 和锁文件、两个测试；构建 `bonsai/panel.html` 并提交。（prd 3、4、7）

8. **暂停，和用户一起在 ZCode 里检查。** 做法见本文件 Verification 的 Z1。检查的结论记进 prd.md 的 Current state and facts；页面这一侧要改的地方在这一步改完、重建、重新更新插件，再请用户看一次。（prd 12 的第一条）

9. `extensions/openchamber`：服务改成转发（design.md 第 6 节），面板改成共享视图加宿主交互，`panel/index.html` 只留骨架，构建脚本多输出一个样式文件，删除 `state.js`、`state.test.mjs`、`no-recursive-watch.cjs`，改写 `service.test.mjs` 和 `manifest.test.mjs`，改 `package.json` 的测试脚本，重建两份产物和新产物并提交。（prd 6、7）

10. `scripts/verify.sh` 的第六项改名并换成新的文件列表。（prd 1）

11. README，由主会话写：主 `README.md` 的小节、`extensions/zcode/README.md`、`extensions/openchamber/README.md` 的改动。（prd 8）

12. coder 跑完 prd.md 的第 1 到 11 条和本文件 Verification 的全部检查行；然后 dispatcher 和用户做 prd.md 第 12 条的第二条（OpenChamber）。（prd 1–11、12）

## Verification

每一条都能在新的 shell 里单独运行。`<worktree>` 是任务的工作树目录。

V1. 统一检查：

```sh
cd <worktree> && sh scripts/verify.sh
```

退出码 0；最后一行是六项，每项是 ok 或 skipped；输出含 `verify.sh: extension tests ok`。

V2. 构建二进制，后面各条都用它：

```sh
cd <worktree> && B="$(mktemp -d)/bonsai" && go build -o "$B" ./cmd/bonsai && "$B" --version
```

退出码 0，输出一行版本。

V3. 在临时项目里直接对 `bonsai mcp` 说协议（任务状态 reviewing，绑定到会话 `s1`；另有一个指向不存在任务的过期记录）：

```sh
B="$(mktemp -d)/bonsai" && go build -C <worktree> -o "$B" ./cmd/bonsai && d="$(mktemp -d)" && mkdir -p "$d/.bonsai/tasks/demo" "$d/.bonsai/.runtime/sessions" && printf '{"status":"reviewing","title":"Demo","base":"0123456789abcdef"}\n' > "$d/.bonsai/tasks/demo/task.json" && printf '{"task":"demo"}\n' > "$d/.bonsai/.runtime/sessions/zcode-s1.json" && printf '{"task":"gone"}\n' > "$d/.bonsai/.runtime/sessions/zcode-s2.json" && cd "$d" && printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}' '{"jsonrpc":"2.0","method":"notifications/initialized"}' '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"bonsai_state","arguments":{},"_meta":{"session_id":"s1"}}}' | "$B" mcp; echo "exit=$?"; test -f "$d/.bonsai/.runtime/sessions/zcode-s2.json" && echo stale-record-kept
```

输出一共两行（`initialize` 和 `tools/call` 的应答），第二行含 `"dir":"demo"`、`"skill":"bonsai-review"`、`"platform":"zcode"`；`exit=0`；最后一行是 `stale-record-kept`（过期的记录没有被删）。

V4. 子命令、用法和一个没有 `.bonsai` 的目录：

```sh
B="$(mktemp -d)/bonsai" && go build -C <worktree> -o "$B" ./cmd/bonsai && "$B" 2>&1 | grep -n 'mcp'; "$B" mcp --bogus; echo "bogus-exit=$?"; d="$(mktemp -d)" && cd "$d" && printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"bonsai_state","arguments":{}}}' | "$B" mcp; echo "exit=$?"
```

第一条的输出里 `rootUsage` 有 `mcp` 一行；`--bogus` 输出以 `usage: bonsai mcp` 开头的一行，`bogus-exit` 不是 0；最后一段的输出第二行含 `"project":false`，`exit=0`。

V5. ZCode 的启动器和清单：

```sh
cd <worktree> && node --test extensions/zcode/test/launcher.test.mjs extensions/zcode/test/manifest.test.mjs
```

退出码 0，输出 `fail 0`。

V6. 共享视图：

```sh
cd <worktree> && node --test extensions/shared/test/view.test.mjs && grep -q 'shared' extensions/openchamber/src/panel.js && grep -q 'shared' extensions/zcode/src/panel.js && echo both-import-shared
```

退出码 0，输出 `fail 0` 和 `both-import-shared`。

V7. OpenChamber 的服务和清单，`state.js` 已删：

```sh
cd <worktree> && node --test extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs && test ! -e extensions/openchamber/src/state.js && test ! -e extensions/openchamber/test/state.test.mjs && echo state-js-removed
```

退出码 0，输出 `fail 0` 和 `state-js-removed`。

V8. 构建确定性，两份产物都重建后与提交的一致：

```sh
cd <worktree>/extensions/openchamber && rm -f panel/main.js service/main.js panel/main.css && npm ci && npm run build && git diff --exit-code -- panel/main.js panel/main.css service/main.js && cd ../zcode && rm -f bonsai/panel.html && npm ci && npm run build && git diff --exit-code -- bonsai/panel.html && cd <worktree> && git ls-files --error-unmatch extensions/openchamber/panel/main.js extensions/openchamber/panel/main.css extensions/openchamber/service/main.js extensions/zcode/bonsai/panel.html && echo builds-deterministic
```

退出码 0，diff 为空，四个产物都被 git 跟踪，输出 `builds-deterministic`。（只比对 `git diff` 不够：没有被跟踪的文件不会出现在 `git diff` 里，所以还要 `git ls-files` 这一步。）

V9. README：

```sh
cd <worktree> && grep -q 'extensions/zcode/README.md' README.md && grep -q 'extensions/openchamber/README.md' README.md && grep -q 'Add Plugin Marketplace' extensions/zcode/README.md && grep -qi 'PATH' extensions/openchamber/README.md && echo readme-ok
```

输出 `readme-ok`；再打开 `README.md` 看一眼小节的位置（Install 之后、Philosophy 之前）。

V10. 依赖、范围和不动的文件（比较分支上的提交）。每一段的输出单独看：

```sh
cd <worktree> && { test -z "$(git diff --name-only main...HEAD -- go.mod go.sum)" && echo no-new-deps || echo unexpected-deps; } && echo "--- internal/task (expect task.go and session.go only):" && git diff --name-only main...HEAD -- internal/task && echo "--- must stay empty:" && git diff --name-only main...HEAD -- docs AGENTS.md .agents .claude .zcode/agents internal/assets .bonsai/assets.json .opencode && echo "--- outside scope (expect nothing before this line's end):" && git diff --name-only main...HEAD | grep -v -E '^(extensions/|internal/panel/|internal/mcp/|cmd/bonsai/|internal/task/task\.go$|internal/task/session\.go$|scripts/verify\.sh$|README\.md$|\.bonsai/tasks/)' || true
```

输出 `no-new-deps`；`internal/task` 下只有 `task.go` 和 `session.go`；「must stay empty」之后没有文件名；「outside scope」之后没有文件名。

Z1. ZCode 里的检查（第 8 步，和用户一起）：

- 先让 PATH 上的 `bonsai` 是这个工作树的代码：在 `<worktree>` 里运行 `go build -o "$(command -v bonsai)" ./cmd/bonsai`。PATH 上原来那个二进制是从 `main` 手工安装的，没有 `mcp` 子命令。ZCode 启动插件时用的 PATH 里有 `/Users/sutra/go/bin`（探针的服务进程记录过它的 PATH），`bonsai` 就在那里。
- 如果探针插件 `bonsai-probe` 还装着，先在「设置 → 插件」里卸载它，避免两个面板同时出现。
- 在 ZCode 里：「插件市场 → 添加 → 添加插件市场」，粘贴 `<worktree>/extensions/zcode`；然后在「个人」里找到 `bonsai-plugins` 市场下的 `Bonsai`，点「安装」。
- 新开一个任务（旧任务可能保留旧的能力清单），在一个有 `.bonsai` 的项目里运行 `/bonsai-start` 绑定一个会话，打开 Bonsai 面板。
- 看：四张卡片按顺序显示；运行 `bonsai task advance` 后一秒内状态、轨迹、阶段技能更新；点开一个任务文档看到预览；点 Copy 按钮看反馈；关闭再打开面板。
- 记下：当前权限模式下取状态有没有弹确认；如果不是 yolo 模式，换一个模式试一次并记下；Copy 能不能用；预览里的链接点了有没有反应。
- 改了页面源码之后：`npm run build`，提交 `panel.html`，在 ZCode 的「市场源」里刷新 `bonsai-plugins`，在插件详情里点「更新」，新开任务再看。

Z2. OpenChamber 里的检查（第 12 步之后，和用户一起）：打开 Bonsai 面板，看四张卡片和 ZCode 的一致；平台徽标、展开会话 ID、复制和现在一样；改 `task.json` 后面板更新。OpenChamber 加载的是主检出里的 `extensions/openchamber/`，所以这项检查在合入 `main` 之后做；合入之前能做的是 V7。如果已安装的扩展路径可以改成指向工作树里的 `extensions/openchamber/`，就在合入之前做。

最后，逐条回到 prd.md 的 Acceptance criteria 1 到 11，每条按它写的命令和结果核对一遍。

## Rollback

- 每一步是一个提交。合入之前撤销某一步，是在工作树里 `git revert` 那个提交；全部放弃是删除工作树和分支。
- 第 7 步装进 ZCode 的插件：「设置 → 插件」里卸载 `bonsai`；「市场源」里移除 `bonsai-plugins`。
- Z1 的第一条改了 PATH 上的 `bonsai` 二进制：回到主检出运行 `go build -o "$(command -v bonsai)" ./cmd/bonsai` 就恢复成 `main` 的版本。
- 第 9 步删除的三个文件都在 git 历史里（`fae6241` 及之前），`git checkout fae6241 -- <路径>` 可以取回。
- 构建产物随时可以用 V8 的命令重建。

## Dispatcher notes

- coder 分两次派发，都是同一个子代理：第一次是第 1 到 7 步，它回来之后 dispatcher 和用户做 Z1；然后把 Z1 的结论发给同一个子代理（用 SendMessage 续上它的上下文），它做第 9 和 10 步，再跑 prd.md 的 1 到 11 条和 V1 到 V10。第 8 步里页面要改的地方，由续上的子代理改。
- 第 11 步的 README 由主会话写（prd.md 的 Process 行和 coder 的分工规则：README 这类措辞由用户判断的文字归主会话）。可以在等 coder 的第一次派发时写。
- coder 需要 Go 1.25.5、Node 20 以上和 npm；构建在 `extensions/openchamber` 和 `extensions/zcode` 里各要一次 `npm ci`。
- 主检出里 `.zcode/agents/` 的三个文件有未提交的改动（模型档位的试验），它们不在工作树里，不要动，也不要带进提交。
- 每个提交之前按 `commit-messages` 技能的规则，并且要用户确认；提交在工作树里做。
- Go 测试里等通知的用例，等待不超过 2 秒一个；`go test` 全包的时间不应比现在多出几秒以上。
- 第 12 步之后的转阶段按 bonsai-code 技能的编码暂停来做：总结、呈现、等用户批准后再进入 reviewing。
- Z2 在合入之前做了（2026-12-30）：用户把 `~/.config/openchamber/extensions.json` 的 `paths` 第三项换成了工作树的 `extensions/openchamber`。合入 `main` 之后、删除工作树之前，把这一项换回 `/Users/sutra/dev/ai/go/bonsai/extensions/openchamber`，这是用户机器上的配置，改之前说一声。
