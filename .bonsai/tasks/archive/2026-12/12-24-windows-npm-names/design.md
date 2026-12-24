# Design — windows-npm-names

## 1. 名字：`windows` 拼写，`os` 仍是 `win32`

npm 的垃圾信息过滤器对含 `win32` 的新包名返回 `403 Package name triggered spam detection`：`v0.1.0` 发布日志（2026-12-23）中 `bonsai-do-darwin-arm64`、`-darwin-x64`、`-linux-arm64`、`-linux-x64` 四个一次成功，`bonsai-do-win32-arm64` 在 13:36:12Z、13:52:53Z 两次被拦，`bonsai-do-win32-x64` 在 13:55:45Z 被拦；公开项目 pmock-cli（README：Windows 在包名写作 `windows`、`os` 仍 `win32`，`win32` 变体被该过滤器拒绝）与 1pass-keychain（RELEASING：同名错误，Windows 包改用 scope）复现了同一现象。

选 `bonsai-do-windows-arm64` / `bonsai-do-windows-x64`：包名只影响 registry 取名与查找，包内 `"os": ["win32"]` 仍是 npm 的平台选择字段，`"cpu"` 仍是 `arm64`/`x64`，二进制仍是 `bin/bonsai.exe`。入口 JS 只在拼包名时把 `win32` 映射为 `windows`；选二进制名与宿主判断继续用 `process.platform === "win32"`。

被否决的方案：

- **scoped 名 `@sutrahsing/bonsai-do-win32-*` 或新 scope**：偏离与入口同前缀的 unscoped 布局，入口 `optionalDependencies`、README、测试与发布脚本都要引入 scope；`windows` 拼写更小且已被两个项目验证。
- **等 npm support 清掉 `win32` 拦截**：约 11 小时无回复且规则按名字命中，继续等会无限阻塞发布。
- **不改源码只按新名字补发**：`v0.1.0` tag 里的 shim 与包目录仍找 `win32` 名字，源码、tag、npm 包三者不一致。

## 2. 入口 JS 映射

`npm/bonsai-do/bin/bonsai.js`：

```js
const plat = process.platform === "win32" ? "windows" : process.platform;
const pkg = `bonsai-do-${plat}-${process.arch}`;
```

只有包名查找用 `plat`；`bin` 路径仍按 `process.platform === "win32" ? "bonsai.exe" : "bonsai"`；报错信息仍打印 `${pkg}`，所以 Windows 缺平台包时提示的是 `bonsai-do-windows-<arch>`。

## 3. 版本与发布：`v0.1.1`，不重发 `0.1.0`

`v0.1.0` tag 指向旧名字的源码；四个平台包已发布 `0.1.0` 无法覆盖，`bonsai-do` 与两个 Windows 名字从未发布。新改动合入 `main` 后打 `v0.1.1`：`release.yml` 重新构建三个系统六个二进制、创建 GitHub Release `v0.1.1`，再用仓库 `NPM_TOKEN` 发布 7 个 `0.1.1` 包——4 个已有包发布新版本、2 个 `windows` 名字新发布、入口包 `bonsai-do` 最后首次发布。旧的 4 个 `0.1.0` 平台包与 `v0.1.0` Release 保留（无入口包引用它们，无害），不删除不 deprecate。

风险：若 `windows` 名字仍被 spam 拦截（据两个公开项目不应发生），按错误停下、记录并联系 https://npmjs.com/support，不连续重试；新包首次发布后 registry 会先显示 `0.0.0-stage` 占位并延迟一两分钟才把 `latest` 指向 `0.1.1`，期间不重复发布。
