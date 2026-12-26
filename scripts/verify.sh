#!/bin/sh
# This script runs the checks that CI's test job runs, so the checks exist in one place.
# CI calls this script, and the task docs name it as the first acceptance criterion.
# A failed check does not stop the ones after it; the last line summarises all five.
gofmt=ok; vet=ok; build=ok; test=ok; npm=ok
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
echo "verify.sh: gofmt $gofmt · go vet $vet · go build $build · go test $test · npm tests $npm"
case "$gofmt $vet $build $test $npm" in
  'ok ok ok ok ok' | 'ok ok ok ok skipped (node not found)') exit 0 ;;
  *) exit 1 ;;
esac
