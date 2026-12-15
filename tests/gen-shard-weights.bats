#!/usr/bin/env bats
# gen-shard-weights.bats — scripts/gen-shard-weights.sh (#1550): it writes tests/shard-weights.txt, the table
# scripts/bats-shard.sh balances the CI shards by, from measured durations, and its --check says when the table no
# longer describes tests/*.bats. The check is advisory: WARN lines and exit 0, unless KIT_SHARD_WEIGHTS_STRICT=1.
# The files here are empty scratch files and `bats` is a stub that answers with a junit report; nothing runs a real suite.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  GSW="${GSW:-$REPO/scripts/gen-shard-weights.sh}"
  SHARD="$REPO/scripts/bats-shard.sh"
  T="$BATS_TEST_TMPDIR/tests"
  mkdir -p "$T" "$BATS_TEST_TMPDIR/stub"
  export STUB_ARGS="$BATS_TEST_TMPDIR/stub.args"
  for f in slow mid quick; do : > "$T/$f.bats"; done
  : > "$T/notes.txt"
  # a stub bats: `--version`, else the junit report of the files named (slow.bats 40.5 s, mid.bats 3 s, bad.bats fails)
  cat >"$BATS_TEST_TMPDIR/stub/bats" <<'STUB'
#!/usr/bin/env bash
if [ "${1:-}" = --version ]; then echo "Bats 1.10.0"; exit 0; fi
printf '%s\n' "$*" >"$STUB_ARGS"
bad=0
echo '<testsuites>'
for f in "$@"; do
  case "$f" in
    *slow.bats) t=40.5 n=0 ;; *mid.bats) t=3 n=0 ;; *bad.bats) t=0.2 n=1 bad=1 ;; *.bats) t=0.1 n=0 ;; *) continue ;;
  esac
  printf '<testsuite name="%s" tests="2" failures="%s" errors="0" skipped="0" time="%s">\n</testsuite>\n' \
    "${f##*/}" "$n" "$t"
done
echo '</testsuites>'
exit "$bad"
STUB
  chmod +x "$BATS_TEST_TMPDIR/stub/bats"
}

# table <file> — the data rows of a table, header comments dropped
table() { grep -v '^#' "$1"; }

@test "GSW1: --from-times writes the rows of the files that exist, heaviest first, base names, header on top" {
  printf '%s\n' '# a CI log' '12.5 tests/slow.bats' '3 mid.bats' '3 quick.bats' '40 gone.bats' 'noise' > "$BATS_TEST_TMPDIR/times"
  run "$GSW" --dir "$T" --from-times "$BATS_TEST_TMPDIR/times"
  [ "$status" -eq 0 ]
  [ "$output" = "gen-shard-weights: wrote $T/shard-weights.txt (3 rows)" ]
  [ "$(table "$T/shard-weights.txt")" = "$(printf '%s\n' '12.5 slow.bats' '3 mid.bats' '3 quick.bats')" ]
  [[ "$(head -1 "$T/shard-weights.txt")" == "# generated $(date +%Y-%m-%d) by scripts/gen-shard-weights.sh (from times):"* ]]
}

@test "GSW2: without a report the suite is run once under bats -j 4, and the rows come heaviest first" {
  PATH="$BATS_TEST_TMPDIR/stub:$PATH" run "$GSW" --dir "$T" --out "$BATS_TEST_TMPDIR/w.txt"
  [ "$status" -eq 0 ]
  [ "$output" = "gen-shard-weights: wrote $BATS_TEST_TMPDIR/w.txt (3 rows)" ]
  [ "$(table "$BATS_TEST_TMPDIR/w.txt")" = "$(printf '%s\n' '40.5 slow.bats' '3 mid.bats' '0.1 quick.bats')" ]
  [[ "$(head -1 "$BATS_TEST_TMPDIR/w.txt")" == *"(the suite run once at -j 4, bats 1.10.0)"* ]]
  # one run over every file of DIR; -j 4 only when GNU parallel is there to serve it
  local args; args="$(cat "$STUB_ARGS")"
  [[ "$args" == "--formatter junit "*"$T/mid.bats $T/quick.bats $T/slow.bats" ]]
  if command -v parallel >/dev/null; then [[ "$args" == *"-j 4 --no-parallelize-within-files"* ]]; fi
}

@test "GSW3: --jobs 1 runs the files one at a time; a file with a failing test is written, named, and exit 1" {
  : > "$T/bad.bats"
  PATH="$BATS_TEST_TMPDIR/stub:$PATH" run "$GSW" --dir "$T" --out "$BATS_TEST_TMPDIR/w.txt" --jobs 1
  [ "$status" -eq 1 ]
  [[ "$output" == *"gen-shard-weights: bad.bats has a failing test; its time may be short"* ]]
  [ "$(table "$BATS_TEST_TMPDIR/w.txt" | grep -c 'bad.bats')" -eq 1 ]
  [[ "$(cat "$STUB_ARGS")" != *" -j "* ]]
}

@test "GSW3b: --from-junit reads the suites of a report and ignores files that are not in DIR" {
  printf '%s\n' '<testsuites>' \
    '<testsuite name="tests/slow.bats" tests="1" failures="0" errors="0" skipped="0" time="12.25">' '</testsuite>' \
    '<testsuite name="gone.bats" tests="1" failures="0" errors="0" skipped="0" time="99">' '</testsuite>' \
    '</testsuites>' > "$BATS_TEST_TMPDIR/report.xml"
  run "$GSW" --dir "$T" --out "$BATS_TEST_TMPDIR/w.txt" --from-junit "$BATS_TEST_TMPDIR/report.xml"
  [ "$status" -eq 0 ]
  [ "$(table "$BATS_TEST_TMPDIR/w.txt")" = "12.25 slow.bats" ]
  [[ "$(head -1 "$BATS_TEST_TMPDIR/w.txt")" == *"(from report.xml)"* ]]
}

@test "GSW4: no bats on PATH is exit 3 and writes nothing (a missing tool fails, never skips)" {
  local d="$BATS_TEST_TMPDIR/nobats" t
  mkdir -p "$d"
  for t in bash env dirname sed awk sort find comm wc grep head tr date mktemp rm mkdir cat basename timeout; do
    ln -s "$(command -v "$t")" "$d/$t"
  done
  PATH="$d" run "$GSW" --dir "$T" --out "$BATS_TEST_TMPDIR/w.txt"
  [ "$status" -eq 3 ]
  [ "$output" = "gen-shard-weights: bats is not on PATH" ]
  [ ! -e "$BATS_TEST_TMPDIR/w.txt" ]
}

@test "GSW5: bad arguments are usage (exit 2); an unreadable --from-times or a dir with no .bats is exit 3" {
  run "$GSW" --nope
  [ "$status" -eq 2 ]
  run "$GSW" --dir
  [ "$status" -eq 2 ]
  run "$GSW" --dir "$T" --from-times "$BATS_TEST_TMPDIR/absent"
  [ "$status" -eq 3 ]
  mkdir "$BATS_TEST_TMPDIR/empty"
  run "$GSW" --dir "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
}

@test "GSW6: --check passes a table that describes the files, and bats-shard.sh reads it by default" {
  printf '%s\n' "# generated $(date +%Y-%m-%d) by test" '9 slow.bats' '2 mid.bats' '1 quick.bats' > "$T/shard-weights.txt"
  run "$GSW" --check --dir "$T"
  [ "$status" -eq 0 ]
  [ "$output" = "PASS shard-weights 3 rows describe 3 files" ]
  # slow.bats alone on shard 1 (9 s), the other two on shard 2: the default table is DIR/shard-weights.txt
  run "$SHARD" --dir "$T" 1 2
  [ "$output" = "$T/slow.bats" ]
}

@test "GSW7: --check WARNs, never fails, on files with no row, rows with no file and an old table" {
  # Mutation: GSW7 -- an exit 1 on a WARN makes a stale table block every push
  for n in 1 2 3 4 5 6; do : > "$T/new$n.bats"; done
  printf '%s\n' '# generated 2020-01-01 by test' '9 slow.bats' '2 mid.bats' '1 quick.bats' '4 retired.bats' > "$T/shard-weights.txt"
  run "$GSW" --check --dir "$T"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN shard-weights: 6 of 9 files have no row (new1.bats new2.bats"* ]]
  [[ "$output" == *"WARN shard-weights: rows name files that are gone: retired.bats"* ]]
  [[ "$output" == *"WARN shard-weights: the table is "*" days old (generated 2020-01-01)"* ]]
  [[ "$output" != PASS* ]]
}

@test "GSW8: KIT_SHARD_WEIGHTS_STRICT=1 turns a WARN into exit 1; a missing table is a WARN" {
  rm -f "$T/shard-weights.txt"
  run "$GSW" --check --dir "$T"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN shard-weights: no table at $T/shard-weights.txt: every file is placed round-robin; run scripts/gen-shard-weights.sh" ]
  KIT_SHARD_WEIGHTS_STRICT=1 run "$GSW" --check --dir "$T"
  [ "$status" -eq 1 ]
}

@test "GSW9: --check --from-times WARNs on a file measured over twice, and 5 s away from, its row" {
  printf '%s\n' "# generated $(date +%Y-%m-%d) by test" '9 slow.bats' '2 mid.bats' '1 quick.bats' > "$T/shard-weights.txt"
  printf '%s\n' '30 slow.bats' '3 mid.bats' '1 quick.bats' > "$BATS_TEST_TMPDIR/times"
  run "$GSW" --check --dir "$T" --from-times "$BATS_TEST_TMPDIR/times"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN shard-weights: slow.bats measured 30s, row 9s; " ]
}

@test "GSW10: the table committed in tests/ describes tests/*.bats (rows for files that exist, no stale rows)" {
  [ -r "$REPO/tests/shard-weights.txt" ]
  run "$GSW" --check
  [ "$status" -eq 0 ]
  [[ "$output" != *"are gone"* ]]
}
