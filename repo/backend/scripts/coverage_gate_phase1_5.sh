#!/bin/sh
set -eu

THRESHOLD="${THRESHOLD:-90}"
COVER_PROFILE="coverage_phase1_5.out"
COVER_FUNC_FILE="coverage_phase1_5.func.txt"

echo "Running Phase 1-5 critical coverage checks..."
go test ./internal/auth ./internal/recruitment -coverprofile="$COVER_PROFILE" >/tmp/go-test-coverage.log
cat /tmp/go-test-coverage.log

go tool cover -func="$COVER_PROFILE" >"$COVER_FUNC_FILE"

critical_functions="
BuildMenus
extractData
scoreCandidateAgainstPosition
compareSkills
profileSimilarity
educationRank
clamp
maskValue
hashValue
max
"

sum="0"
count=0
echo "Critical function coverage:"
for fn in $critical_functions; do
  pct_raw="$(awk -v fn="$fn" '$(NF-1)==fn {print $NF; found=1} END {if(!found) exit 1}' "$COVER_FUNC_FILE" || true)"
  if [ -z "${pct_raw}" ]; then
    echo "  - $fn: missing from coverage report"
    exit 1
  fi
  pct="${pct_raw%\%}"
  echo "  - $fn: ${pct}%"
  sum="$(awk -v a="$sum" -v b="$pct" 'BEGIN {printf "%.4f", a + b}')"
  count=$((count + 1))
done

avg="$(awk -v s="$sum" -v c="$count" 'BEGIN {if (c == 0) {print "0.0"} else {printf "%.1f", s / c}}')"
echo "Critical average coverage: ${avg}% (threshold: ${THRESHOLD}%)"

if awk -v avg="$avg" -v threshold="$THRESHOLD" 'BEGIN {exit !(avg >= threshold)}'; then
  echo "PASS: Phase 1-5 critical coverage gate satisfied."
else
  echo "FAIL: Phase 1-5 critical coverage is below threshold."
  exit 1
fi

