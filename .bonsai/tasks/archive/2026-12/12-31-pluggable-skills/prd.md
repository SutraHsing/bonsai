Process: coder: dispatch · doc-reviewer: dispatch · code-reviewer: dispatch

# PRD — 通用原则 skill 改为由 AGENTS.md 指向

## Goal

`bonsai update` 管理的 skill 只有五个 `bonsai-*` 工作流 skill。写代码、写文档时遵循哪些原则 skill，由使用者在自己项目的 `AGENTS.md` 里写明，删一行就移除，改名字就替换。`bonsai init` 一次性写入一个默认的 `## Skills` 块和 `readable-code`，开箱即用；之后两者归使用者所有。工作流 skill 和 subagent 定义不点名任何非 `bonsai-*` 的 skill。没有写任何指针时，四个阶段照常完整运行。

## Non-goals

- 不新增配置文件、环境变量或 CLI 代码来表达指针。
- 不建 `readable-code` 的独立仓库，也不改它的安装来源；它暂时留在本仓库，只是不再分发。
- 不处理已安装项目的兼容性；目前只有本项目在使用 Bonsai。`bonsai update` 的行为不改。
- `init` 不加开关或询问；不想要默认内容就删掉。
- 默认不带 `use-modern-go`、`writing-for-agents`、`writing-for-users`。
- 之后用 `bonsai update --platform` 新增 Claude 时，不为 `readable-code` 补建 `.claude/skills` 链接。
- 不改“任务文档里决定与理由怎么写”的规则，那是之后单独的任务。
- 不改 `AGENTS.md` 里 Bonsai 区块的内容。
- 不改发布打包：`.goreleaser.yaml` 和 `npm/publish.mjs` 继续带上仓库根的第三方声明。
- 不逐个平台实测 subagent 能否调用 skill。

## Current state and facts

- 现在分发七个 skill：五个 `bonsai-*`，加上 `readable-code` 和 `writing-for-agents`。分发由 `SKILL.md` frontmatter 里的 `bonsai-distribute: true` 决定。
- 点名 `readable-code` 的地方：`bonsai-coder`、`bonsai-reviewer` 两份定义，`bonsai-code` 第 4 步的自查。测试 `process_test.go` 要求两份定义里出现这个名字。
- `bonsai-reviewer` 里和 `readable-code` 重复的内容有三处：“先试改名、改类型或挪位置”、“给范围内每条注释一个判定”、“多数任务什么都不记录”整条。前两处和工作流自己的权限规则写在同一条里。
- `bonsai-review` 第 4 步处理 reviewer 只报告未改的两类东西：目录级 `AGENTS.md` 与 `docs/` 页面上的问题，以及超出所在函数的代码改动。
- 分发的第三方内容只有 `writing-for-agents`。`THIRD_PARTY_LICENSES.md` 会同步安装到目标项目的 `.bonsai/`。
- `AGENTS.md` 的 Bonsai 区块是从标记行到文件末尾，使用者自己的内容必须写在标记行上方。
- 本仓库既是规范来源又装着自己的资产。两个 skill 退出分发后直接运行 `bonsai update`，会把它们在 `assets.json` 里的四个文件条目当作退役资产处理，并删掉 `.claude/skills` 下对应的两个链接。

```ref
{"ref": "internal/assets/assets.go#DistributeTag", "reason": "分发集合由它决定"}
{"ref": "internal/assets/assets.go#SyncedFiles", "reason": "第三方声明随这里安装到目标项目"}
{"ref": "internal/assets/process_test.go#processContract", "reason": "要求定义点名 readable-code 的规则在这里"}
{"ref": "internal/assets/init_test.go", "reason": "wantSkills 列出分发集合"}
{"ref": "internal/assets/update_test.go", "reason": "有用例依赖第三方声明随资产安装"}
{"ref": "internal/assets/update.go#updateLinks", "reason": "退役 skill 的链接在这里删除"}
{"ref": ".claude/agents/bonsai-coder.md"}
{"ref": ".claude/agents/bonsai-reviewer.md"}
{"ref": ".agents/skills/bonsai-code/SKILL.md"}
{"ref": ".agents/skills/bonsai-review/SKILL.md", "reason": "第 4 步按 reviewer 的返回处理"}
{"ref": ".agents/skills/bonsai-plan/SKILL.md", "reason": "第 2 步的访谈方式"}
{"ref": ".agents/skills/readable-code/SKILL.md", "reason": "被移出的规则由它独自持有"}
{"ref": "THIRD_PARTY_LICENSES.md"}
{"ref": "docs/design-decisions.md"}
{"ref": "README.md"}
```

## Decisions and reasons

1. **指针写在 `AGENTS.md`，工作流 skill 和 subagent 定义不提指针。** 主会话和三个 subagent 本来就读 `AGENTS.md`，项目的验证命令和分支约定也是这样提供的。放弃：`.bonsai/config.json`，要新增格式和解析；在访谈、编码、评审三处各写一句“使用指定的 skill”，多几处要维护的指针说明。代价是 subagent 是否调用 skill 全靠 `AGENTS.md` 那一行。
2. **唯一的例外是访谈。** `bonsai-plan` 写死了“一次问一个问题”，自定义访谈 skill 会与它冲突，所以需要一句：`AGENTS.md` 指定了 interview skill 时，提问方式按它的；`prd.md` 的五个部分、暂停和批准不变。
3. **工作流里不保留代码规范的最小版本。** 一个指令只写在一处。定义里删掉对 `readable-code` 的调用和上面那三处重复；“多数任务什么都不记录”这个原则仍然有效，由 `readable-code` 持有。
4. **reviewer 保留属于工作流自身的规则，换任何规范 skill 都成立。** 注释引用的理由只能来自任务文档，文档没有回答的问题报回主会话；代码改动超出所在函数的只报告；目录级 `AGENTS.md` 只报告并给出拟写的文字；`docs/` 只报告改动是否让某句话变假。前一条连接任务文档与代码，后三条是角色权限。coder 现在没有这些规则，也不添加。
5. **reviewer 的返回项和 `bonsai-review` 第 4 步不再以“审计判定”为前提。** 返回项保留写下的注释及其理由，“audit verdicts”改为它只报告未改的东西；第 4 步仍处理上面那两类。没有配置任何规范 skill 时这些规则照样读得通。
6. **指针块按配置的样子写，按阶段分两条：访谈和代码。** 一眼能看出哪个阶段用哪个 skill；写明阶段名和 agent 名，触发比“写代码时使用”更强。本仓库的块写在 `AGENTS.md` 区块上方：

   ```markdown
   ## Skills

   - `planning` (`bonsai-plan`), interview skill: `none`
   - `coding` (self-coding or `bonsai-coder`) and `reviewing` (self-check or `bonsai-reviewer`), skills: `readable-code`, `use-modern-go`, `writing-for-agents`
   ```

   `use-modern-go` 保留，因为本项目是 Go 项目；`writing-for-users` 不列，它的 `description` 已写明改 README 时使用。plan 阶段不指向 `readable-code`：它管代码注释和项目文档，“多数改动什么都不记录”套到任务文档上会让决定记得过少。
7. **第三方声明不再安装到目标项目，发布包照旧带上。** 移出 `writing-for-agents` 后，目标项目里不再有第三方内容，声明里的“安装在某目录”会变成假话。仓库根的声明保留并改措辞：说本仓库包含这些文件，并删掉“添加了 `bonsai-distribute: true`”这一修改说明。
8. **`docs/design-decisions.md` 要改。** 增加一小段说明为什么原则 skill 由 `AGENTS.md` 指向，并修掉因本任务变假的句子。`docs/` 的每一行都先给用户逐行看。
9. **落地步骤由主会话在合入 `main` 后做。** 先 `go install ./cmd/bonsai`，再从 `.bonsai/assets.json` 删掉两个 skill 的四个文件条目，然后运行 `bonsai update`。顺序反了会用旧资产，或删掉本仓库的链接。
10. **只写 `prd.md`。** 默认块的确切文字记在决定 12。 步骤顺序不是约束（第 9 条是落地时的一步），撤销就是 revert，没有需要单独记录的契约，项目验证覆盖检查。
11. **`skills-lock.json` 里 `writing-for-agents` 的哈希改回原值。** 删掉分发标记后这个 skill 与上游一致，不改哈希会和磁盘内容对不上。
12. **`bonsai init` 写入默认块，逐字如下。** `none` 用反引号，尖括号在 Markdown 渲染时看不见；这一行删不删都不影响，`bonsai-plan` 按自带方式访谈。

    ```markdown
    ## Skills

    - `planning` (`bonsai-plan`), interview skill: `none`
    - `coding` (self-coding or `bonsai-coder`) and `reviewing` (self-check or `bonsai-reviewer`), skills: `readable-code`
    ```

13. **默认块和 `readable-code` 只写一次，不进 `assets.json`，`update` 不读不写。** 由 `update` 管理的话，使用者删掉 skill 后每次升级都报冲突。代价是已安装项目收不到它的后续改进。放弃：不安装、只在 README 推荐，达不到开箱即用。
14. **`init` 不覆盖使用者已有的内容。** 指针块写在 Bonsai 区块上方；`AGENTS.md` 在区块之外已有 `## Skills` 标题时不写入，在终端打印这几行。`.agents/skills/readable-code` 已存在时不写它的任何文件。选了 Claude 时为它建 `.claude/skills/readable-code` 链接。
15. **`readable-code` 的规范来源仍是本仓库的 `.agents/skills/readable-code`。** 嵌入方式由 coder 定，但它不能出现在 `FS()` 和 `Manifest()` 里，否则 `update` 会接管它。
16. **嵌入副本放在 `internal/assets/starter/`，由 `go generate` 生成。** 它是独立于 `tree/` 的 `embed.FS`，所以进不了 `FS()` 和 `Manifest()`。默认块是 Go 常量 `SkillsBlock`，不从本仓库的 `AGENTS.md` 同步，两者内容本来就不同。`.claude/skills/readable-code` 处已有任何东西时不替换，理由同决定 14。
17. **`AGENTS.md` 里使用者部分有未闭合的代码围栏时，`init` 照常完成，默认块写在刚追加的 Bonsai 区块上方。** 这时 `HarnessSegment` 看不到标记行，原实现会让 `init` 中途报错退出、不写 `assets.json`，而改动前 `init` 在这种文件上能成功。

```ref
{"ref": "internal/assets/init.go#Init", "reason": "一次性写入加在这里"}
{"ref": "internal/assets/init.go#applyHarnessBlock", "reason": "指针块要落在它写的区块上方"}
{"ref": "internal/assets/sync/main.go#syncTree", "reason": "嵌入副本在这里生成"}
{"ref": "cmd/bonsai/main.go#runInitWith", "reason": "init 的终端输出"}
```
18. **落地时没有按决定 9 运行 `go install` 和本机的 `bonsai update`。** `.bonsai/assets.json` 记着 `workbuddy` 平台，它来自未合入的 `12-22-workbuddy-platform`，`main` 构建的 `update` 拒绝解析；本机的 `bonsai` 可能带着其他任务未合入的功能，不覆盖。改为在仓库副本上用临时目录里的 `main` 版本运行 `update`，再把结果拷回。`.codebuddy/` 的副本没有更新，等 WorkBuddy 任务合入时处理。

## Acceptance criteria

措辞是否表达了上面的决定，由用户和代码评审判断；下面的命令只查可以机械检查的部分。

1. `sh scripts/verify.sh` 退出 0。
2. `go generate ./internal/assets && ls internal/assets/tree/.agents/skills` 只列出 `bonsai-code`、`bonsai-finish`、`bonsai-plan`、`bonsai-review`、`bonsai-start`。
3. `grep -rnE 'readable-code|use-modern-go|writing-for-agents|writing-for-users' internal/assets/tree internal/assets/harness.md` 没有输出。
4. `test ! -e internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md` 退出 0。
5. `test -f .agents/skills/readable-code/SKILL.md && test -f .agents/skills/writing-for-agents/SKILL.md` 退出 0。
6. `grep -cE 'Most tasks record nothing|First try a name, a type or a move|its verdict' .claude/agents/bonsai-reviewer.md` 打印 `0`。
7. `grep -cE 'enclosing function|AGENTS\.md`, change nothing|Under `docs/`|task docs state' .claude/agents/bonsai-reviewer.md` 打印的数大于等于 `1`，并且评审确认决定 4 的四条都在。
8. `grep -c 'interview skill' .agents/skills/bonsai-plan/SKILL.md` 打印 `1`。
9. `awk '/^# Bonsai Workflow Instructions/{exit} {print}' AGENTS.md | grep -oE 'readable-code|use-modern-go|writing-for-agents' | sort -u | wc -l` 打印 `3`。
10. `awk '/^## Skills/{f=1;next} /^## /{f=0} f' README.md | grep -c 'AGENTS.md'` 打印的数大于等于 `1`：README 说明指针写在哪、要写在区块上方。

下面三条在临时目录里用本任务的代码运行。准备命令：`B=$(mktemp -d)/bonsai && go build -o "$B" ./cmd/bonsai`。

11. `d=$(mktemp -d) && cd "$d" && "$B" init --platform claude >/dev/null && test -f .agents/skills/readable-code/SKILL.md && test -L .claude/skills/readable-code && awk '/^# Bonsai Workflow Instructions/{exit} {print}' AGENTS.md | grep -c '^## Skills$'; grep -c 'readable-code' .bonsai/assets.json` 依次打印 `1` 和 `0`。
12. 接着在同一目录删掉 `.agents/skills/readable-code` 和 `AGENTS.md` 的 `## Skills` 段，运行 `"$B" update`：退出 0，两者都没有被写回。
13. 在另一个临时目录先写好含 `## Skills` 的 `AGENTS.md` 和 `.agents/skills/readable-code/SKILL.md`，运行 `"$B" init --platform claude`：原有内容逐字不变，输出里打印出默认块。
