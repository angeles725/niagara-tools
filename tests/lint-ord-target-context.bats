#!/usr/bin/env bats
# lint-ord-target-context.bats — a permission test on an ORD target resolved without the caller's Context, and a Context's
# user read with no null test, WARN (issue #1257). The rule's golden cases live in go/internal/lint/rules/ordtargetcontext;
# the fixtures are tests/fixtures/lint-ord-target-context.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-ord-target-context.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-ord-target-context"
  H=' (or put "// ord-context-ok: <reason>" on the line above) (types/security.md § 4.4)'
}

_t() { # <file> <line> <what> <how> <call> [waived-reason]
  local p='WARN'; local w=''
  if [ -n "${6:-}" ]; then p='ADVISORY'; w="waived ($6): "; fi
  printf '%s  lint-ord-target-context  %s:%s  %s%s resolved with no Context (%s) is asked %s(): the target answers true with no user; resolve with the WebOp or the action'"'"'s cx%s' "$p" "$FX/$1" "$2" "$w" "$3" "$4" "$5" "$H"
}

_u() { # <file> <line> <Class.method> <expr>
  printf 'WARN  lint-ord-target-context  %s:%s  %s() reads %s with no null test of the Context or of getUser() before it: a link or a timer reaches this code with a null Context, or one with no user; test it first%s' "$FX/$1" "$2" "$3" "$4" "$H"
}

@test "OTC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-ord-target-context.sh [--strict] <src-root>" ]
}

@test "OTC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "OTC1: canWrite() of a target resolved with a null Context or none, a chain and cx.getUser() with no null test WARN (exit 0; exit 1 under --strict)" {
  # Mutation: OTC1 -- reading a resolve with a Context argument (the WebOp or cx) WARNs the check that does close
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_t fires/A.java 6 'OrdTarget t' 'resolve(base, null)' canWrite)
$(_t fires/A.java 9 'an ORD target' 'resolve(base)' canRead)
$(_u fires/A.java 12 A.doGo 'cx.getUser()')
$(_u fires/A.java 16 A.changed 'getUser()')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "OTC2: a target resolved with the Context, a null-tested getUser(), a WebOp and a helper are clean" {
  # Mutation: OTC2 -- reading only a variable assignment misses the call chain that is asked directly
  # Mutation: OTC3 -- dropping the null-test search WARNs a getUser() read behind cx != null
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "OTC3: a call chain asked directly is a row" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A { void doGo(Context cx) { if (ord.get().canInvoke()) { go(); } } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [[ "$output" == "WARN  lint-ord-target-context  $BATS_TEST_TMPDIR/src/A.java:1  an ORD target resolved with no Context (get()) is asked canInvoke():"* ]]
}

@test "OTC4: a '// ord-context-ok: <reason>' line above is an ADVISORY row with the reason; a bare marker is not" {
  # Mutation: OTC4 -- accepting a marker with no reason, or one that is not directly above, turns the row into an ADVISORY row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_t waived/A.java 7 'OrdTarget t' 'resolve(base)' canWrite 'a fixed ORD of this module, resolved at start with the station context')
$(_t waived/A.java 11 'an ORD target' 'resolve(base)' canRead)" ]
}

@test "OTC5: an ADVISORY row never counts under --strict" {
  # Mutation: OTC5 -- counting an ADVISORY row toward --strict fails a waived run
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A {\n// ord-context-ok: a context with a user is guaranteed here\nvoid doGo(Context cx) { cx.getUser().getName(); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [[ "$output" == "ADVISORY  lint-ord-target-context  $BATS_TEST_TMPDIR/src/A.java:3  waived (a context with a user is guaranteed here): A.doGo() reads cx.getUser()"* ]]
}

@test "OTC-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-ord-target-context  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}

@test "OTC6: cx.getUser() in the handler of an ASYNC action with the default post() is its own row; a sync action keeps the first message" {
  # Mutation: OTC6 -- judging a non-ASYNC handler, or a class whose post() queues the Context, with the ASYNC message
  run "$L" "$FX/async"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-ord-target-context  $FX/async/A.java:5  A.doRun() reads cx.getUser() in the handler of ASYNC action \"run\", whose class has no post() override that queues new Invocation(this, action, arg, cx): a queued run has a null Context, so this throws a NullPointerException; keep the Context in post() or read the user before posting$H
$(_u async/A.java 8 A.doSync 'cx.getUser()')" ]
}
