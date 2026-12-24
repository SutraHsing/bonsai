#!/usr/bin/env node
const { spawnSync } = require("node:child_process");
const path = require("node:path");

const plat = process.platform === "win32" ? "windows" : process.platform;
const pkg = `bonsai-do-${plat}-${process.arch}`;
let pkgDir;
try {
  pkgDir = path.dirname(require.resolve(`${pkg}/package.json`));
} catch {
  console.error(
    `bonsai: no prebuilt binary for ${pkg}; install from source with:\n` +
      "  go install github.com/SutraHsing/bonsai/cmd/bonsai@latest",
  );
  process.exit(1);
}

const bin = path.join(pkgDir, "bin", process.platform === "win32" ? "bonsai.exe" : "bonsai");
const result = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`bonsai: ${result.error.message}`);
  process.exit(1);
}
if (result.signal) {
  process.kill(process.pid, result.signal);
}
process.exit(result.status ?? 1);
