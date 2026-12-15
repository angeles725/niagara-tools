#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
# probe-helpers.bats — toolbelt/javap-diff.sh and toolbelt/q.sh (issue #1329): the controls that make a two-install class comparison and a recorded
# query trustworthy. Each failure mode is run against a NAIVE reference (the loop a probe writes by hand, copied below) and must fool it, then must
# not fool the helper: a verdict is printed only when both sides were read, a failure is exit 3 or 2 with a named cause on stderr.
# The fixtures are two tiny "installs" built with javac/jar in the test's own temp directory (no Niagara install, no network, no TMPDIR from the caller).
bats_require_minimum_version 1.5.0

setup_file() {
  local t
  for t in javac jar javap; do command -v "$t" >/dev/null || return 0; done
  FX="$BATS_FILE_TMPDIR/fx"; mkdir -p "$FX"/{a,b,b2,a2,i,rA/modules,rB/modules,rC/modules,rD/modules,rE/modules,rF/modules,empty/modules}
  base='public class T {
  static int br(int x) { int y = 0; if (x > 0) { y = 1; y = 2; } return y; }
  static int sw(int x) { switch (x) { case 1: case 2: return 10; case 3: return 20; default: return 0; } }
  static String k() { return "hello"; }
  static int add(int a, int b) { return a + b; }
}'
  printf '%s\n' "$base" >"$FX/a/T.java"; printf '%s\n' "$base" >"$FX/b/T.java"
  # b2: a moved branch target (same opcode sequence) and a moved switch key
  sed 's/if (x > 0) { y = 1; y = 2; } return y;/if (x > 0) { y = 1; } y = 2; return y;/; s/case 1: case 2: return 10; case 3: return 20;/case 1: return 10; case 2: case 3: return 20;/' "$FX/a/T.java" >"$FX/b2/T.java"
  # a2: an extra constant field, which shifts the constant-pool indexes of everything after it
  sed 's/public class T {/public class T { static final String PAD = "padding-constant";/' "$FX/a/T.java" >"$FX/a2/T.java"
  for d in a b b2 a2; do javac -source 8 -target 8 -nowarn -d "$FX/$d" "$FX/$d/T.java" >/dev/null 2>&1; done
  printf 'public interface I {}\n' >"$FX/i/I.java"; javac -source 8 -target 8 -nowarn -d "$FX/i" "$FX/i/I.java" >/dev/null 2>&1
  (cd "$FX/a" && jar cf "$FX/rA/modules/t-rt.jar" T.class); (cd "$FX/b" && jar cf "$FX/rB/modules/t-rt.jar" T.class)
  (cd "$FX/a2" && jar cf "$FX/rC/modules/t-rt.jar" T.class)   # the padded variant
  (cd "$FX/b2" && jar cf "$FX/rD/modules/t-rt.jar" T.class)   # the branch and switch variant
  (cd "$FX/i" && jar cf "$FX/rE/modules/t-rt.jar" I.class); (cd "$FX/i" && jar cf "$FX/rF/modules/t-rt.jar" I.class)
  printf 'this is not a jar\n' >"$FX/rF/modules/bad-rt.jar"
  cp "$FX/rA/modules/t-rt.jar" "$FX/rA/modules/t-rt-extra.jar"   # a second jar under the same glob
  export FX
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt"
  J="$KIT/javap-diff.sh"; Q="$KIT/q.sh"
  export TMPDIR="$BATS_TEST_TMPDIR"   # the helpers' scratch goes here, whatever the caller exported
}

need_jdk() {
  local t
  for t in javac jar javap; do command -v "$t" >/dev/null || skip "$t is needed"; done
}

# naive_class_diff ROOT-A ROOT-B JAR CLASS [REGEX]: the loop a probe writes by hand (what the helper must not be): text compared, errors merged,
# no check that anything was read.
naive_class_diff() {
  local a b
  a=$(javap -p -c -cp "$1/modules/$3" "$4" 2>&1 | grep -E "${5:-.}" || true)
  b=$(javap -p -c -cp "$2/modules/$3" "$4" 2>&1 | grep -E "${5:-.}" || true)
  if [ "$a" = "$b" ]; then echo identical; else echo different; fi
}

# ---- javap-diff.sh: positive controls

@test "JD1: the same class in both roots is IDENTICAL, exit 0" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rB" t-rt.jar T
  [ "$status" -eq 0 ]
  [[ "${lines[0]}" == IDENTICAL* ]]
}

@test "JD2: a constant-pool shift alone is IDENTICAL for a member that did not change" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rC" t-rt.jar T 'add\('
  [ "$status" -eq 0 ]
  [[ "${lines[0]}" == IDENTICAL* ]]
}

# ---- javap-diff.sh: a difference is DIFFERENT

@test "JD3: an extra field is DIFFERENT, exit 1, and the member is named" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rC" t-rt.jar T
  [ "$status" -eq 1 ]
  [[ "${lines[0]}" == DIFFERENT* ]]
  [[ "$output" == *"ONLY-415"*"PAD"* ]]
}

@test "JD4: a moved branch target with the same opcode sequence is DIFFERENT" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rD" t-rt.jar T '^static int br'
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHANGED"*"br("* ]]
}

@test "JD5: a moved switch key with the same opcodes is DIFFERENT" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rD" t-rt.jar T '^static int sw'
  [ "$status" -eq 1 ]
  [[ "$output" == *"CHANGED"*"sw("* ]]
}

@test "JD6: --show prints the changed member's diff" {
  need_jdk
  run "$J" --show -- "$FX/rA" "$FX/rD" t-rt.jar T '^static int br'
  [ "$status" -eq 1 ]
  [[ "$output" == *$'\n-'* ]] && [[ "$output" == *$'\n+'* ]]
}

@test "JD7: a METHOD-REGEX that matches on one side only is DIFFERENT with differing=1 and no blank ONLY line (both directions)" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rC" t-rt.jar T 'PAD'
  [ "$status" -eq 1 ]
  [[ "$output" == *"differing=1)"* ]]
  [ "$(grep -c '^  ONLY-' <<<"$output")" -eq 1 ]
  [[ "$output" != *$'ONLY-414\t\n'* ]]
  run "$J" -- "$FX/rC" "$FX/rA" t-rt.jar T 'PAD'
  [ "$status" -eq 1 ]
  [ "$(grep -c '^  ONLY-' <<<"$output")" -eq 1 ]
  [[ "$output" == *"ONLY-414"*"PAD"* ]]
}

# ---- javap-diff.sh: a missing side is MISSING-*, exit 2, never a verdict of sameness

@test "JD8: a class absent in 4.15 is MISSING-415, absent in 4.14 is MISSING-414, exit 2, the jar named on stderr" {
  need_jdk
  run --separate-stderr "$J" -- "$FX/rA" "$FX/rE" t-rt.jar T
  [ "$status" -eq 2 ]; [[ "${lines[0]}" == MISSING-415* ]]; [[ "$stderr" == *"class T not in"* ]]
  run --separate-stderr "$J" -- "$FX/rE" "$FX/rA" t-rt.jar T
  [ "$status" -eq 2 ]; [[ "${lines[0]}" == MISSING-414* ]]
}

@test "JD9: a jar absent on both sides is MISSING-BOTH, on one side MISSING-415, exit 2, named on stderr" {
  need_jdk
  run --separate-stderr "$J" -- "$FX/rA" "$FX/rB" nojar-rt.jar T
  [ "$status" -eq 2 ]; [[ "${lines[0]}" == MISSING-BOTH* ]]; [[ "$stderr" == *"no jar 'nojar-rt.jar'"* ]]
  run --separate-stderr "$J" -- "$FX/rA" "$FX/empty" t-rt.jar T
  [ "$status" -eq 2 ]; [[ "${lines[0]}" == MISSING-415* ]]
}

@test "JD10: a class missing in BOTH jars is MISSING-BOTH, while the naive loop calls it identical" {
  need_jdk
  [ "$(naive_class_diff "$FX/rA" "$FX/rB" t-rt.jar NoSuchClass)" = identical ]
  run --separate-stderr "$J" -- "$FX/rA" "$FX/rB" t-rt.jar NoSuchClass
  [ "$status" -eq 2 ]; [[ "${lines[0]}" == MISSING-BOTH* ]]
  [[ "$output" != *IDENTICAL* ]]
}

# ---- javap-diff.sh: an error is exit 3, a named cause, no verdict

@test "JD11: a METHOD-REGEX that matches nothing is exit 3 naming the regex, while the naive loop calls it identical" {
  need_jdk
  [ "$(naive_class_diff "$FX/rA" "$FX/rB" t-rt.jar T zzNoSuchMethod)" = identical ]
  run --separate-stderr "$J" -- "$FX/rA" "$FX/rB" t-rt.jar T 'zzNoSuchMethod'
  [ "$status" -eq 3 ]
  [ -z "$output" ]
  [[ "$stderr" == *"method regex /zzNoSuchMethod/ matches no member"* ]]
}

@test "JD12: an unreadable jar (a failed javap) is exit 3 naming javap, while the naive loop calls it identical" {
  need_jdk
  [ "$(naive_class_diff "$FX/rF" "$FX/rF" bad-rt.jar I)" = identical ]
  run --separate-stderr "$J" -- "$FX/rF" "$FX/rF" bad-rt.jar I
  [ "$status" -eq 3 ]
  [ -z "$output" ]
  [[ "$stderr" == *"javap"* ]]
}

@test "JD13: javap output under 10 lines is exit 3 naming the count; --min-lines 1 allows a genuinely tiny class" {
  need_jdk
  run --separate-stderr "$J" -- "$FX/rE" "$FX/rF" t-rt.jar I
  [ "$status" -eq 3 ]; [ -z "$output" ]; [[ "$stderr" == *"lines (< 10); refusing to compare"* ]]
  run "$J" --min-lines 1 -- "$FX/rE" "$FX/rF" t-rt.jar I
  [ "$status" -eq 0 ]; [[ "${lines[0]}" == IDENTICAL* ]]
}

@test "JD14: a root that is not a directory and a glob matching two jars are exit 3; bad usage and a bad --min-lines are exit 2; no verdict" {
  need_jdk
  run --separate-stderr "$J" -- "$FX/nonexistent" "$FX/rB" t-rt.jar T
  [ "$status" -eq 3 ]; [ -z "$output" ]; [[ "$stderr" == *"root is not a directory"* ]]
  run --separate-stderr "$J" -- "$FX/rA" "$FX/rB" 't-rt*.jar' T
  [ "$status" -eq 3 ]; [ -z "$output" ]; [[ "$stderr" == *"matches 2 jars"* ]]
  run --separate-stderr "$J" "$FX/rA"
  [ "$status" -eq 2 ]; [ -z "$output" ]; [[ "$stderr" == usage:* ]]
  run --separate-stderr "$J" --min-lines x -- "$FX/rA" "$FX/rB" t-rt.jar T
  [ "$status" -eq 2 ]; [ -z "$output" ]; [[ "$stderr" == *"--min-lines must be a number"* ]]
}

@test "JD15: javap-diff.sh leaves nothing behind in the temp directory and prints no scratch path" {
  need_jdk
  run "$J" -- "$FX/rA" "$FX/rB" t-rt.jar T
  [ "$status" -eq 0 ]
  [ -z "$(ls -A "$TMPDIR")" ]
}

# ---- q.sh

@test "Q1: stdout and stderr are recorded apart with their line counts and the exit code" {
  run "$Q" -C "$BATS_TEST_TMPDIR" t1 'echo out; echo err >&2'
  [ "$status" -eq 0 ]
  [[ "$output" == *"--- stdout (1 lines)"$'\n'"out"* ]]
  [[ "$output" == *"--- stderr (1 lines)"$'\n'"err"* ]]
  [[ "$output" == *"--- exit 0"* ]]
}

@test "Q2: the exit code of a pipeline is the rightmost failing stage, where the naive recorder records the last stage's" {
  naive=$(bash -c 'false | cat; echo "--- exit $?"')
  [[ "$naive" == *"--- exit 0" ]]
  run "$Q" t2 'false | cat'
  [ "$status" -eq 0 ]
  [[ "$output" == *"--- exit 1"* ]]
}

@test "Q3: nothing is truncated (500 lines), where the naive recorder cuts at 60" {
  [ "$(bash -c 'seq 1 500 | head -60' | wc -l)" -eq 60 ]
  run "$Q" t3 'seq 1 500'
  [ "$status" -eq 0 ]
  [[ "$output" == *"--- stdout (500 lines)"* ]]
  [ "$(grep -c '^[0-9][0-9]*$' <<<"$output")" -eq 500 ]
}

@test "Q4: a zero-hit grep is recorded as exit 1 and q.sh exits 0; -e passes the command's exit" {
  run "$Q" t4 'grep -e zzNoHit /dev/null'
  [ "$status" -eq 0 ]; [[ "$output" == *"--- exit 1"* ]]
  run "$Q" -e t4 'grep -e zzNoHit /dev/null'
  [ "$status" -eq 1 ]; [[ "$output" == *"--- exit 1"* ]]
}

@test "Q5: -C names the directory the command runs in; with no -C it is the current directory; a bad -C is exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/wd"
  run "$Q" -C "$BATS_TEST_TMPDIR/wd" t5 pwd
  [[ "$output" == *$'\n'"$BATS_TEST_TMPDIR/wd"$'\n'* ]]
  cd "$BATS_TEST_TMPDIR" && run "$Q" t5 pwd
  [[ "$output" == *$'\n'"$BATS_TEST_TMPDIR"$'\n'* ]]
  run --separate-stderr "$Q" -C "$BATS_TEST_TMPDIR/none" t5 pwd
  [ "$status" -eq 3 ]; [ -z "$output" ]; [[ "$stderr" == *"cannot cd to"* ]]
}

@test "Q6: -o appends a record per call, -O truncates first so a rerun leaves one record" {
  log="$BATS_TEST_TMPDIR/sub/q.log"
  "$Q" -o "$log" o1 'echo first' >/dev/null; "$Q" -o "$log" o2 'echo second' >/dev/null
  [ "$(grep -c '^=== \[' "$log")" -eq 2 ]
  "$Q" -O "$log" o3 'echo third' >/dev/null; "$Q" -O "$log" o3 'echo third' >/dev/null
  [ "$(grep -c '^=== \[' "$log")" -eq 1 ]
  [[ "$(cat "$log")" == *"=== [o3]"* ]]
  [[ "$(cat "$log")" != *first* ]]
}

@test "Q7: a rejected call (-o with -O, a repeated -o, -O with no file, a blank label or command, three arguments) is exit 2, names the cause, writes no log" {
  log="$BATS_TEST_TMPDIR/never.log"
  run --separate-stderr "$Q" -o "$log" -O "$log" l 'true'
  [ "$status" -eq 2 ]; [[ "$stderr" == *"give only one of -o / -O"* ]]
  run --separate-stderr "$Q" -o "$log" -o "$log" l 'true'
  [ "$status" -eq 2 ]; [[ "$stderr" == *"give only one of -o / -O"* ]]
  run --separate-stderr "$Q" -O
  [ "$status" -eq 2 ]; [[ "$stderr" == *"-O needs a file"* ]]
  run --separate-stderr "$Q" -o "$log" '' 'echo x'
  [ "$status" -eq 2 ]; [[ "$stderr" == *"LABEL is empty"* ]]
  run --separate-stderr "$Q" -o "$log" lbl '   '
  [ "$status" -eq 2 ]; [[ "$stderr" == *"COMMAND is blank"* ]]
  run --separate-stderr "$Q" -o "$log" lbl echo x
  [ "$status" -eq 2 ]; [[ "$stderr" == usage:* ]]
  run --separate-stderr "$Q"
  [ "$status" -eq 2 ]
  [ ! -e "$log" ]
}

@test "Q8: q.sh removes its scratch directory from the temp directory" {
  run "$Q" t8 'echo x'
  [ "$status" -eq 0 ]
  [ -z "$(ls -A "$TMPDIR")" ]
}
