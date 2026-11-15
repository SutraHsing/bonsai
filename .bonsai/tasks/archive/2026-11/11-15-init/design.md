# Design — bonsai init

本任务引入两个边界:嵌入资产包(`internal/assets`,单例来源问题)与
`.bonsai/assets.json` 清单契约(将来 update 依赖的外部契约)。故留 design。

## 嵌入机制:规范副本在根,同步副本在包内,等值测试守门

go:embed 只能嵌包目录内的文件,而仓库根的 `.agents/`、`.claude/` 是活资产
(本仓库自身 dogfood,且受现有工具管理)。取舍:

- **已选**:根目录为规范副本(唯一手改处);`internal/assets/tree/` 存放由
  `go generate` 同步的嵌入副本;`internal/assets` 的等值测试逐字节比对两侧,
  只改根不同步即测试变红。init 从嵌入副本安装。
- 已否决:把规范副本移入 internal/assets、根目录做符号链接 farm——embed 不跟随
  符号链接,且根级 `.agents` 可能受外部 skill 工具管理,符号链接形态有互操作
  风险;运行时按二进制相对路径找资产——go install 装出的二进制没有源码树。

{"ref": "skills-lock.json", "reason": "根级 .agents 受外部 skill 工具管理的证据,符号链接 farm 方案的风险依据"}

## assets.json 契约

```json
{"version": "<CLI version>", "files": [{"path": ".agents/skills/bonsai-plan/SKILL.md", "sha256": "..."}]}
```

- `version`:CLI 的 version 变量(ldflags 注入;dev 构建为 "dev",可接受)。
- `files`:恰好是 init 写出的资产文件(符号链接不列入——它们由 init 重建,
  不是被版本管理的内容)。
- 将来 `bonsai update` 的依据:对每文件比 sha256——相等即可跳过,不等即
  「项目改过」,更新策略到时再定。本任务只保证数据完整。

## init 行为

- 目标 = 当前目录,**不**向上查找 `.bonsai`(与 FindRoot 相反;init 就是
  「在这里建立」的命令)。
- 写文件顺序:建 `.bonsai/tasks/` → 写资产文件 → 建符号链接 → 处理 AGENTS.md
  → 写 CLAUDE.md 符号链接(缺失时)→ 最后写 assets.json(清单即事实)。
- AGENTS.md:harness block 以标题行 `# Bonsai Harness Workflow Instructions`
  为标记;无标记则原内容 + 空行 + 块追加;有标记则整个文件不动。
- 幂等:重跑 = 版本管理文件按嵌入源重写、链接重建、清单重算;非 bonsai 文件
  永不触碰。
- 嵌入的 harness block 与本仓库 AGENTS.md 中的对应段落同文(也纳入等值测试,
  以标记段落为单位比对)。

{"ref": "AGENTS.md", "reason": "harness block 的规范文本所在地,嵌入版本须与之同文"}
