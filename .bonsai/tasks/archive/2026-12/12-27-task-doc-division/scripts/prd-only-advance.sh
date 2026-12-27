#!/bin/sh
# Builds bonsai from the repository named as the first argument and runs
# `bonsai task advance` in a throwaway repository on three planning tasks:
# one holding only prd.md with a ref, one with no prd.md, one whose prd.md
# holds no ref. Prints one line per task, then a closing verdict, and exits
# 0 only when all three behave as the redivided documents require.
set -u

repo=${1:?usage: prd-only-advance.sh <repository>}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bonsai="$work/bonsai"
if ! go build -C "$repo" -o "$bonsai" ./cmd/bonsai; then
  echo "prd-only-advance: build failed"
  exit 2
fi

scratch="$work/scratch"
mkdir -p "$scratch/.bonsai"
git -C "$scratch" init -q -b main
echo "# scratch" >"$scratch/README.md"
git -C "$scratch" add README.md
git -C "$scratch" -c user.name=scratch -c user.email=scratch@example.invalid commit -q -m scratch

# new opens a planning task in the scratch repository and prints its directory name.
new() {
  (cd "$scratch" && "$bonsai" task new "$1" "$2" >/dev/null) || return 1
  ls "$scratch/.bonsai/tasks" | grep -- "-$1\$"
}

# advance runs `bonsai task advance` on one task and prints what became of it:
# `-> coding` when the gate let it through, otherwise the gate's reason.
advance() {
  out=$(cd "$scratch" && "$bonsai" task advance "$1" 2>&1)
  status=$?
  if [ "$status" -eq 0 ] && printf '%s\n' "$out" | grep -q -- '-> coding'; then
    printf '%s\n' "$out" | grep -o -- '-> coding'
  else
    printf '%s\n' "$out" | grep -o 'gate failed: .*' || printf 'unexpected: %s\n' "$out"
  fi
}

verdict=ok
expect() { # label, task dir, wanted output
  got=$(advance "$2")
  echo "$1: $got"
  [ "$got" = "$3" ] || verdict=FAIL
}

dir=$(new onlyprd "Only prd.md") || { echo "prd-only-advance: task new failed"; exit 2; }
printf '# PRD\n\n```ref\n{"ref": "README.md"}\n```\n' >"$scratch/.bonsai/tasks/$dir/prd.md"
expect "only prd.md" "$dir" "-> coding"

dir=$(new noprd "No prd.md") || { echo "prd-only-advance: task new failed"; exit 2; }
printf '# Implement\n\n```ref\n{"ref": "README.md"}\n```\n' >"$scratch/.bonsai/tasks/$dir/implement.md"
expect "no prd.md" "$dir" "gate failed: missing prd.md"

dir=$(new norefs "No refs") || { echo "prd-only-advance: task new failed"; exit 2; }
printf '# PRD\n' >"$scratch/.bonsai/tasks/$dir/prd.md"
expect "no refs" "$dir" "gate failed: no refs in the task docs"

echo "prd-only-advance: $verdict"
[ "$verdict" = ok ]
