#!/bin/sh
set -eu
dir=${1:?usage: sh check-wording.sh <directory>}
exec python3 - "$(dirname "$0")/rows.tsv" "$dir" <<'PY'
import pathlib, re, sys

rows_path, root = sys.argv[1], pathlib.Path(sys.argv[2])
# Whitespace runs are collapsed on both sides: some source files wrap their
# lines, and rows.tsv holds whole sentences.
norm = lambda s: re.sub(r"\s+", " ", s).strip()
rows = [line.split("\t") for line in pathlib.Path(rows_path).read_text(encoding="utf-8").splitlines() if line]
problems = []
for n, (rel, before, after) in enumerate(rows, 1):
    text = (root / rel).read_text(encoding="utf-8")
    found = text.count(after)
    if found != 1:
        problems.append(f"{rel}: row {n}: new text found {found} times, want 1")
    if norm(before) in norm(text):
        problems.append(f"{rel}: row {n}: former text still present")
for problem in problems:
    print("check-wording: " + problem)
if problems:
    print(f"check-wording: {len(problems)} problems in {len(rows)} rows")
    sys.exit(1)
print(f"check-wording: {len(rows)} rows ok")
PY
