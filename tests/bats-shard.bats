#!/usr/bin/env bats
# BS: scripts/bats-shard.sh splits tests/*.bats into N CI shards. Files in the weight table are placed
# greedily longest-first onto the lightest shard; unlisted files go round-robin by sorted name. Every
# file must land in exactly one shard (a new file can never be silently skipped), and the split must be
# deterministic. These tests drive the script against a scratch tests dir plus a scratch weight table.

bats_require_minimum_version 1.5.0 # run --separate-stderr (BS12)

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  SHARD="$REPO/scripts/bats-shard.sh"
  T="$BATS_TEST_TMPDIR/tests"
  W="$BATS_TEST_TMPDIR/weights"
  mkdir -p "$T"
  for f in a b c d e f g; do : > "$T/$f.bats"; done
  : > "$T/notes.txt"
  printf '%s\n' '# seconds file' '10 a.bats' '6 b.bats' '5 c.bats' '1 d.bats' '9 gone.bats' > "$W"
}

# all_shards COUNT — print every shard's list, one file per line.
all_shards() {
  local i
  for ((i = 1; i <= $1; i++)); do "$SHARD" --dir "$T" --weights "$W" "$i" "$1" || return; done
}

@test "BS1: the shards partition the .bats files exactly (2 and 3 shards)" {
  # Mutation: BS1 -- skipping the round-robin pass drops every unlisted file from all shards
  local n
  for n in 2 3; do
    run all_shards "$n"
    [ "$status" -eq 0 ]
    [ "$(printf '%s\n' "$output" | sort)" = "$(printf '%s\n' "$T"/*.bats | sort)" ]
    [ -z "$(printf '%s\n' "$output" | sort | uniq -d)" ]
  done
}

@test "BS2: weighted files go longest-first onto the lightest shard" {
  # a=10 -> s1; b=6 -> s2; c=5 -> s2 (6<10); d=1 -> s1 (10<11); unlisted e,f,g round-robin s1,s2,s1.
  run "$SHARD" --dir "$T" --weights "$W" 1 2
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf '%s\n' "$T/a.bats" "$T/d.bats" "$T/e.bats" "$T/g.bats")" ]
  run "$SHARD" --dir "$T" --weights "$W" 2 2
  [ "$output" = "$(printf '%s\n' "$T/b.bats" "$T/c.bats" "$T/f.bats")" ]
}

@test "BS3: the split is deterministic (repeat runs and file creation order do not change it)" {
  local first
  first="$(all_shards 2)"
  [ "$(all_shards 2)" = "$first" ]
  rm "$T"/*.bats
  for f in g f e d c b a; do : > "$T/$f.bats"; done
  [ "$(all_shards 2)" = "$first" ]
}

@test "BS4: a file missing from the weight table still lands in exactly one shard" {
  : > "$T/zz-new.bats"
  run all_shards 2
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c '/zz-new\.bats$')" -eq 1 ]
}

@test "BS5: --check passes for the real tests dir and the generated weight table (tests/shard-weights.txt)" {
  run "$SHARD" --check 2
  [ "$status" -eq 0 ]
  [[ "$output" == PASS* ]]
  # the union of the two shards is exactly tests/*.bats, each file once
  [ "$(cd "$REPO" && for i in 1 2; do "$SHARD" "$i" 2; done | sort)" = "$(cd "$REPO" && printf '%s\n' tests/*.bats | sort)" ]
}

@test "BS6: a bad shard index or count is a usage error (exit 2)" {
  for args in "0 2" "3 2" "1 0" "x 2" "1"; do
    # shellcheck disable=SC2086
    run "$SHARD" --dir "$T" --weights "$W" $args
    [ "$status" -eq 2 ]
  done
}

@test "BS7: a tests dir with no .bats files is an environment error (exit 3)" {
  rm "$T"/*.bats
  run "$SHARD" --dir "$T" --weights "$W" 1 2
  [ "$status" -eq 3 ]
}

@test "BS8: a shard lists its weighted files heaviest first, so bats -j starts the longest at once" {
  # Mutation: BS8 -- printing rows in name order starts the 50 s file last in shard 1
  printf '%s\n' '50 g.bats' '10 a.bats' '6 b.bats' > "$W"
  run "$SHARD" --dir "$T" --weights "$W" 1 2
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "$T/g.bats" ]
  run "$SHARD" --dir "$T" --weights "$W" 2 2
  [ "${lines[0]}" = "$T/a.bats" ]
  [ "${lines[1]}" = "$T/b.bats" ]
}

@test "BS9: ci.yml's bats job runs one job per shard through bats-shard.sh, and a failing shard fails the workflow" {
  # Mutation: BS9 -- a matrix of three shards under a `--check 2` default splits the suite two ways in CI and three ways in a local replay
  local ci="$REPO/.github/workflows/ci.yml" job n
  job="$(awk '/^  bats:$/ { on = 1; next } on && /^  [a-z0-9-]+:$/ { exit } on' "$ci")"
  n="$(sed -nE 's/^ +shard: \[(.*)\]$/\1/p' <<<"$job")"
  [ "$n" = "1, 2" ]
  # shellcheck disable=SC2016  # the patterns are literal ci.yml text, never expanded
  local pins=('strategy.job-total' '${SHARDS:-2}' 'scripts/bats-shard.sh --check' 'scripts/bats-shard.sh "$SHARD" "$SHARDS"')
  local pin
  for pin in "${pins[@]}"; do [[ "$job" == *"$pin"* ]] || { echo "ci.yml bats job lacks: $pin"; return 1; }; done
  # fail-fast is off so both shards report, but neither step nor job may swallow a failure
  [[ "$job" == *'fail-fast: false'* ]]
  [[ "$job" != *continue-on-error* ]]
  # every shard job sets up Java 8 (run-pure-test.sh) and keeps the global skip gate
  [[ "$job" == *'java-version: '*8* ]]
  [[ "$job" == *'scripts/check-bats-skips.sh'* ]]
}

@test "BS10: --check exits 1 and names a file the shard listing loses (a name with a space), nothing else" {
  # Mutation: BS10 -- dropping the exit 1 of the failure branch lets a file in no shard pass the CI check
  : > "$T/has space.bats"
  run "$SHARD" --dir "$T" --weights "$W" --check 2
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL bats-shard in no shard: has space.bats" ]
}

@test "BS11: --check exits 1 and names an empty shard (more shards than files, issue #981)" {
  # Mutation: BS11 -- not checking each shard for files lets a CI job start with nothing to run
  rm "$T"/*.bats
  : > "$T/only.bats"
  run "$SHARD" --dir "$T" --weights "$W" --check 2
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL bats-shard empty shard: 2" ]
  run "$SHARD" --dir "$T" --weights "$W" --check 1
  [ "$status" -eq 0 ]
}

@test "BS12: with no --weights the table is DIR/shard-weights.txt: it decides the split, silently" {
  cp "$W" "$T/shard-weights.txt"
  run --separate-stderr "$SHARD" --dir "$T" 1 2
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf '%s\n' "$T/a.bats" "$T/d.bats" "$T/e.bats" "$T/g.bats")" ]
  [ -z "$stderr" ]
}

@test "BS13: with no table at all every file goes round-robin, one NOTE on stderr, and the shards still partition" {
  # Mutation: BS13 -- a missing table that is an error makes a fresh checkout unable to shard
  run --separate-stderr "$SHARD" --dir "$T" 1 2
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf '%s\n' "$T/a.bats" "$T/c.bats" "$T/e.bats" "$T/g.bats")" ]
  [ "$stderr" = "bats-shard: NOTE no weight table $T/shard-weights.txt: every file is placed round-robin; scripts/gen-shard-weights.sh writes one" ]
  run "$SHARD" --dir "$T" --check 2
  [ "$status" -eq 0 ]
}

@test "BS14: hosted suite times keep completion order and raw command text out of the summary" {
  local log="$BATS_TEST_TMPDIR/jobs" formatter="$REPO/scripts/lib/bats-times.awk"
  printf 'Seq\tHost\tStarttime\tJobRuntime\tSend\tReceive\tExitval\tSignal\tCommand\n' > "$log"
  printf '2\t:\t100\t 0.054\t0\t0\t0\t0\tbats-exec-file -x /repo/tests/b.bats /tmp/list\n' >> "$log"
  printf '1\t:\t100\t 1.201\t0\t0\t0\t0\tbats-exec-file -x /repo/tests/a.bats /tmp/list\n' >> "$log"
  run awk -f "$formatter" "$log" - <<< $'tests/a.bats\ntests/b.bats'
  [ "$status" -eq 0 ]
  [ "$output" = $'bats-suite-seconds 1.201 a.bats\nbats-suite-seconds 0.054 b.bats' ]
  local names
  for names in 'tests/a.bats' $'tests/a.bats\r\ntests/b.bats\r' $'tests/b.bats\ntests/a.bats' $'tests/a.bats\ntests/b.bats\ntests/c.bats'; do
    run awk -f "$formatter" "$log" - <<< "$names"
    [ "$status" -eq 1 ]
    [ -z "$output" ]
  done
  # Malformed scheduler rows must not yield even the valid prefix of a report.
  local change
  for change in '1d' '2,3d' '2s/^2/3/' '2s/^2/1/' '2s/0[.]054/-1/' \
      $'2s/0\t0\tbats/1\t0\tbats/' $'2s/0\t0\tbats/0\t15\tbats/' $'2s/\t0\tbats.*//'; do
    sed "$change" "$log" > "$log.bad"
    if cmp -s "$log" "$log.bad"; then echo "no mutation: $change"; return 1; fi
    run awk -f "$formatter" "$log.bad" - <<< $'tests/a.bats\ntests/b.bats'
    [ "$status" -eq 1 ]
    [ -z "$output" ]
  done
}

@test "BS15: hosted timing wraps only the outer scheduler and preserves its status and arguments" {
  local d="$BATS_TEST_TMPDIR" adapter="$REPO/scripts/lib/bats-timed-parallel.sh"
  # Keep the adapter wired into the hosted step, with reporting after the skip gate.
  local log="$d/raw jobs" job
  job=$(awk '/- name: bats \(all unit tests\)/{on=1;next} on&&/^      - /{exit} on' "$REPO/.github/workflows/ci.yml")
  [[ $job == *"BATS_PARALLEL_BINARY_NAME=\"\$PWD/scripts/lib/bats-timed-parallel.sh\""* ]]
  [[ $job == *'check-bats-skips.sh'*'awk -f scripts/lib/bats-times.awk'* ]]
  printf '%s\n' '#!/usr/bin/env bash' '[[ ! -v BATS_PARALLEL_BINARY_NAME && ! -v BATS_SUITE_JOBLOG ]] || exit 2' \
    'printf "%s\n" "$@"' 'exit 7' > "$d/parallel"
  chmod +x "$d/parallel"
  PATH="$d:$PATH" BATS_PARALLEL_BINARY_NAME="$adapter" BATS_SUITE_JOBLOG="$log" \
    run "$adapter" --keep-order --jobs 4 -- 'two words'
  [ "$status" -eq 7 ]
  [ "$output" = $'--joblog\n'"$log"$'\n--keep-order\n--jobs\n4\n--\ntwo words' ]
}

@test "BS16: real Bats files retain TAP and yield one duration per file with GNU Parallel" {
  local log="$BATS_TEST_TMPDIR/times" script="$REPO/scripts/lib/bats-times.awk"
  local files=("$T/b.bats" "$T/a.bats")
  printf '%s\n' '@test "first" { true; }' > "$T/b.bats"
  printf '%s\n' '@test "second" { true; }' > "$T/a.bats"
  run --separate-stderr bats --formatter tap "${files[@]}"
  [ "$status" -eq 0 ]
  [ "$output" = $'1..2\nok 1 first\nok 2 second' ]
  [ -z "$stderr" ]
  # Serial local installs do not require GNU Parallel. CI must exercise both paths.
  if ! command -v parallel >/dev/null; then
    [ "${GITHUB_ACTIONS:-}" != true ]
    return
  fi
  local tap="$output"
  BATS_PARALLEL_BINARY_NAME="$REPO/scripts/lib/bats-timed-parallel.sh" BATS_SUITE_JOBLOG="$log" \
    run --separate-stderr bats -j 2 --no-parallelize-within-files --formatter tap "${files[@]}"
  [ "$status" -eq 0 ]
  [ "$output" = "$tap" ]
  [ -z "$stderr" ]
  run --separate-stderr awk -f "$script" "$log" - <<< $'tests/b.bats\ntests/a.bats'
  [ "$status" -eq 0 ]
  [ -z "$stderr" ]
  [ "${#lines[@]}" -eq 2 ]
  [[ ${lines[0]} =~ ^bats-suite-seconds\ [0-9]+([.][0-9]+)?\ b[.]bats$ ]]
  [[ ${lines[1]} =~ ^bats-suite-seconds\ [0-9]+([.][0-9]+)?\ a[.]bats$ ]]
}
