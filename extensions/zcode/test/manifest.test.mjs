import assert from "node:assert/strict";
import { readFileSync, statSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

// The plugin as ZCode installs it: the marketplace lists one plugin whose
// directory holds the manifest ZCode reads (.zcode-plugin/plugin.json), and
// the manifest declares one stdio server that the panel's surface draws from.
const extension = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const read = (file) => readFileSync(path.join(extension, file), "utf8");

const plugin = JSON.parse(read("bonsai/.zcode-plugin/plugin.json"));
const marketplace = JSON.parse(read("marketplace.json"));
const page = read("bonsai/panel.html");

test("plugin manifest: one MCP server, one panel surface fed by it, no hooks", () => {
  assert.equal(plugin.name, "bonsai");
  assert.equal(typeof plugin.mcpServers, "object");
  assert.equal(plugin.mcpServers.bonsai.type, "stdio");

  const surface = plugin.ui.surfaces[0];
  assert.ok(surface, "the panel surface");
  assert.ok(Object.hasOwn(plugin.mcpServers, surface.server), `${surface.server} is a declared server`);
  assert.ok(surface.resourceUri.startsWith("ui://"), "the resource is a ui:// resource");
  assert.equal(surface.availability, "session");

  assert.equal(plugin.hooks, undefined, "the plugin ships no hooks");
});

test("marketplace: the plugin by its manifest name, its source the plugin directory", () => {
  assert.equal(marketplace.name, "bonsai-plugins");
  const entry = marketplace.plugins.find((p) => p.name === plugin.name);
  assert.ok(entry, "the marketplace lists the plugin by its manifest name");

  const source = path.join(extension, entry.source);
  assert.equal(statSync(source).isDirectory(), true, `${entry.source} exists`);
  assert.equal(
    statSync(path.join(source, ".zcode-plugin", "plugin.json")).isFile(),
    true,
    "the plugin manifest sits in the source directory",
  );
});

test("lockfile: pins esbuild and markdown-it at the versions the page was built with", () => {
  const pkg = JSON.parse(read("package.json"));
  const lock = JSON.parse(read("package-lock.json"));
  for (const name of ["esbuild", "markdown-it"]) {
    assert.equal(lock.packages[`node_modules/${name}`].version, pkg.devDependencies[name], name);
    assert.match(pkg.devDependencies[name], /^\d+\.\d+\.\d+$/, `${name}: an exact version`);
  }
});

test("panel.html: one skeleton — a page, not a skeleton folded into the bundle", () => {
  // The build inlines the bundle with String.replace, and a string replacement
  // would expand the bundle's own $-patterns into skeleton text, so the guard
  // is structural: the skeleton's markers appear exactly once, and the
  // bundle carries none of them.
  const occurrences = (needle) => page.split(needle).length - 1;
  assert.equal(occurrences("<!doctype html>"), 1);
  assert.equal(occurrences('id="root"'), 1);
  assert.equal(occurrences("<!-- bundle -->"), 0, "the build placeholder is gone");
});

test("panel.html: the inline script parses as a classic script", () => {
  const start = page.indexOf("<script>") + "<script>".length;
  const end = page.lastIndexOf("</script>");
  assert.ok(start > "<script>".length - 1 && end > start, "the page carries an inline script");
  // markdown-it's own "<!--" and "-->" string literals sit inside the script;
  // per HTML they leave the tokenizer's script-data-escaped state before the
  // real "</script>" ends it, and the parse here is the check.
  assert.doesNotThrow(
    () => new vm.Script(page.slice(start, end), { filename: "bonsai/panel.html (inline)" }),
    "parses as a classic script: no top-level import or export, no expanded skeleton",
  );
  assert.doesNotMatch(page.slice(start, end), /^\s*(import|export)\s/m);
});

test("panel.html: a link opens through the host, never through window.open", () => {
  // The frame's sandbox has no allow-popups, so window.open is refused in
  // silence; an http(s) link goes to the host as ui/open-link instead.
  assert.ok(page.includes('"ui/open-link"'), "the page sends ui/open-link");
  assert.equal(page.includes("window.open("), false, "the page never calls window.open");
});
