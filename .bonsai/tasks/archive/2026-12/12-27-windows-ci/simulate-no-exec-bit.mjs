// Simulates the two facts about Windows this test can observe: process.platform
// is "win32", and statSync returns a mode without the executable bits. Run the
// publish test through it with
//   node --import <this file> --test npm/test/publish.test.mjs
import fs from "node:fs";
import { syncBuiltinESMExports } from "node:module";

Object.defineProperty(process, "platform", { value: "win32" });

const statSync = fs.statSync;
fs.statSync = (p, opts) => {
  const stats = statSync(p, opts);
  stats.mode &= ~0o111;
  return stats;
};
syncBuiltinESMExports();
