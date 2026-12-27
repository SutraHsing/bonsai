// A preload for the service under test: the platform without recursive
// fs.watch, as far as the service can tell. Every recursive watch throws the
// error Node raises where the feature is missing, so the service takes its
// fallback path — one watcher per directory, set up again after every event.
// Loaded with `node --require`; the named exports the service's ESM bundle
// imports are synced to the patched module, so the bundle needs no change.
const fs = require("node:fs");
const real = fs.watch;

fs.watch = function (target, options, listener) {
  if (options && options.recursive) {
    // Said on stderr, where the test finds it: proof the fallback was taken.
    process.stderr.write("no-recursive-watch: refused a recursive watch\n");
    throw Object.assign(new Error(`watch '${target}': recursive fs.watch is not available here`), {
      code: "ERR_FEATURE_UNAVAILABLE_ON_PLATFORM",
    });
  }
  return real.apply(this, arguments);
};

require("node:module").syncBuiltinESMExports();
