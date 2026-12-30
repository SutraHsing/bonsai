#!/bin/sh
# This script runs the checks that CI's test job runs, so the checks exist in one place.
# CI calls this script, and the task docs name it as the first acceptance criterion.
# A failed check does not stop the ones after it; the last line summarises all six.
gofmt=ok; vet=ok; build=ok; test=ok; npm=ok; ext=ok
echo "== gofmt =="
out=$(gofmt -l cmd internal scripts 2>&1) || gofmt=FAIL
if [ -n "$out" ]; then echo "$out"; gofmt=FAIL; else echo "verify.sh: gofmt ok"; fi
echo "== go vet ./... =="
if go vet ./...; then echo "verify.sh: go vet ok"; else vet=FAIL; echo "verify.sh: go vet FAIL"; fi
echo "== go build ./... =="
if go build ./...; then echo "verify.sh: go build ok"; else build=FAIL; echo "verify.sh: go build FAIL"; fi
echo "== go test -count=1 ./... =="
if go test -count=1 ./...; then echo "verify.sh: go test ok"; else test=FAIL; echo "verify.sh: go test FAIL"; fi
echo "== npm tests =="
if command -v node >/dev/null 2>&1; then
  if node --test "npm/test/*.test.mjs"; then echo "verify.sh: npm tests ok"; else npm=FAIL; echo "verify.sh: npm tests FAIL"; fi
else
  npm='skipped (node not found)'
  echo "verify.sh: npm tests skipped, node not found"
fi
echo "== extension tests =="
# The five files are named one by one: a glob with no match would let
# node --test pass with nothing run. They need node and go, not node_modules:
# the service and launcher tests build the bonsai binary into a temporary
# directory and put it first on the child's PATH.
if command -v node >/dev/null 2>&1; then
  if node --test extensions/shared/test/view.test.mjs extensions/zcode/test/launcher.test.mjs extensions/zcode/test/manifest.test.mjs extensions/openchamber/test/service.test.mjs extensions/openchamber/test/manifest.test.mjs; then echo "verify.sh: extension tests ok"; else ext=FAIL; echo "verify.sh: extension tests FAIL"; fi
else
  ext='skipped (node not found)'
  echo "verify.sh: extension tests skipped, node not found"
fi
echo "verify.sh: gofmt $gofmt · go vet $vet · go build $build · go test $test · npm tests $npm · extension tests $ext"
case "$gofmt $vet $build $test $npm $ext" in
  'ok ok ok ok ok ok' | 'ok ok ok ok skipped (node not found) skipped (node not found)') exit 0 ;;
  *) exit 1 ;;
esac
