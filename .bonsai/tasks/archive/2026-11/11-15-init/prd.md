# PRD — bonsai init:安装版本化工作流资产

## Goal

`bonsai init` 在任意项目(当前目录)安装 bonsai 工作流资产,并以版本清单记录来源,
为将来的 `bonsai update` 留好依据。资产集(产品):

- `.agents/skills/`:bonsai-plan、bonsai-implement、bonsai-review、bonsai-finish、
  writing-for-agents(5 个,含 writing-for-agents 的附属文件)
- `.claude/agents/`:bonsai-implement.md、bonsai-check.md
- `.claude/commands/bonsai/start.md`;`.claude/skills/*` 为指向
  `../../.agents/skills/*` 的符号链接(与本仓库同构)
- AGENTS.md 的 Bonsai harness block(带标记,幂等追加);CLAUDE.md 缺失时建为
  指向 AGENTS.md 的符号链接
- `.bonsai/`(含 tasks/)与 `.bonsai/assets.json`:{"version": CLI 版本,
  "files": [{path, sha256}]} 逐一记录已安装文件

{"ref": "cmd/bonsai/main.go#run", "reason": "init 子命令的接线位置;现有子命令结构与输出风格"}
{"ref": "internal/task/store.go#FindRoot", "reason": "init 不走向上查找——目标就是当前目录,与 FindRoot 语义相反,需在设计中划清"}

## Non-goals

- `bonsai update`(后续任务;本任务只保证清单数据足够它将来正确工作)
- `.claude/settings.json` / hooks 配置(设计上无 hook)
- 二进制分发方式(go install / 发布流程)
- 资产挑选参数(init 总是安装完整资产集)

## Acceptance criteria

1. `go build ./... && go vet ./... && go test ./...` 通过,`gofmt -l cmd internal`
   为空。
2. 空临时目录中 `bonsai init`:创建 `.bonsai/tasks/`、`.bonsai/assets.json`
   (version 非空、files 列表与实际安装文件一一对应、sha256 正确)、5 个 skill、
   2 个 worker、start 命令、`.claude/skills` 符号链接;退出码 0。
3. AGENTS.md 三种情形:缺失 → 创建(仅含 harness block);存在且无标记 → 原内容
   原样保留、块追加于后;已含标记 → 文件不被修改。非 bonsai 内容任何情形不被改动。
4. CLAUDE.md 缺失时建为指向 AGENTS.md 的符号链接;已存在则不动。
5. 幂等:同一目录第二次 `bonsai init` 成功,版本管理文件被重写为与嵌入源一致,
   清单校验和吻合,退出码 0。
6. 嵌入资产与仓库根的规范副本逐字节一致(等值测试;有人只改根副本而不同步时
   测试变红)。
7. init 完成后 `bonsai task list` 在目标目录可正常运行(空列表,退出码 0)。
8. init 输出末尾提示入口:重启会话后运行 `/bonsai:start`。
