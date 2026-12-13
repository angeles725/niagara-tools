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
