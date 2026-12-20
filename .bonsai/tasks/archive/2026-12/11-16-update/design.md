# Design — bonsai update

本任务引入两处边界:assets.json schema v2(外部契约,消费项目提交入库)与
Update 的可测缝(包内 API 形状)。冲突策略是一次真实取舍。故留 design。

## assets.json schema v2(契约)

```json
{"version": "<CLI version>", "harness": "<sha256 of the harness segment>",
 "files": [{"path": "...", "sha256": "..."}]}
```

- `harness`:安装/更新时 harness 段内容的 sha256。段与用户内容合并、不在
  files 清单里,没有独立基线就无法判定「用户改过段」。
- 旧 schema(无 harness)→ 段按「改过」处理(安全默认,报告不覆盖)。
- init 与 update 都写 v2;本仓库 dogfood 的未跟踪 assets.json 下次 init 重写
  即升级,无需迁移代码。

## 基线模式(对照锚点)

唯一对照 = 本地 assets.json。磁盘 sha == 基线 sha → 未改 → 覆盖;≠ → 改过 →
冲突。中间版本的清单不参与——跳版本升级天然正确(dpkg conffiles 同型)。
已否决:存储版本链(不需要,徒增状态);内容三方合并(需保留旧 blob,冲突
报告 + --force 二选一足够)。

## 可测缝:Update 的签名

```go
func Update(dir, version string, src fs.FS, manifest []File, harness string, force bool) (Result, error)
```

生产路径由 cmd 传入嵌入集(assets.FS()/Manifest()/HarnessSegment());测试注入
假源(fs.MapFS + 自造清单),四个文件结局与段三结局无需旧二进制即可直接构造。
与 Init(dir, version) 收 version 参数同型——cmd 拥有 ldflags 版本。

## 判定与结局

文件(对 manifest 每项,再扫基线独有的 path):
盘=基线→覆盖新版;盘≠基线→冲突(报告;force 时覆盖);新集独有→安装;
基线独有→盘上未改则删,改过则冲突保留。段:盘段 sha==基线 harness→换新段
(splice:标记行起到段末,段外字节与文件权限不动);≠→冲突跳过;无标记→
追加。链接:按新技能集建/刷;指向 `../../.agents/skills/` 且技能已退役的删;
其余不动。收尾重写 assets.json(v2)。

## init/update 职责切分

init = 安装(无记录时);update = 同步(有记录时)。init 见 assets.json 即
报错指向 update——消灭「init 静默覆盖改过资产」的数据丢失路径(本仓库
stale-binary 事故的同构根因)。update 无记录报错:从 git 恢复(该文件应提交)
或 init。

## 退出码

0 = 干净;非零 = 冲突或错误。冲突时输出末行:`N conflicts (use --force to
overwrite): <files>`。错误与冲突共用码 1,以输出形态区分(stderr `bonsai:`
前缀 vs 汇总行)。
