# Implement — OpenChamber 任务面板扩展

按顺序逐项完成；每项的完成判据成立才算完成。契约（清单、HTTP/事件 schema、状态快照、面板行为、测试接入）以 `design.md` 为准，范围与不做的内容以 `prd.md` 为准。代码在 `extensions/openchamber/`，构建产物 `panel/main.js` 与 `service/main.js` 随源码提交。本项目统一检查是 `scripts/verify.sh`，本任务在它末尾接入扩展测试。

```ref
{"ref": "scripts/verify.sh", "reason": "接入扩展测试的既有汇总脚本"}
{"ref": "internal/task/task.go#next", "reason": "五阶段状态顺序的来源"}
{"ref": "internal/task/session.go#bindingNames", "reason": "绑定候选文件名的来源"}
```

## Checklist

1. **搭 `extensions/openchamber/` 包骨架**：写 `package.json`（按 `design.md` 第 1 节的清单形状，含 `icon: "task"`、`service.keepRunning: true`、scripts/devDependencies）、`scripts/build.mjs`（esbuild 两次打包）、`README.md`（安装、构建、测试、权限说明），用 `npm install` 生成并提交 `package-lock.json`，不提交 `node_modules/`。判据：验收 3 在后续条目完成后成立；清单字段由验收 2 的 `manifest.test.mjs` 覆盖。
2. **写共享纯逻辑 `src/state.js` 与 `test/state.test.mjs`**：实现 session id 校验、绑定候选顺序、过期/损坏/缺失绑定的判定、任务目录名校验、五阶段轨迹判定、artifact 名称固定顺序与相对路径、任务解析，全部无 I/O、可被面板与 service 共用；实际文件存在性过滤留给 service（`state.js` 不读盘）。测试覆盖 `design.md` 第 4 节列出的用例。判据：验收 2 的 state 部分通过。
3. **写 service `src/service.js` 与 `test/service.test.mjs`**：实现 `/health`、`/state`、`/artifact`、Bearer 校验、只读快照、`.bonsai` 递归监听（含回退与重新对齐）并在变化后 debounce 发 `panels.emit`，严格按 `design.md` 第 2 节的 schema 与错误码；先跑 `npm run build` 生成 `service/main.js`，测试用该构建产物、临时项目与假 host 回调验证 health/state/artifact/越界参数/监听推送，测试结束清理子进程。判据：验收 2 的 service 冒烟部分通过。
4. **写面板 `panel/index.html` 与 `src/panel.js`**：用 `connectHost()` 订阅 `onReady`/`onDirectory`/`onSession`/`onServiceEvent`，按 `design.md` 第 3 节渲染任务与五阶段轨迹、位置信息、已存在任务文档的展开预览与路径复制、未完成任务列表、各类空态与错误态；不做写操作。先跑 `npm run build` 生成 `panel/main.js`。判据：验收 2 的 manifest/IIFE 检查与验收 4 的实测可观察行为。
5. **构建并提交两份产物**：在 `extensions/openchamber/` 跑 `npm run build`，确认 `panel/main.js`（classic IIFE）与 `service/main.js`（ESM，SDK 已打入）入库且重复构建无 diff（验收 3 的 `rm -f` + 重建 + `git ls-files` 命令）。判据：验收 3。
6. **把扩展测试接入 `scripts/verify.sh`**：在 `npm tests` 后加第六项 `openchamber extension tests`，有 node 时显式跑 `node --test extensions/openchamber/test/state.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs`（不要用通配符，避免 0 个测试也通过）、没有时记 skipped，汇总行扩成六项、退出码规则覆盖新项，保持脚本原有风格。判据：验收 1 与验收 2 的测试命令。
7. **补 `extensions/openchamber/test/manifest.test.mjs`**：按 `design.md` 第 4 节校验 package.json 清单（含 keepRunning 与 `isPanelIcon` 规则）、入口文件存在、`panel/index.html` 在根节点后引用 `main.js`、产物形态。判据：验收 2 的 manifest 部分通过。
8. **跑完整验证与实测**：执行 `sh scripts/verify.sh`、验收 3 的构建一致性命令与验收 4 的 OpenChamber Desktop 2.7.3 手工实测（如实测需要用户点击批准扩展，记录给调度者/用户执行）。判据：验收 1–4。

## Verification

以下每条在全新的 shell 里都能独立跑；工作目录是任务 worktree（`extensions/openchamber/` 所在处），手工实测在运行中的 OpenChamber Desktop 2.7.3 上进行。

1. 构建一致性（验收 3）：

   ```sh
   cd extensions/openchamber && rm -f panel/main.js service/main.js && npm ci && npm run build && git diff --exit-code -- panel/main.js service/main.js && git ls-files --error-unmatch panel/main.js service/main.js
   ```

   必须退出码 0、diff 为空且两个产物都被 git 跟踪；若 `npm ci` 因网络不可用失败，记录错误并停下，不跳过。

2. 扩展测试（验收 2）：

   ```sh
   node --test extensions/openchamber/test/state.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs
   ```

   必须退出码 0、`fail 0`，且覆盖 `prd.md` 验收 2 列出的 state / service / manifest 用例（显式三个文件，避免通配符 0 个测试也通过）。

3. 统一检查（验收 1）：

   ```sh
   sh scripts/verify.sh
   ```

   必须退出码 0，输出含 `verify.sh: openchamber extension tests ok`，末行六项均为 ok（node 缺失时可为 skipped）。

4. OpenChamber 实测（验收 4）。准备一个临时 git 项目 `$TMP`（`git init`、提交一个 `README.md`，建 `.bonsai` 目录）：

   ```sh
   cd "$TMP"
   mkdir -p .bonsai
   bonsai task new demo "Demo task"
   # 写一份带合法 ref 块（ref 指向已存在的 README.md）的 prd.md 与 implement.md
   git worktree add ../demo-wt -b demo-branch
   bonsai task advance --worktree ../demo-wt demo   # planning 门通过，status=coding，记录 base/branch/worktree
   ```

   在 OpenChamber Desktop 2.7.3 里把 `$TMP` 作为项目打开并开一个 session（面板的 `ready.directory` 必须是 `$TMP`），在该 session 里绑定（或从终端用 `--session <该 session id>`）：`bonsai task bind demo`（OpenCode 的 shell 带 `OPENCODE_SESSION_ID`；从普通终端绑定就用 `bonsai task bind --session <id> demo`，会写 `<id>.json`，候选名里能找到）。然后在 Settings → Extensions 添加 `<worktree>/extensions/openchamber` 的绝对路径并批准本地 service；打开该 session 的右侧栏 Bonsai 面板，逐项核对 PRD 验收 4 的描述（任务目录/标题/`coding` 与五阶段轨迹、非空的 branch/worktree/base 短 SHA、已存在的 `prd.md`/`implement.md` 可展开并复制相对路径、未完成任务里 `demo` 高亮）；在终端对该任务执行 `bonsai task advance demo`（coding → reviewing）或修改 `task.json`、增删 `design.md`，观察面板约 1 秒内自动更新；再打开一个未绑定任务的 session 或移除绑定文件，确认未绑定提示、`/bonsai-start` 与未完成任务列表。若需要用户点击批准/查看界面，把步骤和预期结果交给用户确认并记录结果；测试后清理临时项目与其 worktree。

以上 1–4 逐条对应 `prd.md` 的 Acceptance criteria 1–4。

## Rollback

- 检查清单 1–5、7：删除 `extensions/openchamber/` 整个目录（含未提交的 `node_modules/`）；若已提交则 `git revert` 对应提交。
- 检查清单 6：把 `scripts/verify.sh` 还原为任务前版本（`git checkout <base> -- scripts/verify.sh` 或 revert 对应改动）。
- 手工实测产生的 OpenChamber 安装：在 Settings → Extensions 移除 Bonsai 扩展即可（folder 安装只忘掉路径，不删源目录；扩展的 service 随之停止）。
- 临时测试项目/临时目录由测试自己清理，不留在仓库。

## Dispatcher notes

- 代码在 `../bonsai-worktrees/12-27-openchamber-extension` 的 `openchamber-extension` 分支上；任务目录与 `bonsai` 命令留在主检出 `.bonsai/tasks/12-27-openchamber-extension/`，不要提交进 worktree。
- `npm install`/`npm ci` 生成的 `node_modules/` 不提交（根 `.gitignore` 已忽略）；`package-lock.json` 提交。
- 本机没有 Bun，不要调用 `openchamber-guest-bundle`；构建只走 `scripts/build.mjs` 的 esbuild。
- 面板/ service 契约与字段名以 `design.md` 为准，发现文档与 SDK 2.7.3 实际类型冲突时停下报告，不自行改契约。
- `service.keepRunning: true` 是设计契约的一部分（避免空闲 10 分钟停掉后打开面板变旧），不要为省事去掉；service 监听必须覆盖任务目录内文件改写（递归监听或按目录对齐的 watcher，非递归只看 tasks 根目录不够）。
- 验收 4 的 OpenChamber 界面批准/查看可能需要用户点击；调度者在编码完成后的暂停里把需要用户做的步骤列清楚，不要自动化替用户批准。
- 不改根 `README.md`、`AGENTS.md` 或任何现有 Bonsai Go 代码；只改 `extensions/openchamber/` 与 `scripts/verify.sh`。
