# Design — 编码阶段改名

## 阶段词与产物词分离

任务的阶段词汇:plan / code / review / finish（status 用进行时 planning / coding /
reviewing / finishing）；产物词汇:prd.md / design.md / implement.md。两套词互不
绑定——planning 产出的是 `prd.md` 而非 `plan.md`，coding 消费的是 `implement.md`。
`implement.md` 跨 coding 与 reviewing 两个阶段被使用，不应与单个阶段共用词根。

| 阶段 | status | skill | subagent |
|---|---|---|---|
| 1 | `planning` | `bonsai-plan` | — |
| 2 | `coding` | `bonsai-code` | `bonsai-coder` |
| 3 | `reviewing` | `bonsai-review` | `bonsai-reviewer` |
| 4 | `finishing` | `bonsai-finish` | — |

coding / bonsai-code / bonsai-coder 同词根且逐层成形：状态进行时、skill 命令动词、
worker 施事名词（`-er`）；与 reviewing 三件套完全同构，`coder` 比 `implementer`
更自然。

## 拒绝的替代方案

- **保留 implementing / bonsai-implement / bonsai-implementer，改产物名为
  `checklist.md`**：文档里除 checklist 还有 Verification 与 Rollback，改名名不副实；
  改动面更大（planning gate、refs 提取的文档列表、所有 skill/agent 引用、测试夹具），
  而阶段词仍是四重撞名中最重的那个。
- **保留 implementer**：与 `coding` / `bonsai-code` 不同词根，翻译层重新出现。

## 契约变化与影响

- **`task.json` status 值**：`implementing` → `coding`。项目未发布、无消费项目，
  不做旧值兼容；归档任务（含 `12-20-unify-terminology`）保持原样。
- **skill 路径**：`.agents/skills/bonsai-implement/` → `.agents/skills/bonsai-code/`，
  符号链接 `.claude/skills/bonsai-implement` → `.claude/skills/bonsai-code`。
  `bonsai update` 现有的退役逻辑负责删除旧链接、建立新链接与新文件。
- **agent 路径**：`.claude/agents/bonsai-implementer.md` →
  `.claude/agents/bonsai-coder.md`，既有安装中未修改的旧文件按退役资产删除。
- **源仓自身**：本任务执行期间 task.json 会被旧二进制写成 `implementing`，需由
  dispatcher（非 worker，任务目录对 worker 只读）改为 `coding`。

## 不变的

`prd.md` / `design.md` / `implement.md` 产物名与结构、流程语义、gate、dispatch 协议、
归档历史。
