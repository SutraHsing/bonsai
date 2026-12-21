# Implement — Claude Code Hooks 适配

按顺序逐项完成；每项的完成判据成立才算完成。目标文本写在条目里，逐字采用；其余行为以
design.md 与 prd.md 为准。任务分支从 `main` 分出，验证里的基线就用 `main`。

1. **从指定目录找项目根**：`internal/task/store.go` 加 `FindRootFrom(dir string) (string, error)`，
   先把 `dir` 转成绝对路径，再向上找最近的含 `.bonsai/` 目录的祖先；`FindRoot()` 改为取
   `os.Getwd()` 后调它。测试放 `internal/task/store_test.go`（新文件）。
   {"ref": "internal/task/store.go#FindRoot", "reason": "现有从 cwd 向上找的实现"}
   判据：`go test ./internal/task -run FindRoot -v` 全部 PASS，覆盖：项目根直接命中；子目录
   命中根；相对路径起点；不在项目里报错且错误不依赖 cwd；`FindRoot` 行为不变。

2. **hook 注册按平台参数化**：`internal/assets/hooks.go` 按 design 第 2 节抽出 `hookSpec`
   （`hookSpecs`、`hookSpecFor`），`RegisterHook`、`HookRegistered`、`UnregisterHook` 加
   `Platform` 参数；`readHookConfig`、`groups`、`hasHook`、`add`、`remove`、`write` 都用 spec。
   ZCode 的文件形状、字段、两条 `hooks.enabled` 提示、`process` 型识别、报错文案逐字不变。
   Claude Code 的布局：`.claude/settings.json`、父路径 `hooks`、新分组带
   `"matcher": "startup|resume|compact"`、只认 `command` 型条目、`disableAllHooks` 为 `true` 时
   提示且不写不改。空文件注册后 `.claude/settings.json` 逐字节为：
   ```json
   {
     "hooks": {
       "SessionStart": [
         {
           "hooks": [
             {
               "command": "bonsai hook session-start",
               "timeout": 10,
               "type": "command"
             }
           ],
           "matcher": "startup|resume|compact"
         }
       ]
     }
   }
   ```
   提示逐字：`disableAllHooks is true in .claude/settings.json; the SessionStart hook stays off until you set it to false`
   {"ref": "internal/assets/hooks.go", "reason": "现有实现与测试契约"}
   {"ref": "internal/assets/hooks_test.go", "reason": "现有 ZCode 测试改传 PlatformZCode，并为 Claude 补对应测试"}
   判据：`go test ./internal/assets -run Hook -v` 全部 PASS，且已有 ZCode 断言逐条保留（现有
   调用都改传 `PlatformZCode`）；新增覆盖 Claude Code：文件不存在时创建且内容逐字节如上的
   期望；空文件与全空白当作 `{}`；已有其它顶层键、其它事件、`SessionStart` 里别的分组保留，
   数字写法（`1.0`、`1e3`、超 float64）、`<`/`>`/`&` 不被改写，新分组追加在数组末尾；本工具
   条目已存在（带额外字段或不同 matcher）时文件逐字节不变、返回未添加；本工具只认 `command`
   形式——Claude 配置里只有 ZCode 的 `process` 形式条目时 `HookRegistered` 为假、注册会追加
   命令条目；`disableAllHooks` 为 `true` 时保持并在每次注册通过（含条目已存在、未添加的
   那次）都返回提示、为 `false` 或缺省无提示；摘除只删本工具条目、空组连删、别组保留、
   无条目时不写；`disableAllHooks` 非布尔或其它键的值不动；不是合法 JSON、根不是对象时
   报错指明 `.claude/settings.json`，`hooks` 非对象时报 `hooks must be an object`，
   `hooks.SessionStart` 非数组时报 `hooks.SessionStart must be an array`，且都不写。

3. **init 与 update 接线**：`Init` 按 design 第 3 节先读取并校验所有选中平台（`claude`、
   `zcode`）的配置，再写资产，再逐个注册；清单 `hooks` 与 `res.HooksAdded` 都按规范顺序记下
   选中的带 spec 平台。`Update` 按同一节的表对每个 `hooked || recorded` 的平台读取（全部在
   写任何文件之前）、摘除、报冲突或注册，`res.HooksAdded` 只收本次添加的平台，`res.HookNotes`
   按平台顺序收集。ZCode 现有行为不变。
   {"ref": "internal/assets/init.go#Init", "reason": "先读校验后写的现有顺序"}
   {"ref": "internal/assets/update.go#Update", "reason": "现有单平台 hook 分支改成按平台循环"}
   {"ref": "internal/assets/init_test.go", "reason": "现有 init 测试"}
   {"ref": "internal/assets/update_test.go", "reason": "现有 update 测试"}
   **须按新行为改写的现有测试**（代码引用与断言逐条核对过）：
   - `hooks_test.go` 的 `TestInitRegistersHook`：`"without zcode the config is neither read nor
     written"` 原来用 `PlatformClaude` 断言没有 hook；改用一个没有 spec 的平台（如
     `PlatformCodex`）保留“没选中的配置不读不写”，并另加 claude 的子测试断言
     `.claude/settings.json` 写入、清单 `hooks` 为 `["claude"]`、`.zcode/config.json` 不碰。
   - `TestUpdateHookDeselectZCode` 的两个子测试：都仍选中 claude，更新后清单的 `hooks`
     应为 `["claude"]`（不再是"没有 hooks 键"），`.claude/settings.json` 里的 `claude`
     条目保持；其余摘除/不读写的断言保留。
   - `update_test.go` 的 `TestUpdateForeignUntouched` 与 `TestUpdateCleanSync`：基线没有
     `platforms` 时默认是 claude，update 会注册 claude hook 并新建 `.claude/settings.json`，
     快照对比因此失败。在两次 `snapshotTree` 之前先 `RegisterHook(dir, PlatformClaude)`（或写好
     同样的配置），update 只是收编、不再新建文件，快照与"没有变化"断言成立；其余用
     `writeBaseline`/`installTestSet` 的测试不拍快照，按现状通过（可顺手确认它们不因临时目录里
     多出 `.claude/settings.json` 而误判）。
   判据：`go test ./internal/assets -count=1` 全部 PASS；新增或扩展测试覆盖：`Init` 选 `claude`
   写 `.claude/settings.json`、清单 `hooks` 含 `claude`、不创建 `.zcode/config.json`；
   `claude,zcode` 两份都写、清单 `hooks` 为 `["claude","zcode"]`、配置文件里原有的键与分组
   保留、`HookNotes` 按 claude 在 zcode 前收集（两边各有提示时验证顺序）；`codex` 不创建任何
   hook 配置；`claude` 配置不合法时 `Init` 报错且没有写任何资产或清单；`Update` 的幂等、
   收编、升级添加（选 `claude`、旧清单无 `hooks`、文件里无条目 → 追加条目、`HooksAdded`
   为 `[claude]`、清单记下）、冲突（路径 `.claude/settings.json`）、`--force` 加回、取消
   `claude` 摘除并从清单去掉、旧清单缺 `hooks` 字段仍正常；`claude` 配置不合法时 `Update`
   报错且整棵树不变（含 `claude,zcode` 都选时 claude 不合法而 `.zcode/config.json` 也保持
   逐字节不变）；已有 ZCode 相关测试按上面的改写后逐条通过。

4. **CLI：信任提示与 hook 取根**：`cmd/bonsai/main.go`：
   {"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 输出位置"}
   {"ref": "cmd/bonsai/main.go#runUpdate", "reason": "update 输出位置，冲突汇总前"}
   {"ref": "cmd/bonsai/main.go#runSessionStartHook", "reason": "hook 取根的位置"}
   {"ref": "cmd/bonsai/hook_test.go", "reason": "现有 hook/CLI 测试；noSession 也要清 CLAUDE_PROJECT_DIR"}
   - 常量 `hookTrustLine` 换成按平台取值的函数，返回逐字：
     - Claude Code：`Claude Code holds the hook until you accept this workspace's trust prompt; review it with /hooks`
     - ZCode：`ZCode will ask you to trust this workspace's hook at the next session start`（原文）
     `runInitWith` 与 `runUpdate` 都遍历 `res.HooksAdded` 打印对应提示；位置不变（`HookNotes`
     之后，`Restart the session` 或冲突汇总之前）。`cmd/bonsai/hook_test.go` 里现有七处
     `hookTrustLine` 字符串引用改按平台调用（ZCode 断言用 `hookTrustLine(assets.PlatformZCode)`
     或新常量）。`main.go` 原来用 `slices.Contains(res.HooksAdded, ...)` 的两个判断被循环替换后
     `slices` 不再使用，删掉该 import。
   - `runSessionStartHook` 先读 `CLAUDE_PROJECT_DIR`：非空就 `task.FindRootFrom` 向上找，找到就
     用；没设、不存在或找不到就退回 `task.FindRoot()`（找不到则照旧静默退出 0）。只有这里读
     这个变量。
   - 测试辅助 `sessionVars` 加上 `CLAUDE_PROJECT_DIR`，且 `noSession` 注释同步更新。
   判据：`go test ./cmd/bonsai -run 'Hook|Bind|Trust|Init|Update' -v` 全部 PASS，覆盖：
   - `init --platform claude` 输出 Claude 信任提示、不含 ZCode 提示；`init --platform zcode`
     只输出 ZCode 提示；`claude,zcode` 两行都有且 Claude 在前；`codex` 两行都没有。
     （现有用 `--platform claude,codex` 断言无信任提示的测试必须按新行为改写，另加只选
     codex 的无提示断言。）
   - `update` 只有本次添加条目时才输出对应平台的信任提示；干净 update 与冲突 update 不输出；
     `--force` 加回时输出。
   - 在临时项目 A 建任务并 `bind --session sess_a`，另建目录 B 且 `B/.bonsai/tasks/archive`
     存在但无任务：在 B 里运行 hook，
     - `CLAUDE_PROJECT_DIR=A`、stdin `{"session_id":"sess_a","hook_event_name":"SessionStart","source":"compact"}`：
       输出含 `session task: .*demo (planning) → bonsai-plan` 的 JSON，退出 0；
     - `CLAUDE_PROJECT_DIR=A` 的某个子目录：同样输出；
     - `CLAUDE_PROJECT_DIR` 清空或指向不存在的目录：stdout 为空、退出 0；
     - 在 A（有绑定）里运行 hook，`CLAUDE_PROJECT_DIR` 指向不存在的目录或清空：仍输出
       `session task` 那一行（证明退回 cwd 的路径是活的，不是直接静默）；
     - 在 B 里带 `CLAUDE_PROJECT_DIR=A` 运行 `bonsai task new x X`：任务建在 B 的 `.bonsai/`
       下、A 没有新任务（其它命令不读这个变量）；
     - 现有 ZCode 来源顺序、静默、内部错误、用法错误测试全部保持通过。

5. **README 与 `.gitignore`**：
   {"ref": "README.md", "reason": "Install 一节的 hook 说明"}
   {"ref": ".gitignore", "reason": "Dogfood runtime artifacts 区"}
   - README 的 Install 一节把只讲 ZCode 的 hook 段落改写为同时讲两种平台，按 80 列折行，
     内容必须包含：`.claude/settings.json` / `.zcode/config.json`；触发点是 session start、
     resume、compact；Claude Code 需要接受 workspace trust、可用 `/hooks` 查看、关闭办法是
     删掉条目或设 `"disableAllHooks": true`；ZCode 的信任与 `"enabled": false` 关闭办法原样保留；
     并说明项目的 `.claude/settings.json` 与 `.bonsai/assets.json` 一起提交（本仓库自己的
     dogfood 产物忽略）。`Commit` 段可加一句 `.claude/settings.json` 同样提交。
   - `.gitignore` 的 `# Dogfood runtime artifacts` 区加一行 `.claude/settings.json`。
   判据：`grep -n "claude/settings.json" README.md`、`grep -n "workspace trust" README.md`、
   `grep -n "/hooks" README.md`、`grep -n "disableAllHooks" README.md` 各有输出，且 ZCode 的
   `trust it once` / `"enabled": false` 仍在；`grep -n '^\.claude/settings\.json$' .gitignore` 命中。

6. **全套验证**：逐条跑完 Verification 节，全部符合预期。

## Dispatcher notes（subagent 不执行）

- Verification 是**一条**带 `set -eu` 与 `trap` 的脚本，整块作为一条命令执行，不要拆行逐条
  跑；它只在 `mktemp -d` 出来的目录里操作，不碰真实仓库的 `.bonsai/`、`.claude/`。
- `go test` 从 Claude Code / ZCode 会话里跑会继承 `CLAUDE_CODE_SESSION_ID`、`CLAUDECODE` 等：
  测试里凡断言"没有会话"或"没有锚点"的都用 `t.Setenv` 清空（`sessionVars` 已含
  `CLAUDE_PROJECT_DIR`）。
- 已知的取舍（实现时可以照做）：两个平台都选中时 `HooksAdded` 与清单 `hooks` 都按规范顺序
  `["claude","zcode"]`；`Init` 沿用现有语义把选中的带 spec 平台都计入 `HooksAdded`；
  Claude 的 `disableAllHooks` 提示只在为布尔 `true` 时出现，且每次注册通过都出现（与 ZCode
  的 `hooks.enabled is false` 提示一致）。
- dogfood（落地后）：`go install ./cmd/bonsai`，在仓库根目录跑 `bonsai update --platform claude,zcode`
  （或沿用现有平台的 update），生成被 `.gitignore` 忽略的 `.claude/settings.json`。Claude Code
  的配置改动由文件监听生效，但交互式会话要先接受这个文件夹的 workspace trust；用 `/hooks`
  可看到条目。验证点：新会话启动、resume、compact 时那一行出现，`/clear` 后不出现；把会话
  `cd` 进一个 worktree 后触发 compact 仍能说出主 checkout 里绑定的任务。

## Verification

在仓库根目录开始。前五行各自独立；中间的 `sh` 块是**一条**命令；最后的 grep 行独立。

```sh
go build ./... && go vet ./... && go test -count=1 ./...
test -z "$(gofmt -l cmd internal)"
go generate ./internal/assets && git diff --exit-code -- internal/assets/tree internal/assets/harness.md
git diff --name-only main -- AGENTS.md internal/assets/harness.md .bonsai/tasks/archive
test -z "$(git status --porcelain -- .claude/agents .claude/skills)"
```

```sh
sh -eu <<'EOF'
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
B="$T/bonsai"
go build -o "$B" ./cmd/bonsai
N="$T/noid"
printf '#!/bin/sh\nexec env -u ZCODE_SESSION_ID -u CLAUDE_SESSION_ID -u CLAUDE_CODE_SESSION_ID -u CLAUDECODE "%s" "$@"\n' "$B" > "$N"; chmod +x "$N"

P="$T/proj"; mkdir "$P"; cd "$P"
"$N" init --platform claude > init.out
grep -q '"matcher": "startup|resume|compact"' .claude/settings.json
grep -q '"command": "bonsai hook session-start"' .claude/settings.json
grep -q '"timeout": 10' .claude/settings.json
grep -q 'Claude Code holds the hook until you accept this workspace' init.out
! grep -q disableAllHooks .claude/settings.json
test ! -e .zcode/config.json
grep -A3 '"hooks":' .bonsai/assets.json | grep -q '"claude"'
cp .claude/settings.json before.json
cp .bonsai/assets.json before-assets.json
"$N" update > update.out
cmp -s before.json .claude/settings.json
cmp -s before-assets.json .bonsai/assets.json
! grep -q conflict update.out

printf '%s' '{"theme":"dark","disableAllHooks":true,"x":1.0,"hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"echo pre"}]}],"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]}]}}' > .claude/settings.json
"$N" update --force > out.txt
grep -q 'disableAllHooks is true in .claude/settings.json' out.txt
grep -q '"disableAllHooks": true' .claude/settings.json
grep -q 'echo mine' .claude/settings.json
grep -q 'echo pre' .claude/settings.json
grep -q '"x": 1.0' .claude/settings.json
grep -q 'bonsai hook session-start' .claude/settings.json
"$N" update > clean-note.out
grep -q 'disableAllHooks is true in .claude/settings.json' clean-note.out
printf '%s' '{"hooks":{"SessionStart":[]}}' > .claude/settings.json
if "$N" update > conflict.out 2>&1; then echo 'expected conflict exit'; exit 1; fi
grep -q '.claude/settings.json' conflict.out
grep -q 'conflict' conflict.out
test "$(cat .claude/settings.json)" = '{"hooks":{"SessionStart":[]}}'
"$N" update --force > /dev/null
grep -q 'bonsai hook session-start' .claude/settings.json
"$N" update --platform zcode > /dev/null
! grep -q 'bonsai hook session-start' .claude/settings.json
printf '%s' '{"hooks":[]}' > .claude/settings.json
cp .claude/settings.json bad.json
if "$N" update --platform claude > err.out 2>&1; then echo 'expected parse error'; exit 1; fi
grep -q '.claude/settings.json' err.out
cmp -s bad.json .claude/settings.json

E="$T/empty"; mkdir -p "$E/.claude"; cd "$E"; : > .claude/settings.json
"$N" init --platform claude > /dev/null
grep -q 'bonsai hook session-start' .claude/settings.json
grep -q '"matcher": "startup|resume|compact"' .claude/settings.json

C="$T/both"; mkdir "$C"; cd "$C"
"$N" init --platform claude,zcode > init.out
grep -q 'Claude Code holds' init.out
grep -q 'ZCode will ask' init.out
grep -q 'bonsai hook session-start' .claude/settings.json
grep -q 'bonsai hook session-start' .zcode/config.json
K="$T/codex"; mkdir "$K"; cd "$K"
"$N" init --platform codex > /dev/null
test ! -e .claude/settings.json
test ! -e .zcode/config.json

A="$T/main"; mkdir "$A"; cd "$A"
"$N" init --platform claude > /dev/null
"$N" task new demo Demo > /dev/null
"$N" task bind --session sess_a demo > /dev/null
IN='{"session_id":"sess_a","hook_event_name":"SessionStart","source":"compact"}'
out=$(printf '%s' "$IN" | env -u CLAUDE_PROJECT_DIR "$N" hook session-start)
printf '%s' "$out" | grep -q 'session task: .*demo (planning) → bonsai-plan'
out=$(printf '%s' "$IN" | env CLAUDE_PROJECT_DIR="$T/missing" "$N" hook session-start)
printf '%s' "$out" | grep -q 'session task: .*demo'
W="$T/wt"; mkdir -p "$W/.bonsai/tasks/archive"; cd "$W"
out=$(printf '%s' "$IN" | env CLAUDE_PROJECT_DIR="$A" "$N" hook session-start)
printf '%s' "$out" | grep -q 'session task: .*demo (planning) → bonsai-plan'
mkdir -p "$A/sub/dir"
out=$(printf '%s' "$IN" | env CLAUDE_PROJECT_DIR="$A/sub/dir" "$N" hook session-start)
printf '%s' "$out" | grep -q 'session task: .*demo'
out=$(printf '%s' "$IN" | env -u CLAUDE_PROJECT_DIR "$N" hook session-start)
test -z "$out"
out=$(printf '%s' "$IN" | env CLAUDE_PROJECT_DIR="$T/missing" "$N" hook session-start)
test -z "$out"
env CLAUDE_PROJECT_DIR="$A" "$N" task new zzx Zzx > /dev/null
ls -d "$W"/.bonsai/tasks/*-zzx > /dev/null
if ls -d "$A"/.bonsai/tasks/*-zzx > /dev/null 2>&1; then echo 'CLAUDE_PROJECT_DIR leaked into task new'; exit 1; fi
echo VERIFY_OK
EOF
```

```sh
grep -n 'claude/settings.json' README.md >/dev/null && grep -n 'workspace trust' README.md >/dev/null && grep -n '/hooks' README.md >/dev/null && grep -n 'disableAllHooks' README.md >/dev/null && grep -n 'trust it once' README.md >/dev/null && grep -n '"enabled": false' README.md >/dev/null && grep -n '^\.claude/settings\.json$' .gitignore >/dev/null && echo README_GITIGNORE_OK
```

注：`"$N"` 已清掉会话变量，`CLAUDE_PROJECT_DIR` 用显式 `env` 设置或清除；整块脚本以
`VERIFY_OK` 与各断言为准。

## Rollback

- 未提交时：`git checkout -- cmd internal README.md .gitignore`，再删掉未跟踪的
  `internal/task/store_test.go`（若新建了文件）与仓库根生成的 `.claude/settings.json`
  （它只在 `.gitignore` 里，不是资产）。
- 已提交后：`git revert <commit>`。旧二进制不读 `.claude/settings.json` 里的 hook 条目，
  回退后手工删掉该文件里 `hooks.SessionStart` 中 command 为 `bonsai hook session-start`
  的分组（整组空了连组删）；若文件里只有这个分组就删掉整个文件，里面还有别的键或分组就
  只删本工具的分组。
- dogfood 也改写了被忽略的 `.zcode/config.json` 时（ZCode 条目与旧版逐字节相同，正常不会变）：
  如与原来的探针/注册有差异，按需还原该文件；回退后重新 `go install ./cmd/bonsai` 一次。
