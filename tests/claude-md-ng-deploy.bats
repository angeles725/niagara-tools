#!/usr/bin/env bats
# claude-md-ng-deploy.bats — the agent guide CLAUDE.md states what the shipped ng-deploy does (#1499).
# usage.txt (go/internal/ngdeploy, what `ng-deploy.sh --help` prints) is the source of the options, the modes and the
# order; the guide links to it and may not contradict it.

ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
USAGE="$ROOT/go/internal/ngdeploy/usage.txt"
GUIDE="$ROOT/CLAUDE.md"

@test "CMD1: every --option CLAUDE.md names is one usage.txt lists (or scripts/ci-local.sh, which the guide also names)" {
  missing=""
  for opt in $(grep -oE -- '--[a-z][a-z-]*' "$GUIDE" | sort -u); do
    grep -qF -- "$opt" "$USAGE" || grep -qF -- "$opt" "$ROOT/scripts/ci-local.sh" || missing="$missing $opt"
  done
  [ -z "$missing" ] || { echo "not in usage.txt:$missing" >&2; false; }
}

@test "CMD2: the three flags the guide had wrong: --no-backup gates nothing, --i-know-what-im-doing is a no-op, the gate runs in modes A, C and D" {
  grep -qF -- '--i-know-what-im-doing   Accepted no-op' "$USAGE"
  grep -qF -- 'No companion flag required' "$USAGE"
  grep -qF -- 'default: on for mode A/C/D' "$USAGE"
  flat="$(tr '\n' ' ' < "$GUIDE" | tr -s ' ')"
  [[ "$flat" != *'`--no-backup` requires'* ]]
  [[ "$flat" == *'`--i-know-what-im-doing` is an accepted no-op'* ]]
  [[ "$flat" == *'gate runs by default on modes A, C and D'* ]]
  [[ "$flat" == *'| D |'* ]]
}

@test "CMD3: the guide gives the order of go/internal/ngdeploy (build, prechecks, verify, gate, backup, copy), not backup first" {
  flat="$(tr '\n' ' ' < "$GUIDE" | tr -s ' ')"
  [[ "$flat" != *'backup → build → copy → verify'* ]]
  [[ "$flat" == *'build → prechecks → verify → gate → backup → copy'* ]]
  # the order is the one of the phases table
  phases="$(awk '/^var phases/{f=1;next} f&&/^}/{exit} f' "$ROOT/go/internal/ngdeploy/command.go" | sed -E 's/^[[:space:]]*\(\*deploy\)\.//; s/,$//' | tr '\n' ' ')"
  [[ "$phases" == *'build precheckVersion'*'precheckSchema verify gate'*'backup copyJars'* ]]
}

@test "CMD4: the test and version instructions match a launcher whose logic is Go" {
  flat="$(tr '\n' ' ' < "$GUIDE" | tr -s ' ')"
  [[ "$flat" == *'go test ./internal/ngdeploy'* ]]
  [[ "$flat" != *'Do NOT edit `SCRIPT_VERSION`'* ]]
  [[ "$flat" == *'reads `VERSION` at runtime'* ]]
  [[ "$flat" != *'unzip -p ... | grep -c'* ]]
  [[ "$flat" == *'go/internal/ngdeploy/verify.go'* ]]
  [ -f "$ROOT/go/internal/ngdeploy/verify.go" ]
}
