# PRD — start 入口转为 skill

## Goal

`/bonsai:start` command(`.claude/commands/bonsai/start.md`)退役,入口路由器改为
skill:`.agents/skills/bonsai-start/SKILL.md`。理由:command 与 skill 在 Claude Code
内功能几乎等价(皆可被模型经 Skill 工具调用),而 skill 布局(`.agents/skills/`)
是可移植层、与其余五个 skill 同一机制——入口不再押在 harness 专属机制上。

{"ref": ".claude/commands/bonsai/start.md", "reason": "被迁移的路由器本体,内容语义保持不变"}

## Non-goals

- `bonsai update` 与已安装项目的迁移(将来 update 任务的范畴)
- 其他 harness 的入口适配文档
- 路由语义变更(确立会话任务 + 按状态分流,一字不动地换载体)

## Acceptance criteria

1. `go build ./... && go vet ./... && go test ./...` 通过,`gofmt -l cmd internal`
   为空。
2. 仓库根与嵌入树中 `.claude/commands/` 目录不复存在;
   `.agents/skills/bonsai-start/SKILL.md` 存在,frontmatter 含 `name: bonsai-start`
   与 description(写明:确立会话任务、按状态路由;触发时机 = 用户想开始/继续
   bonsai 任务,或会话无任务而新工作到来)。
3. 路由器正文(四步 establish/route)语义不变,仅换载体与 frontmatter;含参数
   通道语义不变(可选 slug 选中任务 / 自由文本描述新工作——skill 的 args 与
   command 的 ARGUMENTS 同一通道,经 Skill 工具传递)。
4. `internal/assets/sync/main.go` 的 SyncedDirs 不再含 `.claude/commands`;
   `go generate ./internal/assets` 后 tree 与根一致、等值测试绿;嵌入清单为
   10 个文件(原 10 减 command 加新 skill)。
5. live 资产中引用全部改名 `/bonsai:start` → `/bonsai-start`:AGENTS.md harness
   block(sync 后 harness.md 同文)、README、`runInit` 输出提示及 `main_test.go`
   断言;`grep -rn "bonsai:start" AGENTS.md .agents .claude cmd internal README.md`
   无命中。
6. 临时目录 init 烟测:安装集含 bonsai-start skill、无 commands 目录、
   assets.json 恰 10 条、输出尾部提示 `/bonsai-start`、`task list` 可跑。
7. AGENTS.md Conventions 段 "skills / commands / subagents as the interface"
   保持不动(描述机制类别,非资产清单)。

{"ref": "internal/assets/sync/main.go", "reason": "SyncedDirs 列表要去掉 commands 目录"}
{"ref": "cmd/bonsai/main_test.go", "reason": "钉住的 init 输出尾部提示断言要随改名更新"}
