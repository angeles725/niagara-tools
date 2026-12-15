#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
# runtime-lab.bats — go/cmd/runtime-lab, the runner of build-n4-module-kit/labs: the dry-run plan and the refusals of a
# real run, through the built binary. No station is contacted: a refusal comes before any process starts, and the one
# real run here selects only the two checklist experiments, which never start n4call. The run against the fake station
# (the four experiments, the report files, the cleanup) is go/internal/runtimelab's own test suite.

bats_require_minimum_version 1.5.0 # run --separate-stderr

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  RL_BIN="$(go_tool_bin "$ROOT/go" runtime-lab)"
  export RL_BIN
}

setup() {
  OUT="$BATS_TEST_TMPDIR/report"
  # a station URL that cannot resolve and tools that are never started: --n4call and --mcp-n4 only need to exist
  ARGS=(--run --station LabStation --url https://station.invalid --i-understand-this-writes
        --n4call /bin/true --mcp-n4 /bin/true --out "$OUT")
  export MCP_N4_USER=u MCP_N4_PASSWORD=p
}

@test "RL1: with no option it prints the plan for the six experiments, contacts nothing and writes nothing" {
  run --separate-stderr "$RL_BIN" --out "$OUT"
  [ "$status" -eq 0 ]
  [ -z "$stderr" ]
  for n in 1 2 3 4 5 6; do [[ "$output" == *"LAB-2026-12-14-$n"* ]]; done
  [[ "$output" == *"dry run: nothing was contacted or written"* ]]
  [[ "$output" == *"write scope: station:|slot:/RuntimeLab"* ]]
  [ ! -e "$OUT" ]
}

@test "RL2: the plan says that experiments 4 and 6 are an operator checklist, not a run" {
  run "$RL_BIN"
  [ "$status" -eq 0 ]
  [[ "$output" == *"LAB-2026-12-14-4  fan-out cost per browser: operator checklist"* ]]
  [[ "$output" == *"LAB-2026-12-14-6  -doc help in the web profile: operator checklist"* ]]
}

@test "RL3: --run without --i-understand-this-writes is refused (exit 4) and nothing is written" {
  args=()
  for a in "${ARGS[@]}"; do [ "$a" = --i-understand-this-writes ] || args+=("$a"); done
  run --separate-stderr "$RL_BIN" "${args[@]}"
  [ "$status" -eq 4 ]
  [ -z "$output" ]
  [[ "$stderr" == *"refused: a real run needs --i-understand-this-writes"* ]]
  [ ! -e "$OUT" ]
}

@test "RL4: a station whose name does not say lab, test or prueba is refused unless --allow-station is given" {
  args=("${ARGS[@]/LabStation/Plant1}")
  run --separate-stderr "$RL_BIN" "${args[@]}"
  [ "$status" -eq 4 ]
  [[ "$stderr" == *"station Plant1 does not look like a lab station"* ]]
  [ ! -e "$OUT" ]
  run "$RL_BIN" "${args[@]}" --allow-station --only 4
  [ "$status" -eq 0 ]
}

@test "RL5: a real run of the two checklist experiments writes the checklist and the summary, not a station call" {
  run "$RL_BIN" "${ARGS[@]}" --only 4 --only 6
  [ "$status" -eq 0 ]
  [[ "$output" == *"LAB-2026-12-14-4  checklist"* ]]
  [ -s "$OUT/checklist.md" ]
  grep -q 'jcmd <pid> GC.heap_info' "$OUT/checklist.md"
  grep -q '"end_state": "not contacted"' "$OUT/summary.json"
}

@test "RL6: usage errors are exit 2 and --help is exit 0" {
  run "$RL_BIN" --run --dry-run
  [ "$status" -eq 2 ]
  run "$RL_BIN" --only 9
  [ "$status" -eq 2 ]
  run "$RL_BIN" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"--i-understand-this-writes"* ]]
}
