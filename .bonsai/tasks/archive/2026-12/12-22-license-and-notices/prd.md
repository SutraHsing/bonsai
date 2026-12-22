Process: prd.md + implement.md · doc review: dispatch · code review: dispatch (许可证文本将对外公开，写错代价高)

# PRD — LICENSE 与第三方声明

## Goal

仓库带 MIT 许可证；Bonsai 装进用户项目的文件，随之带上许可声明。

现状：仓库没有 LICENSE。发行物里带着第三方技能 `writing-for-agents`（来自
`mattpocock/skills`，MIT），会被装进每个用户的项目，而仓库里没有它的署名。装进去的技能和
agent 文件本身也不带任何声明头。这是公开发布之前要补上的两件事。

```ref
{"ref": "skills-lock.json", "reason": "writing-for-agents 的来源记录"}
{"ref": "internal/assets/assets.go#SyncedDirs", "reason": "同步目录；本任务在它旁边加一份同步文件清单"}
{"ref": "internal/assets/update.go#Update", "reason": "新文件经它装进已有安装；路径上已有别的文件时按冲突处理"}
```

| 位置 | 现状 | 改后 |
|---|---|---|
| 根目录 `LICENSE` | 不存在 | MIT 全文，版权行 `Copyright (c) 2026 Sutra Hsing` |
| 根目录 `THIRD_PARTY_LICENSES.md` | 不存在 | `writing-for-agents` 的来源说明，加上游 LICENSE 原文 |
| 嵌入资产树 `internal/assets/tree/.bonsai/` | 不存在 | 上面两个文件的原样副本 |
| 用户项目的 `.bonsai/` | 只有 `assets.json` 和 `tasks/` | 多出 `LICENSE` 和 `THIRD_PARTY_LICENSES.md`，由 `update` 管理 |
| README | 没有许可证一节 | 一节 `## License`；提交说明带上两份声明文件 |

### 做法

- **两份声明的正本在仓库根目录。** `sync`（`go generate ./internal/assets`）把它们复制进嵌入的
  资产树。安装器把资产树里的每个文件都当作受管资产——`init` 写出它，`update` 按哈希比较它——
  所以 `init` 和 `update` 的逻辑都不用改。
- **落在 `.bonsai/` 下。** README 已经要求用户提交 `.bonsai/assets.json`，声明文件放在它旁边，
  随用户的项目走。`.bonsai/` 不属于任何平台，每一种平台选择下都会安装。
- **上游的许可证原文照录。** `THIRD_PARTY_LICENSES.md` 的末尾是上游 LICENSE，一字不改；
  仓库自己的 `LICENSE` 用同一份 MIT 正文，只换版权行。

另外两种做法没有采用：合成一个文件（`sync` 要做拼接，根目录还得另留一份给 GitHub 识别）；
把上游 LICENSE 放进技能目录本身（发布压缩包和 npm 包仍然需要根目录有一份，变成两处维护）。

### 默认采用、可在此否决

- 第三方声明不记录上游的 commit，只有来源 URL、一句"未修改"和上游 LICENSE 原文。
- 用户自己放在 `.bonsai/LICENSE` 或 `.bonsai/THIRD_PARTY_LICENSES.md` 上的文件，`update`
  不覆盖，按现有的规则报告为冲突，`--force` 才覆盖。
- README 加一节 `## License`，并把"提交 `.bonsai/assets.json`"那一句扩成连同两份声明一起提交。
- 本仓库落地后，`.bonsai/` 下的两份安装副本在落地之后单独的一个提交里进入 `main`，与
  `.zcode/agents/` 下的副本同样处理。

## Non-goals

- 不改 `init`、`update` 的逻辑，不改任何命令行接口，不改 `.bonsai/assets.json` 的格式。
- 不给技能和 agent 文件加声明头。
- 不改 README 的 Status 一节。Install 一节只换提交说明那一句（`implement.md` 第 6 项 a），
  安装步骤本身不动。
- 提交说明里列出哪些平台的 hook 配置，保持原样：`zcode` 的 `.zcode/config.json` 不在其中，
  这是原有的写法，要不要改不在本任务里定。
- 不做版本号、CI、发布流程、npm 打包——那是第二个任务 `release-pipeline` 的事。
- 不做"分发标记"（区分要分发的技能和本仓库自用的技能），那是另一个任务的想法。
- 不改写提交历史。

## Acceptance criteria

命令都在本任务的 worktree 里运行：`/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-license-and-notices`。
改动范围相对 `git merge-base main HEAD`。

1. 两份文件与 `implement.md` 里的逐字文本逐字节相同（第 1 项）：
   `git hash-object LICENSE THIRD_PARTY_LICENSES.md` 输出两行，依次是
   `8aca7e4e725fb909e726d3ee165b650e83cadf3f` 和 `db633cfa9927c03a9505b653a6d600f392c4df09`。
2. 第三方声明里的许可证是上游原文：
   `test "$(sed -n '/^MIT License/,$p' THIRD_PARTY_LICENSES.md | git hash-object --stdin)" = f1dd2c09108dde1a5f56097cee8461b3ea834499 && echo upstream-verbatim`
   输出 `upstream-verbatim`。这个 blob id 是 2026-12-22 上游 `main` 上 `LICENSE` 的；这一条只和
   这个写死的值比，不查上游。
3. 嵌入副本与正本逐字节一致：
   `go test -count=1 -run 'TestTreeMatchesCanonicalCopies|TestEveryCanonicalAssetIsEmbedded' ./internal/assets`
   输出 `ok`。
4. `init` 把两份声明装进新项目，与正本相同：
   `W=/Users/sutra/dev/ai/go/bonsai-worktrees/12-22-license-and-notices; d="$(mktemp -d)"; go build -C "$W" -o "$d/bonsai" ./cmd/bonsai && (cd "$d" && ./bonsai init --platform opencode >/dev/null) && cmp "$d/.bonsai/LICENSE" "$W/LICENSE" && cmp "$d/.bonsai/THIRD_PARTY_LICENSES.md" "$W/THIRD_PARTY_LICENSES.md" && rm -rf "$d" && echo init-installs-notices`
   输出 `init-installs-notices`。
5. `update` 给已有安装补上两份声明：
   `go test -count=1 -run TestUpdateInstallsLicenseNotices ./internal/assets` 输出 `ok`。
6. `update` 不覆盖用户放在新路径上的文件：
   `go test -count=1 -run TestUpdateKeepsForeignLicenseFile ./internal/assets` 输出 `ok`。
7. README 的两处改动都在：
   `test "$(grep -c '^## License' README.md)" = 1 && test "$(grep -c 'bonsai/LICENSE' README.md)" = 1 && test "$(grep -c 'THIRD_PARTY_LICENSES\.md' README.md)" = 1 && test "$(grep -c 'two license files beside it' README.md)" = 1 && test "$(grep -c 'gitignores its own copies' README.md)" = 0 && echo readme-license`
   输出 `readme-license`。
8. 改动范围只有这 11 个文件：
   `{ git diff --name-only "$(git merge-base main HEAD)"; git ls-files --others --exclude-standard; } | LC_ALL=C sort`
   输出恰好是
   ```
   LICENSE
   README.md
   THIRD_PARTY_LICENSES.md
   cmd/bonsai/main_test.go
   internal/assets/assets.go
   internal/assets/init_test.go
   internal/assets/sync/main.go
   internal/assets/sync_test.go
   internal/assets/tree/.bonsai/LICENSE
   internal/assets/tree/.bonsai/THIRD_PARTY_LICENSES.md
   internal/assets/update_test.go
   ```
