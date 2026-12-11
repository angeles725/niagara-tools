#!/usr/bin/env bats
# manual-shots.bats — pins for toolbelt/manual-shots.sh (retro 2026-11-02-client-e-dashboard-live-check Δ9, #1374).
# The script reads a spec (pages/states -> PNG names) and calls toolbelt/preview-shot.sh once per shot. These tests
# never start a browser or a station: PREVIEW_SHOT points at a stub that logs its argv and writes a file.
#
# MS1-MS3 argument errors · MS4-MS12 spec parsing and dry run · MS13-MS20b the call into preview-shot · MS21 the sibling lookup.
# Mutation: MS4 -- dropping the whole-spec validation takes shots before a bad line is reported
# Mutation: MS20 -- dropping the -s check on the PNG reports a stub that wrote nothing as OK
# Mutation: MS16 -- dropping the per-shot override makes room-1 use the default budget

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  MS="$KIT/toolbelt/manual-shots.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/manual-shots"
  OUT="$BATS_TEST_TMPDIR/out"
  export STUB_LOG="$BATS_TEST_TMPDIR/stub.log"
  : > "$STUB_LOG"
  STUB="$BATS_TEST_TMPDIR/stub-preview-shot.sh"
  # Serve form: <stub> --serve <rc> <file> ...; URL form: <stub> <url> <file> ... STUB_FAIL=<name> fails that shot,
  # STUB_EMPTY=<name> exits 0 without writing a file.
  cat > "$STUB" <<'EOS'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$STUB_LOG"
if [ "$1" = "--serve" ]; then f="$3"; else f="$2"; fi
case "$f" in *"/${STUB_FAIL:-@none@}.png") exit 1 ;; esac
case "$f" in *"/${STUB_EMPTY:-@none@}.png") exit 0 ;; esac
printf 'PNG' > "$f"
EOS
  chmod +x "$STUB"
  export PREVIEW_SHOT="$STUB"
}

stub_calls() { wc -l < "$STUB_LOG" | tr -d ' '; }

# ---- argument errors ----

@test "MS1: no spec is exit 3 with the usage line, and no tool call" {
  run "$MS"
  [ "$status" -eq 3 ]
  [[ "$output" == *"usage: manual-shots.sh"* ]]
  [[ "$output" == *"no spec file"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS2: unknown option, option without value, unreadable spec and two specs are exit 3" {
  run "$MS" --nope "$FX/serve.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"unknown option: --nope"* ]]
  run "$MS" "$FX/serve.spec" --out
  [ "$status" -eq 3 ]
  [[ "$output" == *"--out needs a value"* ]]
  run "$MS" "$FX/missing.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"cannot read spec: $FX/missing.spec"* ]]
  run "$MS" "$FX/serve.spec" "$FX/base.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"more than one spec"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS3: --rc with --base, a missing shot tool and --help" {
  run "$MS" --rc "$FX/rc" --base http://h "$FX/base.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"--rc and --base together"* ]]
  PREVIEW_SHOT="$BATS_TEST_TMPDIR/absent.sh" run "$MS" --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no shot tool at $BATS_TEST_TMPDIR/absent.sh"* ]]
  run "$MS" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"usage: manual-shots.sh"* ]]
}

# ---- spec parsing ----

@test "MS4: a bad line anywhere stops the run before the first shot (exit 3, no tool call, no out dir)" {
  run "$MS" --out "$OUT" "$FX/bad-directive.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"bad-directive.spec:2: unknown directive: snap"* ]]
  [ "$(stub_calls)" -eq 0 ]
  [ ! -e "$OUT" ]
}

@test "MS5: shot names must be [A-Za-z0-9._-]+ and unique; paths must start with /" {
  run "$MS" --out "$OUT" "$FX/bad-name.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"bad-name.spec:2: shot name must match"* ]]
  run "$MS" --out "$OUT" "$FX/dup.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"dup.spec:3: shot name used twice: overview"* ]]
  run "$MS" --out "$OUT" "$FX/bad-path.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"bad-path.spec:2: shot path must start with /, got: hmi"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS6: size and budget values and shot options are validated" {
  run "$MS" --out "$OUT" "$FX/bad-size.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"bad-size.spec:2: size must be WxH (digits), got: big"* ]]
  run "$MS" --out "$OUT" "$FX/bad-option.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"bad-option.spec:2: unknown shot option: colour=red"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS7: a spec with no shot line, no rc/base, or both rc and base is exit 3" {
  run "$MS" --out "$OUT" "$FX/no-shots.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no shot lines"* ]]
  run "$MS" --out "$OUT" "$FX/no-source.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no rc or base"* ]]
  run "$MS" --out "$OUT" "$FX/both.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"both rc and base are set"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS8: an rc directory that does not exist, and prefix/mock in URL mode, are exit 3" {
  run "$MS" --out "$OUT" "$FX/bad-rc.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"rc is not a directory: $FX/does-not-exist"* ]]
  run "$MS" --out "$OUT" "$FX/url-mock.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"shot overview: prefix/mock apply to serve mode (rc) only"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS9: --only with a name the spec does not define is exit 3" {
  run "$MS" --out "$OUT" --only ghost "$FX/serve.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"--only ghost: no such shot"* ]]
  [ "$(stub_calls)" -eq 0 ]
}

@test "MS10: CRLF line endings parse like LF" {
  run "$MS" --out "$OUT" "$FX/crlf.spec"
  [ "$status" -eq 0 ]
  [ "$(cat "$STUB_LOG")" = "http://127.0.0.1:8080/hmi $OUT/overview.png" ]
}

@test "MS11: --dry-run prints each command, calls nothing, writes nothing" {
  run "$MS" --dry-run --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DRY   overview  $STUB http://127.0.0.1:8080/hmi $OUT/overview.png"* ]]
  [[ "$output" == *"DRY   detail  $STUB http://127.0.0.1:8080/model.html?device=ab12 $OUT/detail.png --size 800x600"* ]]
  [ "$(stub_calls)" -eq 0 ]
  [ ! -e "$OUT" ]
}

@test "MS12: the default out dir is <spec-dir>/shots and the header documents every spec directive" {
  run "$MS" --dry-run "$FX/base.spec"
  [ "$status" -eq 0 ]
  [[ "$output" == *"$FX/shots/overview.png"* ]]
  run grep -c -E '^#   (rc|base|size|budget|prefix|mock|shot) ' "$MS"
  [ "$output" -eq 7 ]
}

# ---- the call into preview-shot ----

@test "MS13: serve spec -> one --serve call per shot with defaults, overrides and spec-relative paths" {
  run "$MS" --out "$OUT" "$FX/serve.spec"
  [ "$status" -eq 0 ]
  [[ "$output" == *"OK    overview  $OUT/overview.png"* ]]
  [[ "$output" == *"SUMMARY  manual-shots  shots=3 failed=0 out=$OUT"* ]]
  [ "$(stub_calls)" -eq 3 ]
  [ -s "$OUT/overview.png" ]
  [ -s "$OUT/room-1.png" ]
  [ -s "$OUT/wide.page.png" ]
  [ "$(sed -n 1p "$STUB_LOG")" = "--serve $FX/rc $OUT/overview.png --path /hmi --size 1000x700 --budget 12000" ]
}

@test "MS14: a query in the path reaches preview-shot's --path unchanged" {
  run "$MS" --out "$OUT" "$FX/serve.spec"
  [ "$status" -eq 0 ]
  [[ "$(sed -n 2p "$STUB_LOG")" == "--serve $FX/rc $OUT/room-1.png --path /model.html?device=ab12 "* ]]
}

@test "MS15: prefix and mock become --prefix and --mock (mock resolved against the spec dir)" {
  run "$MS" --out "$OUT" "$FX/serve.spec"
  [ "$status" -eq 0 ]
  [ "$(sed -n 3p "$STUB_LOG")" = "--serve $FX/rc $OUT/wide.page.png --path /hmi --prefix /m --mock $FX/mock.json --size 1600x900 --budget 12000" ]
}

@test "MS16: a per-shot budget overrides the spec default for that shot only" {
  run "$MS" --out "$OUT" "$FX/serve.spec"
  [ "$status" -eq 0 ]
  [[ "$(sed -n 2p "$STUB_LOG")" == *"--size 1000x700 --budget 40000" ]]
  [[ "$(sed -n 1p "$STUB_LOG")" == *"--budget 12000" ]]
}

@test "MS17: base spec -> URL-form calls; a trailing slash on base does not double" {
  run "$MS" --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 0 ]
  [ "$(stub_calls)" -eq 2 ]
  [ "$(sed -n 1p "$STUB_LOG")" = "http://127.0.0.1:8080/hmi $OUT/overview.png" ]
  [ "$(sed -n 2p "$STUB_LOG")" = "http://127.0.0.1:8080/model.html?device=ab12 $OUT/detail.png --size 800x600" ]
}

@test "MS18: --rc and --base replace the spec's source" {
  run "$MS" --out "$OUT" --base http://other:9 "$FX/serve.spec"
  [ "$status" -eq 3 ]
  [[ "$output" == *"prefix/mock apply to serve mode (rc) only"* ]]
  run "$MS" --out "$OUT" --rc "$FX/rc" "$FX/base.spec"
  [ "$status" -eq 0 ]
  [ "$(sed -n 1p "$STUB_LOG")" = "--serve $FX/rc $OUT/overview.png --path /hmi" ]
}

@test "MS19: --only takes just the named shots" {
  run "$MS" --out "$OUT" --only detail "$FX/base.spec"
  [ "$status" -eq 0 ]
  [ "$(stub_calls)" -eq 1 ]
  [ -s "$OUT/detail.png" ]
  [ ! -e "$OUT/overview.png" ]
  [[ "$output" == *"shots=1 failed=0"* ]]
}

@test "MS20: a failing shot is named, the rest are still taken, exit 1; a stub that wrote nothing also fails" {
  STUB_FAIL=overview run "$MS" --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  overview  no screenshot at $OUT/overview.png"* ]]
  [[ "$output" == *"OK    detail  $OUT/detail.png"* ]]
  [[ "$output" == *"shots=2 failed=1"* ]]
  [ "$(stub_calls)" -eq 2 ]
  STUB_EMPTY=detail run "$MS" --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  detail"* ]]
}

@test "MS20b: a PNG left by an earlier run does not pass a shot that produced nothing" {
  mkdir -p "$OUT"
  printf 'stale' > "$OUT/overview.png"
  STUB_EMPTY=overview run "$MS" --out "$OUT" "$FX/base.spec"
  [ "$status" -eq 1 ]
  [ ! -e "$OUT/overview.png" ]
}

@test "MS21: without PREVIEW_SHOT the tool is preview-shot.sh beside the invoked script (symlinked toolbelt copy)" {
  local tb="$BATS_TEST_TMPDIR/tb" f
  mkdir -p "$tb"
  for f in "$KIT/toolbelt"/*; do [ "$(basename "$f")" = preview-shot.sh ] || ln -s "$f" "$tb/"; done
  cat > "$tb/preview-shot.sh" <<'EOS'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$STUB_LOG"
printf 'PNG' > "$2"
EOS
  chmod +x "$tb/preview-shot.sh"
  unset PREVIEW_SHOT
  run "$tb/manual-shots.sh" --out "$OUT" "$FX/crlf.spec"
  [ "$status" -eq 0 ]
  [ "$(cat "$STUB_LOG")" = "http://127.0.0.1:8080/hmi $OUT/overview.png" ]
}
