#!/usr/bin/env bats
# claude-md-ng-deploy.bats — the agent guide CLAUDE.md states what the shipped ng-deploy does (#1499).
# usage.txt (go/internal/ngdeploy, what `ng-deploy.sh --help` prints) is the source of the options, the modes and the
# order; the guide links to it and may not contradict it.
# shellcheck disable=SC2016,SC2013 # the single-quoted strings are literal markdown (backticks) and the loops read words on purpose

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

@test "CMD5: the agent guide and docs/ carry no Windows or home-directory user path (#1504)" {
  # lint-machine-default-path.sh scans *.java, rc *.js and *.properties only, so the same path rule runs here over the
  # markdown: /home/<name>, /Users/<name>, /mnt/<drive>/Users/<name> and <drive>:\Users\<name> with a real name.
  # A placeholder (<user>) and a bare ellipsis are not rows.
  run grep -rniE '(/home/(([a-z0-9._-]+)/|[a-z0-9._-]+$)|/Users/[A-Za-z0-9._-]|[A-Za-z]:\\Users\\[A-Za-z0-9._-])' "$GUIDE" "$ROOT/docs"
  [ "$status" -eq 1 ] || { echo "$output" >&2; false; }
}

@test "CMD6: the example commands of the knowledge base use the placeholders <module>, <user> and <brand>" {
  grep -qF '/mnt/c/Users/<user>/Niagara4.13/<brand>' "$ROOT/docs/knowledge-base/wsl-build-gotchas.md"
  grep -qF ':<module>-rt:slotomatic' "$ROOT/docs/knowledge-base/slotomatic.md"
  grep -qF '<module>-ux' "$ROOT/docs/knowledge-base/hot-reload-rules.md"
  grep -qF 'project: "<client-project>"' "$GUIDE"
}
