# Implement — 任务基线：进入 coding 时记下 base 与分支

按顺序逐项完成；每项的完成判据成立才算完成。文字改动以 design.md「目标措辞」为准，逐字
采用，缩进照抄。不提交，不运行 `bonsai task advance`：git 归 dispatcher，任务目录只读。

1. **schema 与写入格式**：`Task` 在 `Title` 之后、`FinishedAt` 之前加 `Base`、`Branch`
   （`json:"base,omitempty"`、`json:"branch,omitempty"`），各带一行注释；`Store.Save` 改为
   两个空格缩进、末尾换行；`Store` 注释里的格式说明同步；`TestNew` 的断言换成展开后的
   完整内容。
   {"ref": "internal/task/task.go#Task", "reason": "schema"}
   {"ref": "internal/task/store.go#Store.Save", "reason": "唯一写入口"}
   判据：`grep -nE 'json:"(base|branch),omitempty"' internal/task/task.go` 输出 2 行；
   `go test ./internal/task -count=1 -run TestNew -v` 通过；`grep -rn "compact" internal/task`
   无输出。

2. **进入 coding 时记录 base 与 branch**：`internal/task` 里新增一个文件，放读 git 的函数：
   在项目根目录执行 git，返回完整提交 SHA 与当前分支名，detached HEAD 时分支名为空；
   命令环境带 `LC_ALL=C`。`Store.Advance` 在 planning → coding 过了文件 gate 之后、写文件
   之前调用它，失败时返回
   `task <目录名>: planning -> coding gate failed: cannot resolve HEAD: <原因>`。其余流转不动。
   {"ref": "internal/task/advance.go#Store.Advance", "reason": "文件 gate 之后、Save 之前是调用位置"}
   判据：`go build ./... && go vet ./...` 通过；detached 的约定与 `LC_ALL=C` 在代码注释里
   各有一句说明（通读核对）。

3. **测试**：现有用例里过 planning gate 的两处（`TestAdvanceLifecycle` 的 planning to
   coding、`TestPlanningGate` 的 gates satisfied）改在带一次提交的临时 git 仓库里跑。新增
   `TestAdvanceRecordsBase`：
   - 进入 coding：`base` 等于 `git rev-parse HEAD`，`branch` 等于当前分支名，写盘内容一致；
   - coding 之后的三次流转不改写这两个字段；
   - detached HEAD：`branch` 为空，`base` 照记；
   - 不在 git 仓库、仓库没有提交、PATH 上没有 git，各一例：报错含 `cannot resolve HEAD`，
     `task.json` 逐字节不变。
   临时仓库的提交带 `-c user.name=t -c user.email=t@example.com -c commit.gpgsign=false`，
   不动全局配置；没有 git 的机器上这些测试 `t.Skip`。
   {"ref": "internal/task/task_test.go#newTestStore", "reason": "现有夹具：临时根目录，不是 git 仓库"}
   判据：`go test ./internal/task -count=1 -v` 全部 PASS 或 SKIP；`TestAdvanceRecordsBase`
   下至少 6 个子测试。

4. **advance 与 status 的输出**：`runAdvance` 在任务有 `base` 时于状态行之后打印
   `base: <sha> on <branch>`，detached 时打印 `base: <sha> (detached HEAD)`；`runStatus`
   在有值时各打印一行 `Base: <sha>`、`Branch: <分支名>`；`taskUsage` 里 `status` 的说明
   换成目标措辞。
   {"ref": "cmd/bonsai/main.go#runAdvance", "reason": "advance 的输出"}
   {"ref": "cmd/bonsai/main.go#runStatus", "reason": "status 的输出"}
   判据：`grep -c "base: " cmd/bonsai/main.go`、`grep -c "detached HEAD" cmd/bonsai/main.go`、
   `grep -c "Base: " cmd/bonsai/main.go`、`grep -c "Branch: " cmd/bonsai/main.go` 均至少为 1；
   `grep -n "status and title" cmd/bonsai/main.go` 无输出。

5. **reviewer 的审查对象**：`.claude/agents/bonsai-reviewer.md` 的 description 换成目标措辞；
   `Run \`git status\` and \`git diff\` yourself` 那一条换成目标措辞的两条；其余不动。
   {"ref": ".claude/agents/bonsai-reviewer.md", "reason": "description 与 Rules 的第二条"}
   判据：`grep -c "git diff <base>" .claude/agents/bonsai-reviewer.md` 至少为 1；
   `grep -c "working-tree" .claude/agents/bonsai-reviewer.md` 输出 0。

6. **bonsai-review 第 2 步**：只换第 2 步，其余不动。
   {"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 2 步"}
   判据：`grep -c "base commit" .agents/skills/bonsai-review/SKILL.md` 至少为 1；
   `grep -c "working-tree" .agents/skills/bonsai-review/SKILL.md` 输出 0。

7. **bonsai-plan 的分支检查**：第 6 步换成目标措辞的第 6 步，其后加目标措辞的第 7 步；
   第 1–5 步不动。
   {"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 6 步"}
   判据：`grep -n "branch convention" .agents/skills/bonsai-plan/SKILL.md` 命中第 6 步；
   `grep -n "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md` 命中第 7 步，行号
   大于前一条；`grep -n "records the base commit and branch" .agents/skills/bonsai-plan/SKILL.md`
   有输出；`grep -n "feat/" .agents/skills/bonsai-plan/SKILL.md` 无输出。

8. **AGENTS.md 项目约定加一行**：Conventions 末尾加目标措辞的一行；harness block 不动。
   {"ref": "AGENTS.md", "reason": "Conventions 列表"}
   判据：`git diff 0d6ba26 -- AGENTS.md` 只有 marker 之前新增的一行。

9. **重新生成嵌入副本**：`go generate ./internal/assets`。
    {"ref": "internal/assets/assets.go", "reason": "go generate 约定"}
    判据：
    `go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestSkillsWriteTaskJSONViaCLI"`
    通过。

10. **守卫测试**：新文件 `internal/assets/base_test.go`，按 design「守卫测试」实现
    `baseContract` 与 `TestTaskBaseContract`，六个子测试。
    {"ref": "internal/assets/skills_test.go#taskJSONWriters", "reason": "现有守卫的写法"}
    判据：`go test ./internal/assets -run TestTaskBaseContract -v` 六个子测试 PASS；
    `gofmt -l internal/assets/base_test.go` 为空。

11. **全套验证**：逐条跑完 Verification 节，全部符合注明的预期。

## Dispatcher notes（subagent 不执行）

- 本任务的改动在任务分支上：dispatcher 在进入 coding 前从 `0d6ba26` 开出，分支名由开发者定。
- 本任务的 `task.json` 由已安装的旧 CLI 写（`bonsai dev`，构建自 `8417b64`）：没有 `base`、
  `branch`，仍是单行。审查时 dispatch 指明基线 `0d6ba26`。
- 实跑验证用的二进制以 `go build -o` 构建到临时路径，不替换 PATH 上的 `bonsai`。
- coder 与 reviewer 不运行 bonsai 命令、不提交。
- 编码期间的更正（用户裁决 2026-12-20）：README 不动，行为改动较小，README 不必逐项记。
  原条目 9（README 补一段）与 prd、design 里对应的行一并删除，其后的条目顺延；已加的
  段落由 coder 撤掉。

## Verification

每行末尾的注释是预期。实跑部分（`bin=` 起）用临时目录和临时构建的二进制，不动本仓库；
变量不跨 shell，这部分一次性贴进同一个 shell 运行。

```sh
go build ./... && go vet ./... && go test -count=1 ./... && test -z "$(gofmt -l cmd internal)"   # 全部通过
go generate ./internal/assets
a="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
go generate ./internal/assets
b="$(find internal/assets/tree internal/assets/harness.md -type f | sort | xargs shasum | shasum)"
test "$a" = "$b" && echo idempotent   # 输出 idempotent
grep -nE 'json:"(base|branch),omitempty"' internal/task/task.go   # 2 行
grep -rn "compact" internal/task   # 无输出
go test ./internal/task -count=1 -v   # 全部 PASS，或没有 git 的机器上 SKIP
grep -rn "working-tree diff" .agents/skills/bonsai-start .agents/skills/bonsai-plan .agents/skills/bonsai-code .agents/skills/bonsai-review .agents/skills/bonsai-finish .claude/agents   # 无输出
grep -c "git diff <base>" .claude/agents/bonsai-reviewer.md   # 至少 1
grep -n "branch convention" .agents/skills/bonsai-plan/SKILL.md   # 命中第 6 步
grep -n "bonsai task advance" .agents/skills/bonsai-plan/SKILL.md   # 命中第 7 步，行号大于上一条
grep -n "feat/" .agents/skills/bonsai-plan/SKILL.md   # 无输出
go test ./internal/assets -run TestTaskBaseContract -v   # 六个子测试 PASS
go test ./internal/assets -run "TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded|TestHarnessBlockMatchesAGENTSmd|TestSkillsWriteTaskJSONViaCLI"   # ok
git diff 0d6ba26 -- AGENTS.md   # 仅 marker 之前新增一行：- Tasks branch from `main`.
git diff --name-only 0d6ba26 -- README.md   # 无输出
git diff --name-only 0d6ba26 -- .bonsai/tasks/archive   # 无输出
bin="$(mktemp -d)/bonsai" && go build -o "$bin" ./cmd/bonsai   # 无输出
d="$(mktemp -d)" && git -C "$d" init -q && git -C "$d" checkout -q -b trunk && echo x > "$d/anchor.txt" && git -C "$d" add -A && git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -q -m init   # 无输出
( cd "$d" && "$bin" init >/dev/null && t="$("$bin" task new demo "Demo task")" && printf '# PRD\n{"ref": "anchor.txt"}\n' > "$t/prd.md" && printf '# Implement\n{"ref": "anchor.txt"}\n' > "$t/implement.md" && "$bin" task advance demo && cat "$t/task.json" )   # -> coding；第二行 base: <sha> on trunk；随后是多行的 task.json
git -C "$d" rev-parse HEAD   # 与上一条 base 的 SHA 一致
( cd "$d" && "$bin" task status demo )   # 四行，含 Base: 与 Branch: trunk
git -C "$d" checkout -q --detach
( cd "$d" && t="$("$bin" task new loose "Detached")" && printf '# PRD\n{"ref": "anchor.txt"}\n' > "$t/prd.md" && printf '# Implement\n{"ref": "anchor.txt"}\n' > "$t/implement.md" && "$bin" task advance loose )   # 第二行 base: <sha> (detached HEAD)
e="$(mktemp -d)" && ( cd "$e" && mkdir -p .bonsai && t="$("$bin" task new nogit "No git")" && echo x > x.txt && printf '# PRD\n{"ref": "x.txt"}\n' > "$t/prd.md" && printf '# Implement\n{"ref": "x.txt"}\n' > "$t/implement.md" && "$bin" task advance nogit; echo "exit: $?" )   # planning -> coding gate failed: cannot resolve HEAD: …；exit: 1
( cd "$e" && cat .bonsai/tasks/*-nogit/task.json )   # 仍是 planning 的展开格式，没有 base
rm -rf "$d" "$e" "$(dirname "$bin")"
```

## Rollback

- 未提交时：`git checkout -- cmd internal .agents AGENTS.md internal/assets/tree internal/assets/harness.md`，
  再按 `git status --short` 删掉未跟踪的新文件（读 git 的那个文件、`internal/assets/base_test.go`）。
- 已提交后：`git revert <commit>`；分支还没合并时，直接删掉任务分支。
