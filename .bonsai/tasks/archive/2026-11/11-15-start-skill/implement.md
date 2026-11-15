# Implement — start 入口转为 skill

按序执行;每项后面是完成判据。决策均已定(见 prd 与规划讨论),不设 design.md。

1. **迁移路由器**:`git mv .claude/commands/bonsai/start.md` 的内容迁入新建
   `.agents/skills/bonsai-start/SKILL.md`——frontmatter:`name: bonsai-start` +
   description(确立会话任务、按状态路由;触发时机 = 用户想开始/继续 bonsai 任务,
   或会话无任务而新工作到来);正文即原路由器四步,语义一字不动。随后删除仓库根
   整个 `.claude/commands/`。判据:SKILL.md 存在且 frontmatter 齐备;
   `.claude/commands` 不存在。
2. **同步器**:`internal/assets/sync/main.go` SyncedDirs 去掉 `.claude/commands`;
   `go generate ./internal/assets` 重出嵌入树(command 消失、bonsai-start 出现,
   共 10 文件)。判据:generate 后再跑一次无 diff,`go test ./internal/assets` 绿。
3. **引用改名**:AGENTS.md harness block 的 `/bonsai:start` → `/bonsai-start`
   (regen 后 harness.md 同文);README 的入口提示;`cmd/bonsai/main.go` runInit
   输出尾部;`main_test.go` 断言。判据:`grep -rn "bonsai:start" AGENTS.md
   .agents .claude cmd internal README.md` 无命中。
4. **init 测试期望**:`internal/assets/init_test.go` 中安装集断言更新(10 文件、
   含 bonsai-start skill、无 commands)。判据:`go test ./internal/assets` 绿。
5. **本仓库自举**:根目录补 `.claude/skills/bonsai-start` 符号链接(指向
   `../../.agents/skills/bonsai-start`,与其余五个一致)——由仓库根重跑
   `bonsai init` 生成或手工建立;确认重跑后工作树除该链接与 gitignored 的
   assets.json 外无 diff。判据:`ls -l .claude/skills/` 六个链接。
6. **手测**:临时目录 init 烟测(AC 6:10 条清单、无 commands、输出尾部
   `/bonsai:start` 改后提示、`task list` 可跑)。判据:AC 逐条符合,输出贴
   review 交接。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal && go generate ./internal/assets && git diff --exit-code
```

## Rollback

- 全部:`git checkout -- . && git clean -fd internal/assets/tree .claude .agents`
