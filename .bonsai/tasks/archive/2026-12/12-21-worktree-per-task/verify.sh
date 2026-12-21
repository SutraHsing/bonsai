#!/bin/sh
# Black-box check of `bonsai task advance --worktree` for task 12-21-worktree-per-task
# (PRD acceptance 3, 4, 5, 6 and 9).
#
# Usage: sh verify.sh [<binary under test>]      default: /tmp/bonsai-verify
#
# Run it as ONE command. It keeps state in shell variables and in its current
# directory, and neither survives between separate shell calls. Everything
# happens inside a fresh temporary git repository, removed on exit; nothing is
# written to the repository the script is started from.
set -eu

B=${1:-/tmp/bonsai-verify}
[ -x "$B" ] || { echo "usage: sh verify.sh <binary under test>" >&2; exit 2; }
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
c() { git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }
fail() { echo "FAIL: $*" >&2; exit 1; }
# has FILE NEEDLE / lacks FILE NEEDLE
has() { grep -qF -- "$2" "$1" || fail "$1 lacks: $2"; }
lacks() { ! grep -qF -- "$2" "$1" || fail "$1 has: $2"; }
# refuses REASON ARGS... : `bonsai task advance ARGS...` exits non-zero, saying REASON
refuses() {
	reason=$1
	shift
	if "$B" task advance "$@" > "$T/out" 2>&1; then fail "advance $* succeeded; want a refusal"; fi
	has "$T/out" "$reason"
}
# gate_files NAME : the two files the planning gate asks of a task
gate_files() {
	printf '# PRD\n{"ref": "README.md"}\n' > ".bonsai/tasks/$1/prd.md"
	printf '# Implement\n' > ".bonsai/tasks/$1/implement.md"
}

git -c init.defaultBranch=main init -q "$T/repo"
cd "$T/repo"
mkdir .bonsai
c commit -q --allow-empty -m init
echo readme > README.md
c add README.md
c commit -qm readme
N=$(basename "$(pwd)")

# --- 3: a linked worktree is verified and recorded
"$B" task new demo Demo > /dev/null
D=$(basename "$(ls -d .bonsai/tasks/*-demo)")
gate_files "$D"
W="../$N-worktrees/$D"
git worktree add -q -b demo "$W" main
out=$("$B" task advance --worktree "$W" demo) || fail "advance --worktree failed"
[ "$out" = "$D -> coding
base: $(git -C "$W" rev-parse HEAD) on demo
worktree: $W" ] || fail "advance printed: $out"
has ".bonsai/tasks/$D/task.json" "\"worktree\": \"$W\""
[ "$(git branch --show-current)" = main ] || fail "the main checkout left main"
case $("$B" task status demo) in *"Worktree: $W"*) ;; *) fail "status does not name the worktree" ;; esac

# --- 5: a refused path leaves a planning task untouched
"$B" task new demo3 Demo3 > /dev/null
D3=$(basename "$(ls -d .bonsai/tasks/*-demo3)")
gate_files "$D3"
mkdir "$T/plain"
before=$(shasum ".bonsai/tasks/$D3/task.json")
refuses "that is the main checkout" --worktree "$(pwd)" demo3
refuses "not a linked worktree" --worktree "$(pwd)/.bonsai" demo3
refuses "not a linked worktree" --worktree "$T/plain" demo3
refuses "not a directory" --worktree "$T/missing" demo3
# --- the option given with an empty value: a usage error, not the option left out
if "$B" task advance --worktree "" demo3 > "$T/out" 2>&1; then fail "an empty --worktree was accepted"; fi
has "$T/out" "--worktree needs a directory"
[ "$(shasum ".bonsai/tasks/$D3/task.json")" = "$before" ] || fail "task.json changed under a refused advance"
case $("$B" task status demo3) in "Status: planning"*) ;; *) fail "demo3 is not in planning" ;; esac
if "$B" task advance demo3 --worktree "$W" > "$T/out" 2>&1; then fail "an option after the task was accepted"; fi
has "$T/out" "too many arguments"
[ "$(shasum ".bonsai/tasks/$D3/task.json")" = "$before" ] || fail "task.json changed under a refused advance"

# --- 6: recorded only as the task enters coding
refuses "only as a task enters coding" --worktree "$W" demo
case $("$B" task status demo) in "Status: coding"*) ;; *) fail "demo left coding" ;; esac

# --- 4: without the option nothing changes
"$B" task new demo2 Demo2 > /dev/null
D2=$(basename "$(ls -d .bonsai/tasks/*-demo2)")
gate_files "$D2"
case $("$B" task advance demo2) in *"-> coding"*) ;; *) fail "demo2 did not enter coding" ;; esac
lacks ".bonsai/tasks/$D2/task.json" worktree

# --- 9: the archive commit on main, then rebase in the worktree and land
( cd "$W" && echo code > code.txt && c add code.txt && c commit -qm "feat: code" )
"$B" task advance demo > /dev/null
"$B" task advance demo > /dev/null
case $("$B" task advance demo) in *"-> finished"*) ;; *) fail "demo did not finish" ;; esac
M=$(date +%Y-%m)
mkdir -p ".bonsai/tasks/archive/$M"
mv ".bonsai/tasks/$D" ".bonsai/tasks/archive/$M/"
c add ".bonsai/tasks/archive/$M/$D"
c commit -qm "chore(task): archive $D"
[ -z "$(git ls-files ".bonsai/tasks/$D2" ".bonsai/tasks/$D3")" ] || fail "other tasks' directories were staged"
if git merge --ff-only demo > /dev/null 2>&1; then fail "fast-forward succeeded before the rebase"; fi
c -C "$W" rebase main > /dev/null 2>&1
git merge --ff-only demo > /dev/null
[ "$(git log --format=%s -n 2 | sed -n 1p)" = "feat: code" ] || fail "the archive commit is not below the feature commit"
git worktree remove "$W"
git branch -d demo > /dev/null
[ -d ".bonsai/tasks/archive/$M/$D" ] || fail "the archive directory is missing"
rm -rf ".bonsai/tasks/$D2" ".bonsai/tasks/$D3"
[ -z "$(git status --porcelain)" ] || fail "the working tree is not clean"

echo "PASS"
