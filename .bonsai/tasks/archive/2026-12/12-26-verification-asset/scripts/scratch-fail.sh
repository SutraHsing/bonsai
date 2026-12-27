#!/bin/sh
# Checks scripts/verify.sh on a throwaway module shaped like the repository, with one unformatted Go
# file and no node on PATH: every check still runs, the failing one is reported, the exit is non-zero,
# the skip is named. Usage: scratch-fail.sh <repo root>
# Prints three lines: the exit status, the script's summary line, the number of headings.
set -eu
repo=$1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mod="$tmp/mod"
mkdir -p "$mod/scripts/release" "$mod/cmd/x" "$mod/internal/y" "$mod/npm/test"
printf 'module scratch\n\ngo 1.25\n' > "$mod/go.mod"
printf 'package x\n\nfunc F()  {}\n' > "$mod/cmd/x/x.go"
printf 'package y\n' > "$mod/internal/y/y.go"
printf 'package main\n\nfunc main() {}\n' > "$mod/scripts/release/main.go"
printf 'import test from "node:test";\nimport assert from "node:assert";\ntest("ok", () => { assert.equal(1, 1); });\n' > "$mod/npm/test/a.test.mjs"
cp "$repo/scripts/verify.sh" "$mod/scripts/verify.sh"
# A PATH without node: only the Go toolchain and the system binaries.
# The if matters: under set -e a failing command inside $(...) would end this script here.
if out=$(cd "$mod" && PATH="$(dirname "$(command -v go)"):/usr/bin:/bin" sh scripts/verify.sh 2>&1); then
  status=0
else
  status=$?
fi
echo "exit $status"
printf '%s\n' "$out" | grep '^verify\.sh: gofmt '
echo "headings: $(printf '%s\n' "$out" | grep -c '^== ')"
