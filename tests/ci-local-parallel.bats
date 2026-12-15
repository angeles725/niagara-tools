#!/usr/bin/env bats
# ci-local-parallel.bats — `ci-local.sh --changed` runs the independent tree gates at the same time, each with its own
# output file, and prints them in table order with the exit codes kept (#1567 F1). The gates here rendezvous through
# files, so a serial run fails them instead of merely being slow: no timing is asserted.

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  LIB="${LIBDIR:-$ROOT/scripts/lib}"
  T="$BATS_TEST_TMPDIR"
  mkdir -p "$T/root" "$T/w"
}

# rendezvous <mine> <other>: write <mine>, wait up to 20 s for <other>; exit 1 when it never shows up.
rendezvous() {
  # shellcheck disable=SC2016  # the loop is the command a gate runs later: its $(seq) and $i expand there, not here
  printf 'touch %s/%s; for i in $(seq 1 100); do [ -f %s/%s ] && exit 0; sleep 0.2; done; echo never-met; exit 1' "$T" "$1" "$T" "$2"
}

# plan_probe <jobs> <row>...: (the ci.yml steps sa and sb are in the probe: step:sa exits 2, step:sb exits 3) write the plan (one `gate` row per argument: name|mode|command), start and collect.
plan_probe() {
  local jobs="$1" row; shift
  : > "$T/w/changed.plan"
  for row in "$@"; do
    IFS='|' read -r name mode cmd <<< "$row"
    printf 'gate\t%s\t%s\t%s\n' "$name" "$mode" "$cmd" >> "$T/w/changed.plan"
  done
  run bash -c '
    set -euo pipefail
    ROOT="$1" WORK="$2" RANGE="" JOBS="$3" CHANGED_FAILED=0
    NAMES=(sa sb) BODIES=("echo out-one; echo \$RUNNER_TEMP > $5/rt1; exit 2" "echo out-two; echo \$RUNNER_TEMP > $5/rt2; exit 3")
    . "$4/ci-local-gates.sh"
    gates_start
    gates_collect
    echo "failed=$CHANGED_FAILED"' _ "$T/root" "$T/w" "$jobs" "$LIB" "$T"
}

@test "PG1: two independent gates run at the same time (each waits for the other)" {
  plan_probe 3 "gate a|hard|$(rendezvous a b)" "gate b|hard|$(rendezvous b a)"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS gate a ("*"s)"* ]]
  [[ "$output" == *"PASS gate b ("*"s)"* ]]
  [[ "$output" == *"failed=0"* ]]
}

@test "PG2: -j 1 runs the gates one at a time (the rendezvous gates fail)" {
  plan_probe 1 "gate a|hard|$(rendezvous a b)" "gate b|hard|$(rendezvous b a)"
  [ "$status" -eq 0 ]
  [[ "$output" == *"FAIL gate a (exit 1, "*"s)"* ]]
  [[ "$output" == *"failed="* ]]
  [[ "$output" != *"failed=0"* ]]
}

@test "PG3: the output is in table order whichever gate ends first, and each gate's lines stay together" {
  plan_probe 3 "slow first|hard|sleep 2; echo from-slow" "fast second|hard|echo from-fast; exit 4" "third|soft|exit 1"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "== slow first" ]
  [[ "${lines[1]}" =~ ^PASS\ slow\ first\ \([0-9]+s\)$ ]]
  [ "${lines[2]}" = "== fast second" ]
  [ "${lines[3]}" = "from-fast" ]
  [[ "${lines[4]}" =~ ^FAIL\ fast\ second\ \(exit\ 4,\ [0-9]+s\)$ ]]
  [ "${lines[5]}" = "== third" ]
  [[ "${lines[6]}" =~ ^WARN\ third\ \(exit\ 1,\ [0-9]+s\)$ ]]
  [ "${lines[7]}" = "failed=1" ]
}

@test "PG4: each gate has its own output file and its own RUNNER_TEMP, and the failures are all counted" {
  plan_probe 3 "one|hard|step:sa" "two|hard|step:sb"
  [ "$status" -eq 0 ]
  [ "$(cat "$T/w/gates/1.out")" = "out-one" ]
  [ "$(cat "$T/w/gates/2.out")" = "out-two" ]
  [ "$(cat "$T/rt1")" != "$(cat "$T/rt2")" ]
  [[ "$output" == *"failed=2"* ]]
}
