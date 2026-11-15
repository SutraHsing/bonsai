# Implement — 工作流资产卫生

按序执行;每项后面是完成判据。决策见 prd(规划讨论已定),不设 design.md。

1. **worker 改名**:`git mv .claude/agents/bonsai-implement.md .claude/agents/
   bonsai-code.md`,frontmatter `name:` 同步;两个 phase skill(bonsai-implement
   step 2、bonsai-review step 2)及 worker 互引中的 agent 名改为 `bonsai-code`;
   agent 定义 description 里 "the bonsai-implement phase skill" 类措辞核对保持
   指向 skill(名字不变)。判据:AC 2 前半、AC 3 grep。
2. **step-0 保底句**:两个 worker 定义首句改为「AGENTS.md (or CLAUDE.md) first,
   only if it is not already in your context — then …」句式;其余不动。
   判据:两文件 diff 仅此句。
3. **AGENTS.md 说明行**:Conventions 区加 "CLAUDE.md is a symlink to AGENTS.md —
   one guide, whichever your harness loads."。判据:`git diff AGENTS.md` 恰一行。
4. **regen + 测试**:`go generate ./internal/assets`;init_test 断言更新
   (bonsai-code.md)。判据:`go test ./internal/assets` 绿,generate 幂等。
5. **手测**:临时目录 init 烟测(AC 6);本仓库重跑 init 无 tracked diff。
   判据:输出贴 review 交接。

## Verification

```
go build ./... && go vet ./... && go test ./... && gofmt -l cmd internal && go generate ./internal/assets && git diff --exit-code
```

## Rollback

- 全部:`git checkout -- . && git clean -fd internal/assets/tree .claude .agents`
