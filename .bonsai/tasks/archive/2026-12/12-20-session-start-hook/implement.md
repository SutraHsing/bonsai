# Implement — SessionStart hook：一行定位与会话任务绑定

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用；其余行为以
design.md 为准。任务分支从 `main` 分出，验证里的基线就用 `main`。

1. **会话身份与绑定记录**：新文件 `internal/task/session.go`，按 design 第 2、4 节实现
   `SessionIdentity`、`validSessionID`、`Store.Bind`、`Store.LookupBinding`、`Store.SessionLine`。
   多个来源的合成也放这里：一个小函数按顺序挑出第一个合规的 id，hook 与 bind 都用它。
   测试放 `internal/task/session_test.go`。
   {"ref": "internal/task/store.go#Store", "reason": "绑定方法挂在 Store 上，复用 Load、List"}
   {"ref": "internal/task/task_test.go", "reason": "现有 task 包测试的夹具风格"}
   判据：`go test ./internal/task -run 'Session|Bind|LookupBinding' -v` 全部 PASS，且覆盖：嵌套时
   `CLAUDECODE` 优先于 ZCode 的变量；环境变量为空串按没设算；id 白名单；不合规的来源落到下一个
   来源，全都无合规 id 时算没有会话；Bind 写出记录与 `.gitignore`；精确名与两个候选名都读得到；
   精确名解析失败时不删也不试别的名字；SessionLine 的四种输出（已绑定、一个未完成、多个未完成、
   没有任务）；任务目录不存在或已 finished 时删记录；解析失败时不删。

2. **阶段映射与结束清理**：`internal/task/task.go` 加 `phaseSkill`；`Store.Advance` 推到 finished
   时删掉指向该任务的记录。
   {"ref": "internal/task/task.go#next", "reason": "phaseSkill 放在 next 表旁"}
   {"ref": "internal/task/advance.go#Store.Advance", "reason": "清记录的落点，在 Save 之后"}
   判据：`go test ./internal/task -run 'PhaseSkill|Advance' -v` 全部 PASS；其中有一个测试断言
   `next` 里有后继的每个状态都在 `phaseSkill` 里（bonsai-start 的路由表是散文，不钉），另有一个
   断言任务推到 finished 后记录消失、别的任务的记录还在。

3. **hook 注册**：新文件 `internal/assets/hooks.go`，按 design 第 5 节实现校验、合并、识别、摘除；
   `manifest` 加 `Hooks []string`（JSON 键 `hooks`，空时省略）。测试放 `internal/assets/hooks_test.go`。
   {"ref": "internal/assets/init.go#manifest", "reason": "清单结构"}
   {"ref": "internal/assets/update.go#readManifest", "reason": "旧清单兼容读法，新字段同样要容忍缺失"}
   判据：`go test ./internal/assets -run Hook -v` 全部 PASS，且覆盖：文件不存在时创建；空文件与全是
   空白当作 `{}`；已有其它键合并后值不变，夹具含 `1.0`、`1e3` 与超出 float64 的整数且写法原样，
   `<` 不被转义；条目已在则返回"未改动"且不写；新条目追加在数组末尾，已有组与条目不变；
   `hooks.enabled` 为 `false` 时保持并给出提示；`hooks.enabled` 缺失且已有别的条目时给出提示；
   条目带 `"enabled": false` 也算本工具的条目，不改；摘除只删本工具的条目、整组空了连组删；
   `process` 型条目也算本工具的；不是合法 JSON、根不是对象、`hooks` / `events` / `SessionStart`
   类型不对时报错且不写。

4. **init 与 update 接线**：`Init` 在选了 `zcode` 时合并并记入清单；`Update` 按 design 第 5 节的
   表处理，冲突项是 `.zcode/config.json`，并入 `Result.Conflicts`。两者都先读并校验
   `.zcode/config.json`，再写任何文件。`Result` 增加 `HooksAdded []Platform` 与
   `HookNotes []string`。
   {"ref": "internal/assets/init.go#Init", "reason": "写入顺序：清单最后写，注册的校验在最前"}
   {"ref": "internal/assets/update.go#Update", "reason": "冲突、退役、平台增减的现有处理"}
   判据：`go test ./internal/assets` 通过；新增测试覆盖：init 写入注册并在清单记下；旧清单没有
   `hooks` 字段时 update 正常；用户删了条目时记冲突、清单照旧记着、`--force` 加回；条目在而旧
   清单没有记录时收编记下；取消 `zcode` 时摘掉条目并从清单去掉；配置不合法时 init 与 update 都
   没有写任何文件。

5. **CLI**：`cmd/bonsai/main.go` 加 `runHook` 与 `runBind`，按 design 第 3、6 节。目标文本：
   {"ref": "cmd/bonsai/main.go#runTask", "reason": "接线位置、FlagSet 与输出风格"}
   {"ref": "cmd/bonsai/main_test.go", "reason": "CLI 测试的夹具风格"}
   - `rootUsage` 的 commands 末尾加一行：
     ```
       hook    SessionStart hook: one line naming the session task, or silence
     ```
   - `taskUsage` 的 `advance` 行之后加两行，说明文字与其它行一样从第 25 列开始：
     ```
       bind [--session <id>] <task>
                             bind this session to a task
     ```
   - `rootUsage` 的 `task` 行换成：
     ```
       task    task lifecycle: new, list, status, advance, bind
     ```
   - `bindUsage` 换成 `usage: bonsai task bind [--session <id>] <task>`；`runBind` 用 `cmdFlagSet`
     解析 `--session`，与其它子命令一致，不自己扫描参数。
   - `runInitWith` 在 `Restart the session` 那行之前，选了 `zcode` 时输出一行：
     ```
     ZCode will ask you to trust this workspace's hook at the next session start
     ```
     `runUpdate` 只在 `HooksAdded` 非空时输出这一行，并为每条 `HookNotes` 输出一行，都在冲突汇总
     之前。
   - `bind` 成功时输出 `<任务目录名> -> session <会话id>`；`--session` 给了但不合规时报
     `invalid session id "<id>"`，哪里都没有会话 id 时报 `no session id (pass --session <id>)`。
   - hook 的非预期内部错误在 stderr 写一行 `bonsai hook session-start: <错误>`。
   判据：`go test ./cmd/bonsai -run 'Hook|Bind' -v` 全部 PASS，且覆盖：stdin 给 id 时输出 design
   第 3 节的 JSON；不在 bonsai 项目里 stdout 为空、退出 0；没有会话 id 时 stdout 为空、退出 0；
   参数不对时非 0 退出；选项写在任务名后面时按用法错误退出非 0；bind 取不到会话 id 时退出非 0；
   bind 对已结束的任务退出非 0。`go test`
   在 ZCode 会话里会继承会话 id 变量：凡断言"没有会话"的测试都用 `t.Setenv` 把
   `ZCODE_SESSION_ID`、`CLAUDE_SESSION_ID`、`CLAUDE_CODE_SESSION_ID`、`CLAUDECODE` 清成空串。

6. **bonsai-start 第 1 步加 bind**：在 step 1 最后一条（`New work:` 那条）之后空一行，加入：
   {"ref": ".agents/skills/bonsai-start/SKILL.md", "reason": "step 1"}
   ```markdown
      With the session task settled — new or picked — run `bonsai task bind <task>`; when it fails for want of a session id, say so and carry on unbound.
   ```
   然后运行 `go generate ./internal/assets`。
   {"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
   判据：`grep -n "bonsai task bind" .agents/skills/bonsai-start/SKILL.md` 恰好一行且在 step 1 内；
   `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd"`
   通过；第二次运行 `go generate ./internal/assets` 无 diff。

7. **README**：两处，逐字采用，按 80 列重新折行。
   {"ref": "README.md", "reason": "Install 一节"}
   - 把 `When `claude` is among the selected platforms, … Restart your agent session and run `/bonsai-start`.` 整句换成：
     ```
     When `claude` is among the selected platforms, skills are also linked under `.claude/skills` and CLAUDE.md is linked to AGENTS.md. When `zcode` is among them, a SessionStart hook is registered too: at every session start it names the session's task, or points to `/bonsai-start` when the session has no task. ZCode asks you to trust the workspace's hooks at the next session start — trust it once; to switch the hook off, set `"enabled": false` on its entry in `.zcode/config.json`. Restart your agent session and run `/bonsai-start`.
     ```
   - 把 `` `list`, `status` and `refs` are there for looking. `` 换成：
     ```
     `bind <task>` ties the session to a task so the hook can name it; `list`, `status` and `refs` are there for looking.
     ```
   判据：`grep -n "trust it once" README.md`、`grep -n "bind <task>" README.md` 与
   `grep -n "switch the hook off" README.md` 各有输出。

8. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Dispatcher notes（subagent 不执行）

- subagent 不流转任务状态；Verification 里跑的 `/tmp/bonsai-verify` 是待测二进制，只在临时目录里跑。
- ZCode 会话的 shell 自带 `ZCODE_SESSION_ID`、`CLAUDE_SESSION_ID`、`CLAUDE_CODE_SESSION_ID`。
  Verification 用 `/tmp/bonsai-noid` 把它们清掉再跑待测二进制，否则"没有会话 id 应当失败"的检查
  会反过来通过。
- 仓库里现在有一个未跟踪的探针配置 `.zcode/config.json` 和 `/tmp/bonsai-hook-spike/`，是规划阶段
  测 hook 用的。不要提交，也不要让它们进入测试；不要在仓库根目录运行 `bind`。
- 编码子代理留下、未经判断的实现选择：配置条目写入时键按名称排序（`command`、`timeout`、`type`），
  与 PRD 里写的顺序不同；`HookRegistered` 对外公开但只有测试在调用；取消 `zcode` 时保留了
  `SessionStart` 数组（可能为 `[]`）与 `hooks.enabled`；`null` 与顶层 JSON 之后的多余内容按类型
  错误处理。
- dogfood（dispatcher，落地后）：先删掉探针配置与 `/tmp/bonsai-hook-spike/`，再 `go install ./cmd/bonsai`，
  然后在仓库根目录 `bonsai update` 写入真正的注册。会话的 hook runner 在会话构造时建立，所以
  已经开着的会话不会运行它：请用户新开一个会话，在那里看到信任请求并信任（声明变了）。本仓库的
  `.bonsai/assets.json` 在 `.gitignore` 里，清单与配置要么都进 git 要么都不进——生成的
  `.zcode/config.json` 也先不提交，要不要加进 `.gitignore` 由用户定。之后按 PRD 验收 15 做一次：
  绑定任务、触发 compact、确认那一行。

- 验收 15 的结果（2026-12-21，通过）：`.zcode/config.json` 由用户定下加进 `.gitignore`（提交
  `0ec7ec1`）。会话 `sess_a0c003ae-…` 在 01:48 构造，hook 在启动时输出的是未绑定的那一行，01:50
  `bonsai task bind 12-20-session-start-hook` 才写下记录。09:47:27 compact 开始，ZCode 日志
  `~/.zcode/cli/log/zcode-2026-12-21.jsonl` 在 09:48:39 记下一次
  `hook.session_start_context.resolved`，`phase: compact`、`result: included`；会话 id 没有变，
  记录文件还在。compact 之后的第一轮，agent 的上下文里带着 hook 注入的
  `[bonsai] session task: 12-20-session-start-hook (finishing) → bonsai-finish`，与在仓库根目录
  手跑 `bonsai hook session-start` 的输出逐字相同。agent 据此说出任务和阶段，用户那一轮没有运行
  命令。这个会话的 hook 事件一共两次：启动、compact。时间是本机时间，日志时间戳是 UTC。

## Verification

每行末尾或下一行的注释是预期。在仓库根目录开始；每行在 zsh 与 sh 下都能跑。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets; git status --porcelain internal/assets/tree internal/assets/harness.md | /usr/bin/grep -v 'bonsai-start'   # 无输出
B=/tmp/bonsai-verify; go build -o "$B" ./cmd/bonsai
N=/tmp/bonsai-noid; printf '#!/bin/sh\nexec env -u ZCODE_SESSION_ID -u CLAUDE_SESSION_ID -u CLAUDE_CODE_SESSION_ID -u CLAUDECODE %s "$@"\n' "$B" > "$N"; chmod +x "$N"   # $N：清掉会话变量后跑待测二进制
R=$(pwd); T="$(mktemp -d)"; cd "$T"; git init -q
"$N" init --platform zcode > init.out; echo "exit=$?"; /usr/bin/grep -c trust init.out   # exit=0；1
IN='{"session_id":"sess_a","hook_event_name":"SessionStart"}'
printf '%s' "$IN" | "$N" hook session-start > hook.out; echo "exit=$?"; wc -c < hook.out   # exit=0；0（没有任务）
"$N" task new demo Demo > /dev/null
printf '%s' "$IN" | "$N" hook session-start > hook.out; echo "exit=$?"; /usr/bin/grep -c 'no session task.*demo (planning)' hook.out   # exit=0；1
"$N" task new demo2 Demo2 > /dev/null
printf '%s' "$IN" | "$N" hook session-start > hook.out; echo "exit=$?"; /usr/bin/grep -c '2 unfinished' hook.out; /usr/bin/grep -c demo hook.out   # exit=0；1；0
"$N" task bind demo; echo "exit=$?"   # 报 no session id；exit 非 0
ZCODE_SESSION_ID=sess_a "$B" task bind demo; echo "exit=$?"   # <demo 目录名> -> session sess_a；exit=0
/usr/bin/grep -c '"task": "' .bonsai/.runtime/sessions/zcode-sess_a.json; [ "$(cat .bonsai/.runtime/.gitignore)" = '*' ]; echo "gitignore=$?"; [ -z "$(git status --porcelain | /usr/bin/grep '.bonsai/.runtime')" ]; echo "untracked=$?"   # 1；gitignore=0；untracked=0
printf '%s' "$IN" | ZCODE_SESSION_ID=sess_a "$B" hook session-start > hook.out; echo "exit=$?"; /usr/bin/grep -c 'session task: .* (planning) → bonsai-plan' hook.out   # exit=0；1
printf '%s' "$IN" | CLAUDECODE=1 CLAUDE_CODE_SESSION_ID=sess_c ZCODE_SESSION_ID=sess_a "$B" hook session-start > hook.out; echo "exit=$?"; /usr/bin/grep -c 'session task: .*demo' hook.out   # exit=0；1（stdin 的 id 优先）
printf '%s' '{"session_id":"../x"}' | "$N" hook session-start > hook.out; echo "exit=$?"; wc -c < hook.out   # exit=0；0
printf '%s' '{"session_id":"../x"}' | ZCODE_SESSION_ID=sess_a "$B" hook session-start > hook.out; echo "exit=$?"; /usr/bin/grep -c 'session task:' hook.out   # exit=0；1（不合规的 stdin id 作废，用环境里的）
"$N" task bind --session ../x demo; echo "exit=$?"   # 报 id 不合规；exit 非 0
"$N" task bind demo --session sess_a; echo "exit=$?"   # 用法错误（选项在任务名后面）；exit 非 0
shasum .zcode/config.json > before.sha; "$N" update > update.out; echo "exit=$?"; shasum -c before.sha > /dev/null; echo "same=$?"   # exit=0；same=0
/usr/bin/grep -c conflict update.out; /usr/bin/grep -c trust update.out   # 0；0
/usr/bin/grep -c 'bonsai hook session-start' .zcode/config.json; /usr/bin/grep -c '"enabled": true' .zcode/config.json; /usr/bin/grep -c '"hooks"' .bonsai/assets.json   # 1；1；1
D="$(ls -d .bonsai/tasks/*-demo)"; printf '%s\n' '# PRD' '{"ref": "README.md"}' > "$D/prd.md"; printf '%s\n' '# Implement' > "$D/implement.md"; touch README.md; git add -A; git -c user.name=t -c user.email=t@example.com commit -qm init   # 让 demo 过 planning gate
"$N" task advance demo > /dev/null; "$N" task advance demo > /dev/null; "$N" task advance demo > /dev/null; "$N" task advance demo; echo "exit=$?"; ls .bonsai/.runtime/sessions/   # -> finished；exit=0；没有输出（记录已删）
printf '%s' '{"hooks":{"enabled":true,"events":{}}}' > .zcode/config.json
"$N" update > update.out; echo "exit=$?"; tail -n 1 update.out; [ "$(cat .zcode/config.json)" = '{"hooks":{"enabled":true,"events":{}}}' ]; echo "kept=$?"   # exit=1；1 conflict (use --force to overwrite): .zcode/config.json；kept=0
"$N" update --force > /dev/null; echo "exit=$?"; /usr/bin/grep -c 'bonsai hook session-start' .zcode/config.json   # exit=0；1
printf '%s' '{"hooks":[]}' > .zcode/config.json; "$N" update > update.out 2>&1; echo "exit=$?"; /usr/bin/grep -c 'zcode/config.json' update.out; [ "$(cat .zcode/config.json)" = '{"hooks":[]}' ]; echo "kept=$?"   # exit 非 0；1；kept=0
printf '%s' 'not json' > .zcode/config.json; "$N" update > /dev/null 2>&1; echo "exit=$?"   # exit 非 0
: > .zcode/config.json; "$N" update --force > /dev/null; echo "exit=$?"; /usr/bin/grep -c 'bonsai hook session-start' .zcode/config.json   # exit=0；1
printf '%s' '{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]},"mcp":{"servers":{"x":1.0}}}}' > .zcode/config.json
"$N" update --force > force.out; echo "exit=$?"; /usr/bin/grep -c 'hooks.enabled is false' force.out   # exit=0；1
/usr/bin/grep -c '"enabled": false' .zcode/config.json; /usr/bin/grep -c 'echo mine' .zcode/config.json; /usr/bin/grep -c '"x": 1.0' .zcode/config.json; /usr/bin/grep -c 'bonsai hook session-start' .zcode/config.json; /usr/bin/grep -c '"hooks"' .bonsai/assets.json   # 1；1；1；1；1
"$N" update --platform claude > /dev/null; echo "exit=$?"; /usr/bin/grep -c 'bonsai hook session-start' .zcode/config.json; /usr/bin/grep -c 'echo mine' .zcode/config.json; test -e .claude/settings.json; echo "settings=$?"; /usr/bin/grep -c '"hooks"' .bonsai/assets.json   # exit=0；0；1；settings=1；0
cd "$R"; T2="$(mktemp -d)"; cd "$T2"; "$N" init --platform claude > /dev/null; echo "exit=$?"; test -e .zcode/config.json; echo "config=$?"; test -e .claude/settings.json; echo "settings=$?"   # exit=0；config=1；settings=1
cd "$R"
git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive   # 无输出
git status --porcelain | /usr/bin/grep -c '.bonsai/.runtime'   # 0
```

## Rollback

- 未提交时：`git checkout -- cmd internal README.md .agents/skills/bonsai-start/SKILL.md internal/assets/tree`，
  再删掉未跟踪的 `internal/task/session.go`、`internal/task/session_test.go`、
  `internal/assets/hooks.go`、`internal/assets/hooks_test.go` 与 `cmd/bonsai` 下新增的测试文件。
- 已提交后：`git revert <commit>`。清单里多出的 `hooks` 字段旧二进制会忽略；`.zcode/config.json`
  里注册的条目旧二进制不认识，回退时手工删掉 `hooks.events.SessionStart` 里本工具的那一个组。
- dogfood 装上的二进制：回退后再 `go install ./cmd/bonsai` 一次。
