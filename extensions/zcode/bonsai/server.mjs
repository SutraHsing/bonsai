// The plugin's MCP server launcher. ZCode runs it with Node; it starts
// `bonsai mcp` with the panel page's path and gets out of the way — stdio is
// inherited, so the JSON-RPC transport is between ZCode and the binary
// directly, and the launcher's own exit is the binary's. It exists so a
// missing bonsai says what to install instead of surfacing a bare spawn
// ENOENT, and so the page's path is passed without the manifest needing one.
import { spawn, spawnSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

const page = path.join(path.dirname(fileURLToPath(import.meta.url)), "panel.html");
const windows = process.platform === "win32";

const missing = () => {
  console.error("bonsai plugin: the bonsai command was not found on PATH; install Bonsai and restart ZCode");
  process.exit(127);
};

// Through the shell, a missing bonsai is cmd's own error and exit code, not an
// ENOENT this process could translate, and cmd's wording follows the system
// language. `where` searches PATH the way cmd resolves `bonsai`, so it settles
// the not-found case before the spawn.
if (windows && spawnSync("where", ["bonsai"], { stdio: "ignore" }).status !== 0) missing();

// On Windows, bonsai installed from npm is a .cmd file, which Node refuses to
// spawn without a shell; through the shell, arguments with spaces need
// quoting of their own.
const child = spawn(
  "bonsai",
  windows ? ["mcp", "--page", quote(page)] : ["mcp", "--page", page],
  { stdio: ["inherit", "inherit", "inherit"], shell: windows },
);

function quote(value) {
  return value.includes(" ") ? `"${value.replaceAll('"', "")}"` : value;
}

child.on("error", (error) => {
  if (error.code === "ENOENT") missing();
  console.error(`bonsai plugin: ${error.message}`);
  process.exit(1);
});

child.on("exit", (code, signal) => {
  if (signal) process.kill(process.pid, signal);
  else process.exit(code ?? 1);
});

// What ZCode sends the launcher, the binary gets.
for (const name of ["SIGTERM", "SIGINT"]) {
  process.on(name, () => child.kill(name));
}
