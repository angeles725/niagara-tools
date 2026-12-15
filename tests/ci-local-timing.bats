#!/usr/bin/env bats
# ci-local-timing.bats — scripts/ci-local.sh prints the seconds each replayed step took and the total (#1496), so a
# wrapper that bounds `git push` (the pre-push hook runs `ci-local.sh --changed`) can be sized from a run.

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  CL="$ROOT/scripts/ci-local.sh"
  FX="$ROOT/tests/fixtures/ci-local"
  TMPDIR_T="$(mktemp -d)"
  mkdir -p "$TMPDIR_T/gocache" "$TMPDIR_T/cg/init.scope"
  printf '16\n' > "$TMPDIR_T/cg/init.scope/pids.current"
  printf '48129\n' > "$TMPDIR_T/cg/init.scope/pids.max"
  export CI_LOCAL_CGROUP_ROOT="$TMPDIR_T/cg"
  export CI_LOCAL_HOST_BUDGET_ARGS="--proc-root $ROOT/tests/fixtures/host-budget/proc --gocache $TMPDIR_T/gocache --disk-pct 100 --disk-min-free 1"
}
teardown() { rm -rf "$TMPDIR_T"; }

@test "CLT1: a replayed step prints its seconds, a failed one too, and the summary the total" {
  run "$CL" --ci-file "$FX/semantics.yml" --cache-dir "$TMPDIR_T/cache" --only 'runs after'
  [ "$status" -eq 0 ]
  [[ "$output" =~ PASS\ runs\ after\ a\ failure\ \([0-9]+s\) ]]
  [[ "$output" =~ ci-local:\ 1\ passed,\ 0\ failed,\ [0-9]+\ skipped,\ total\ [0-9]+s ]]
  run "$CL" --ci-file "$FX/semantics.yml" --cache-dir "$TMPDIR_T/cache" --only 'plain false'
  [ "$status" -eq 1 ]
  [[ "$output" =~ FAIL\ plain\ false\ \(exit\ 1,\ [0-9]+s\) ]]
}

# lib_probe <lib-dir> <body>: the --changed libs sourced on their own (a stand-in repo root and work dir).
lib_probe() {
  run bash -c '
    set -u
    ROOT="$1" WORK="$2" RANGE="" CHANGED_FAILED=0; NAMES=(); BODIES=()
    mkdir -p "$WORK/tree"
    . "$3/ci-local-changed.sh"; . "$3/ci-local-gates.sh"
    eval "$4"
    echo "failed=$CHANGED_FAILED"' _ "$TMPDIR_T/root" "$TMPDIR_T/w" "$1" "$2"
}

@test "CLT2: a gate line ends with its seconds: PASS (Ns), FAIL (exit N, Ns), WARN (exit N, Ns) (#1567 F2)" {
  mkdir -p "$TMPDIR_T/root"
  lib_probe "${LIBDIR:-$ROOT/scripts/lib}" 'gate_run "g ok" hard "sleep 1"; gate_run "g bad" hard "exit 3"; gate_run "g warn" soft "exit 1"; gate_run "g env" hard "no-such-cmd-1567"'
  [ "$status" -eq 0 ]
  [[ "$output" =~ PASS\ g\ ok\ \([1-9][0-9]*s\) ]]
  [[ "$output" =~ FAIL\ g\ bad\ \(exit\ 3,\ [0-9]+s\) ]]
  [[ "$output" =~ WARN\ g\ warn\ \(exit\ 1,\ [0-9]+s\) ]]
  [[ "$output" =~ FAIL\ g\ env\ \(environment:\ command\ not\ found,\ exit\ 127,\ [0-9]+s\) ]]
  [[ "$output" == *"failed=2"* ]]
}

@test "CLT3: a lint check line (shellcheck, gofmt, bats lints) ends with its seconds too (#1567 F2)" {
  mkdir -p "$TMPDIR_T/root"
  lib_probe "${LIBDIR:-$ROOT/scripts/lib}" 'changed_check "c ok" sleep 1; changed_check "c bad" bash -c "exit 2"'
  [ "$status" -eq 0 ]
  [[ "$output" =~ PASS\ c\ ok\ \([1-9][0-9]*s\) ]]
  [[ "$output" =~ FAIL\ c\ bad\ \(exit\ 2,\ [0-9]+s\) ]]
  [[ "$output" == *"failed=1"* ]]
}
