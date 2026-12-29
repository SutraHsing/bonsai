# Design — agent frontmatter 白名单与字段级 update

## 1. 嵌入白名单契约

规范 agent 文件是 `.claude/agents/<name>.md`。embedding 过滤只在生成内嵌资产时发生，不修改根目录规范文件。

过滤规则：

- 先把输入中的 CRLF 统一为 LF，生成结果始终使用 LF。
- frontmatter 的第一行和结束行都必须是精确的 `---` 行（去掉行尾回车后整行等于 `---`，没有额外空白）；缺少 `name` 或 `description`、值为空、闭合行缺失，或同一个键出现多次时，过滤返回错误，与 `parseAgentFile` 一样让 sync 失败。
- 只识别行首没有空白字符的顶层 `key: value` 行。规范 agent 必须恰好有一个顶层 `name:` 行和一个顶层 `description:` 行；保留它们的原始行文本和原文中的先后顺序。
- 丢弃 frontmatter 中其余所有行，包括空行、注释、缩进行和其他平台的标签，例如 `model`、`thoughtLevel`、`injectAgentsMd`、`color`、`x-mavis` 以及未知字段。
- 保留结束的 `---` 行以及它之后的全部字节，包含原有的空行和结尾换行。

过滤后的字节同时用于：

- 内嵌的 `.claude/agents/<name>.md`；
- 内嵌的 `.zcode/agents/<name>.md`，不再直接从规范文件原样复制；
- 其他平台渲染的输入，使五个平台都消费同一份过滤后的 `name`、`description` 和正文；OpenCode、Codex、MCode 的输出格式和正文规范化规则保持不变。

因此当前内嵌的 `.claude/agents/<name>.md` 和 `.zcode/agents/<name>.md` 字节一致；将来如果某个平台渲染格式改变，这个等式不再是契约，白名单字段和正文才是契约。

sync 生成器需要一个可测试的入口，使测试能在临时目录运行同步生成过程并检查写出的 `.claude/agents` 和 `.zcode/agents`。否则根目录规范文件目前不含额外字段，过滤在该文件上等同于原样复制，单靠规范文件上的比较无法证明 sync 的 `.claude` 复制路径真的调用了过滤。

```ref
{"ref": "internal/assets/render.go#parseAgentFile", "reason": "规范 agent 的解析与错误契约"}
{"ref": "internal/assets/render.go#RenderAgentFiles", "reason": "平台渲染入口，ZCode 不再原样返回规范字节"}
{"ref": "internal/assets/sync/main.go#run", "reason": "sync 写入内嵌资产前需要应用白名单"}
```

## 2. update 字段级契约

### 2.1 适用路径

以下逻辑路径的已安装 agent 文件适用字段级更新；其他资产继续使用整文件哈希规则：

- `.claude/agents/<name>.md`
- `.opencode/agents/<name>.md`
- `.zcode/agents/<name>.md`
- `.minimax/agents/<name>/agent.md`
- `.codex/agents/<name>.toml`

### 2.2 共同判定顺序

对 live 列表里的每个文件，保持现有顺序，但 agent 文件在整文件哈希判定前先尝试字段级合并：

1. 磁盘内容已经等于嵌入内容（现有 `disk == f.SHA256` 分支）时直接跳过。
2. 文件在磁盘上存在、`--force` 为 false，并且路径属于 2.1 时，尝试按格式解析并合并。合并失败不写文件，继续走现有的整文件规则：磁盘等于基线就覆盖，否则报告冲突。
3. 合并成功且结果等于磁盘时不写文件也不报告改动。
4. 合并成功且结果不同时，写入合并结果，按现有输出报告该路径；`res.Files` 仍加入嵌入的 `File` 项，`File.SHA256` 仍为嵌入资产哈希，`res.MCodeAgentsDir` 仍按现有规则在写入 MCode agent 时设置。
5. 磁盘上不存在、`--force` 为 true、或者不适用字段级合并时，完全沿用现有逻辑：新文件安装、已管理文件缺失仍报冲突、MCode 缺失重装、`--force` 用完整嵌入文件覆盖并丢弃本地额外字段。

退役资产循环不应用字段级合并：磁盘哈希仍与清单基线比较，带本地额外字段的退役文件仍按冲突保留。

### 2.3 Markdown agent 合并规则

适用于四个 Markdown 路径。先把磁盘和嵌入内容都按 LF 处理。

- 磁盘文件必须有精确的起始 `---` 行和结束 `---` 行，否则合并失败。
- 磁盘 frontmatter 必须恰好有一个顶层 `name:` 行和一个顶层 `description:` 行；缺少任一键或同键出现多次时合并失败，不自动插入。顶层行指行首没有空白字符的 `key: value` 行。
- 从嵌入文件 frontmatter 中取出 `name:` 与 `description:` 两行的原始文本；嵌入文件缺任一项时合并失败。
- 遍历磁盘 frontmatter 的每一行：顶层 `name:` 行和顶层 `description:` 行分别替换为嵌入文件对应的原始行并保留位置；其他所有行逐字保留，包括缩进、注释、空行和顺序。
- 输出使用嵌入文件从结束 `---` 行开始到文件末尾的全部字节，因此正文 instruction 和它与 frontmatter 之间的空行都来自嵌入文件。
- 输出使用 LF。
- 平台生成的非受管字段如 OpenCode 的 `mode: subagent` 和 MCode 的 `x-mavis` 块按“其他行”处理：已有内容保留，磁盘上缺失时不自动补回；新建安装仍写完整嵌入文件。

### 2.4 Codex TOML 合并规则

适用于 `.codex/agents/<name>.toml`。先把磁盘和嵌入内容都按 LF 处理。

- 受管键是顶层 `name`、`description`、`developer_instructions` 赋值行。嵌入文件里的三个赋值行是单行 TOML basic string，合并时直接取它们的原始行文本。
- 顶层赋值行指行首没有空白、键名后跟可选空白和 `=` 的行。简单 TOML 赋值检查：`key` 只含 ASCII 字母、数字、下划线和连字符；`=` 后的值去掉首尾空白后非空；一行只写一个键值对。带引号的键或多行值不在这份简单格式里，合并失败。
- 第一个表头行指第一个非空字符为 `[` 的行。表头之前的每一行必须属于以下之一，否则合并失败：
  - 空行或只含空白；
  - 注释行（第一个非空字符为 `#`）；
  - 上面定义的简单 TOML 赋值行；
  - 表头行本身。
- 磁盘在第一个表头之前必须恰好包含三个受管键各一次；缺少任一键或同键出现多次时合并失败，不自动插入。第一个表头之后的行不解析，逐字保留。
- 遍历磁盘每一行：第一个表头之前的三个受管键赋值行替换为嵌入文件的原始行并保留位置；其他所有行逐字保留，包括额外顶层 key、注释、空行和表格内容。
- 输出使用 LF。

因此像 `foreign` 这样的非赋值行、缺少受管键的任意 TOML 文件、带重复受管键或畸形赋值行的文件都会回退到现有整文件冲突逻辑，不会被当作 agent 定义静默覆盖。

### 2.5 清单与冲突

- 不扩展 `.bonsai/assets.json` schema。`File.SHA256` 继续表示嵌入资产内容的哈希。
- 带本地额外字段的 agent 文件写入后，磁盘哈希不等于嵌入哈希，但下次 `Update` 会再次走字段级合并，并在合并结果与磁盘相同时不写文件、不报冲突。
- 本地对 `name`、`description` 或正文的改动会被嵌入定义替换；无法识别为受支持 agent 格式的已有文件仍按原冲突规则处理。
- 对本地额外字段的保留只发生在 update 写入已有文件时；`bonsai init` 和新 agent 文件安装仍写入完整的嵌入文件。

```ref
{"ref": "internal/assets/update.go#Update", "reason": "现有 live 循环、冲突判定、退役循环和 manifest 写回"}
{"ref": "internal/assets/update.go#syncHarness", "reason": "AGENTS.md 现有的独立段处理方式，不因本任务改变"}
{"ref": "internal/assets/init.go#Init", "reason": "新安装直接写嵌入文件"}
{"ref": "internal/assets/mcode.go#assetPath", "reason": "MCode agent 写入用户级数据目录的路径映射"}
```

## 3. 测试契约

新增或调整的测试必须钉住：

- `TestEmbeddedAgentWhitelist`（`internal/assets` 包）：带 `model`、`thoughtLevel`、`injectAgentsMd`、`color` 和任意未知键的规范 agent，过滤后只保留 `name`、`description`、正文；允许字段的行文本、正文和结尾换行在过滤后的 `.claude`/`.zcode` 字节中逐字节保留（CRLF 输入转 LF）；渲染错误用例覆盖缺少 `name`、缺少 `description`、空值、未闭合 frontmatter 和重复键。其他平台渲染的正文规范化规则不变，不要求逐字节相同。
- `TestSyncFiltersEmbeddedAgents`（`internal/assets/sync` 包）：在临时仓库夹具上运行同步生成过程，夹具的规范 agent 带本地额外字段，断言写出的 `.claude/agents` 和 `.zcode/agents` 都不含额外键且正文保留。该测试证明 sync 的 `.claude` 复制路径调用了过滤，而不依赖当前根目录规范文件恰好干净。
- 现有 `TestRenderAgentFiles`：ZCode 输出改为过滤后的规范内容，CRLF 输入也输出 LF；OpenCode、Codex、MCode 输出不变。
- 现有 `TestTreeMatchesCanonicalCopies`：`.claude/agents` 内嵌副本与根目录规范文件的白名单过滤结果比较，不再要求与原始根文件逐字节相等；其余 canonical 文件仍逐字节比较。
- 现有 `TestEveryCanonicalAssetIsEmbedded`、`TestRenderedAgentsMatchRoot`、`TestShippedFrontmatterUniversalYAML` 继续通过。这些是防漂移回归守卫，不单独作为白名单过滤生效的证明。
- `TestUpdateAgentPreservesLocalFrontmatter`：覆盖四个 Markdown 路径，带本地额外字段和旧 format 的文件在 v2 更新后保留其他行，`name`/`description`/正文取 v2，无冲突；第二次 Update 不写文件、不报冲突；另覆盖本地修改正文被上游替换、缺失受管键或重复键回退冲突，以及从可解析且带本地额外字段的文件出发执行 `--force` 后得到完整嵌入定义且额外字段消失。
- `TestUpdateAgentPreservesLocalFrontmatterCodex`：Codex TOML 的额外 key、注释和表格行保留，三个受管键取 v2，第二次 Update 无写入；非赋值垃圾行、缺少受管键、重复受管键回退冲突，以及 `--force` 丢弃本地额外字段。
- 现有 `TestUpdateMCodeModifiedConflictAndForce` 和 `TestUpdateMCodeReselectModifiedConflicts` 原来用可解析的 MCode agent 追加正文来测试冲突；按新语义这类文件会被字段级更新，不再冲突。两处测试的夹具改为不可解析内容（例如 `foreign\n`），继续钉冲突保留与 `--force` 覆盖的契约；可解析正文修改被替换由新增的字段级测试覆盖。
- 以下现有测试保持原样并通过：`TestUpdateFileOutcomes`、`TestUpdateForceOverwrites`、`TestUpdateDeletedBaselineFile`、`TestUpdateAgentRename`、`TestUpdateRemovePlatformModifiedConflict` 和其余 MCode 测试。

## 4. 收尾提交

任务代码在 `../bonsai-worktrees/12-29-agent-frontmatter-preserve` 的 `agent-frontmatter-preserve` 分支上完成。main checkout 中原有的三个 `.zcode/agents` 改动当前保存在 `stash@{0}`；代码合入 main 后恢复并单独提交，保留引号形式的 `name`/`description` 以及 `color`、`model`、`thoughtLevel`、`injectAgentsMd` 字段；它们不进入任何内嵌资产。
