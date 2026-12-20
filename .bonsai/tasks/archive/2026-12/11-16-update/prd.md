# PRD — bonsai update:资产同步与安装护栏

## Goal

`bonsai update` 以项目本地 `.bonsai/assets.json`(上次同步的基线)为对照,把已安装
资产同步到当前二进制的嵌入集。每个文件按「磁盘 sha vs 基线 sha」判定,四个可能
结局:未改→覆盖新版;改过→冲突跳过并报告;新资产→安装;退役资产→删除(未被
改过时)。`--force` 强制覆盖冲突。对照锚点只有本地基线一份,与中间版本无关
(跳版本升级天然正确)。同时:init 检测到已有安装记录时不再覆盖,指向 update;
README 写明消费项目应提交 `.bonsai/assets.json`。

{"ref": "internal/assets/init.go", "reason": "Init 的写入顺序与三态 AGENTS.md 逻辑是 update 复用与加护栏的基线"}

## Non-goals

- 内容级三方合并(冲突报告 + 用户二选一,不做 diff3)
- 版本链存储或网络分发(基线模式不需要历史清单)
- 本仓库 dogfood 的 assets.json 入库(保持 gitignored,源仓库例外)

## Acceptance criteria

1. `go build ./... && go vet ./... && go test ./...` 通过,`gofmt -l cmd internal`
   为空,`go generate ./internal/assets` 幂等。
2. **基线模式核心**:临时项目中构造基线(所有嵌入文件的当前 sha)+ 落盘同内容,
   `bonsai update` 干净退出(码 0),无文件变化,assets.json 重写为当前版本。
3. **四个文件结局**各自可测(经注入的假源,见 design 的可测缝):
   - 未改文件(盘=基线)→ 被新版覆盖
   - 改过文件(盘≠基线)→ 跳过,报告点名,退出码非零;`--force` 后被覆盖
   - 新资产(在新集、不在盘)→ 安装
   - 退役资产(在基线、不在新集)→ 盘上未改时删除;改过时保留并按冲突报告
4. **AGENTS.md 段三结局**(段基线见 design):段未改→整段换新,段外内容与
   权限不动;段改过→跳过报告(--force 可覆盖);无标记→追加。旧 schema 的
   assets.json(无段基线字段)→ 段按「改过」处理(安全默认)。
5. **符号链接**:当前技能集的链接建立/刷新;指向 `../../.agents/skills/` 且
   其技能已退役的链接删除;用户自有链接与文件不动。
6. **退出码语义**:0 = 干净同步;非零 = 有冲突或错误,输出末行汇总冲突数与
   `--force` 提示。
7. **init 护栏**:存在 `.bonsai/assets.json` 时 `bonsai init` 报错指向
   `bonsai update`,不写任何文件;`task` 子命令不受影响。
8. **update 无基线**:无 assets.json 时报错——已安装过则提示从 git 恢复记录
   (该文件应被提交),否则提示 `bonsai init`。
9. **README**:一句约定——消费项目提交 `.bonsai/assets.json`(update 的同步
   基线);源仓库 gitignore 例外。
10. **烟测**:临时项目构造「旧安装」基线(含已退役的 command 文件条目)+ 一个
    被改文件 → update 一次(报告冲突、删退役、装其余)+ `--force` 收尾,两次
    退出码与终态均符合预期。

{"ref": "cmd/bonsai/main.go", "reason": "update 子命令与 --force 的接线;现有输出与退出码风格"}
{"ref": "README.md", "reason": "约定一行的落点"}
