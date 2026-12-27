#!/bin/sh
# Runs <repo root>/scripts/verify.sh from that root and prints two lines: the exit status, the summary line.
# Usage: run-verify.sh <repo root>
repo=$1
out=$(mktemp)
trap 'rm -f "$out"' EXIT
if (cd "$repo" && sh scripts/verify.sh) > "$out" 2>&1; then status=0; else status=$?; fi
echo "exit $status"
grep '^verify\.sh: gofmt .* · ' "$out"
