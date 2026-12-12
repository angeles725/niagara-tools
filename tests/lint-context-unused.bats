#!/usr/bin/env bats
# lint-context-unused.bats — a handler that receives a Context and writes another component with a generated setter or a
# two-argument set( without ever using the Context WARNs (issue #1240): a set is checked and audited only when its
# Context is not null and has a user (baja ComplexSlotMap.java:662), and a generated one-argument setter passes null.
# The rule's golden cases live in go/internal/lint/rules/contextunused; the fixtures are tests/fixtures/lint-context-unused.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-context-unused.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-context-unused"
  W='the write has no Context, so no permission check on that slot and no audit record; pass it, set(prop, value, %s) (types/security.md § 1.1)'
}

_row() { # <file> <line> <class.method> <param> <write-text> <write-line>
  # shellcheck disable=SC2059  # W is a format with one %s: the Context parameter name
  printf "WARN  lint-context-unused  %s:%s  %s(Context %s) writes another component with %s (line %s) and never uses %s: $W" "$FX/$1" "$2" "$3" "$4" "$5" "$6" "$4" "$4"
}

@test "CU-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-context-unused.sh [--strict] <src-root>" ]
}

@test "CU-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CU1: a do<X>, an RPC method and a server-side call handler that write with a setter or a two-argument set and ignore the Context WARN (exit 0; 1 under --strict)" {
  # Mutation: CU1 -- dropping the RPC annotation or the handler-class case leaves rpcWrite() and hello() clean
  run "$L" "$FX/handlers"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row handlers/A.java 4 A.doReset cx 'setValue(v)' 6)
$(_row handlers/A.java 8 A.doSet2 cx 'set(prop, v)' 9)
$(_row handlers/A.java 12 A.rpcWrite ctx 'setValue(v)' 13)
$(_row handlers/A.java 17 A.doBare cx 'setValue(v)' 18)
$(_row handlers/A.java 22 H.hello cx 'setValue(v)' 23)" ]
  run "$L" --strict "$FX/handlers"
  [ "$status" -eq 1 ]
}

@test "CU2: set(prop, value, cx), a setter given cx, writes on this, any use of cx, a method with no Context, a JDK setter, a plain public helper and a private or static handler method are clean" {
  # Mutation: CU2 -- counting this.setLabel(...) or setCount(...) as a write to another component WARNs doSelf()
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CU3: run(Context) of a job follows the same three cases; a class that is not a job and a commented class are clean" {
  # Mutation: CU3 -- dropping the BSimpleJob test WARNs NotJob.run
  run "$L" "$FX/jobs"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row jobs/Job.java 5 Export.run cx 'setValue(v)' 7)" ]
}

@test "CU4: a waiver with a reason (above the method or its annotations) is an ADVISORY row that prints the reason and never fails, even under --strict; a bare marker waives nothing (CU1 row 17)" {
  # Mutation: CU4 -- accepting a marker with no reason waives doBare(); counting the ADVISORY row toward --strict fails the run
  run "$L" --strict "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "ADVISORY  lint-context-unused  $FX/waived/A.java:5  waived (the platform seeds this slot under the station user): A.doWaived(Context cx) writes another component with setValue(v) (line 6) and never uses cx (types/security.md § 1.1)
ADVISORY  lint-context-unused  $FX/waived/A.java:10  waived (a lab-only reset): A.doLab(Context cx) writes another component with setValue(v) (line 11) and never uses cx (types/security.md § 1.1)" ]
}

@test "CU5: test source (srcTest/, a part's test/ and build/) is not read" {
  # Mutation: CU5 -- dropping the srcTest/test/build prune WARNs the handlers in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CU6: a -wb part (Workbench client code: its setters write widgets, and the session carries the user) is not read" {
  # Mutation: CU6 -- dropping the -wb skip WARNs doLoadValue(Context cx) of a Workbench manager that sets a table
  run "$L" --strict "$FX/wbpart"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CU-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-context-unused  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
