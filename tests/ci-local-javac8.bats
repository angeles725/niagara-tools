#!/usr/bin/env bats
# ci-local-javac8.bats — the JDK 8 javac contract of scripts/ci-local.sh (#1626): CI's javac is JDK 8, which has no --release and
# does not create a missing -d directory. A real JDK 8 runs when this machine has one, else the checked shim
# (scripts/lib/ci-local-javac8-shim.sh) over the javac found, and the ci-local row says which. The shim cases drive the shim
# itself, so they run the same on a JDK 8 host and on a JDK 21 one.

load helpers/javac8

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  SHIM="$ROOT/scripts/lib/ci-local-javac8-shim.sh"
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  command -v javac >/dev/null || { echo "ci-local-javac8.bats needs a javac on PATH" >&2; return 1; }
  REAL="${KIT_JAVAC8_REAL:-$(command -v javac)}"  # under ci-local, PATH's javac may be the shim itself: never loop into it
  KIT_JAVAC8_REAL_MAJOR="$("$REAL" -version 2>&1 | sed -nE 's/^javac (1\.)?([0-9]+).*/\2/p')"
  export KIT_JAVAC8_REAL="$REAL" KIT_JAVAC8_REAL_MAJOR
  printf 'public class A { }\n' > "$TMPDIR_T/A.java"
  mkdir -p "$TMPDIR_T/out"
}
teardown() { rm -rf "$TMPDIR_T"; }

# JDK 8's own text and exit code (checked against a JDK 8 javac 1.8.0_514).
@test "J1: the shim rejects --release with javac 8's error and exit 2, and compiles nothing" {
  # Mutation: J1 -- passing --release through lets a JDK 17+ host accept what CI's javac refuses.
  run bash "$SHIM" --release 8 -d "$TMPDIR_T/out" "$TMPDIR_T/A.java"
  [ "$status" -eq 2 ]
  [ "${lines[0]}" = "javac: invalid flag: --release" ]
  [ "${lines[1]}" = "Usage: javac <options> <source files>" ]
  [ "${lines[2]}" = "use -help for a list of possible options" ]
  [ ! -e "$TMPDIR_T/out/A.class" ]
  run bash "$SHIM" --release=8 "$TMPDIR_T/A.java"
  [ "$status" -eq 2 ]
  [ "${lines[0]}" = "javac: invalid flag: --release=8" ]
}

@test "J2: the shim rejects a missing -d directory with javac 8's error and exit 2, and creates nothing" {
  # Mutation: J2 -- a javac that creates the -d directory hides the failure CI gave BW6 twice (#1605).
  run bash "$SHIM" -source 8 -target 8 -d "$TMPDIR_T/nodir" "$TMPDIR_T/A.java"
  [ "$status" -eq 2 ]
  [ "${lines[0]}" = "javac: directory not found: $TMPDIR_T/nodir" ]
  [ "${lines[1]}" = "Usage: javac <options> <source files>" ]
  [ ! -e "$TMPDIR_T/nodir" ]
}

@test "J3: the shim reports javac 1.8, compiles for Java 8 into an existing -d, and refuses a Java 9 API as CI does" {
  # Mutation: J3 -- a banner that is not 1.8 makes build.sh and run-pure-test.sh pick --release, which the shim then rejects.
  run bash "$SHIM" -version
  [ "$status" -eq 0 ]
  [[ "$output" == "javac 1.8."* ]]
  run bash "$SHIM" -source 8 -target 8 -nowarn -d "$TMPDIR_T/out" "$TMPDIR_T/A.java"
  [ "$status" -eq 0 ]
  [ -f "$TMPDIR_T/out/A.class" ]
  printf 'public class B { Object o = java.util.List.of(1); }\n' > "$TMPDIR_T/B.java"
  run bash "$SHIM" -source 8 -target 8 -nowarn -d "$TMPDIR_T/out" "$TMPDIR_T/B.java"
  [ "$status" -ne 0 ]
  [[ "$output" == *"error"* ]]
}

@test "J4: with a JDK 8 found (JAVA8_HOME) the row says so and its javac is first on PATH" {
  fake_javac "$TMPDIR_T/jdk8/bin" "javac 1.8.0_999"
  run javac8_driver JAVA8_HOME="$TMPDIR_T/jdk8"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "ci-local: javac: real JDK 8 at $TMPDIR_T/jdk8 (javac 1.8.0_999)" ]
  [ "${lines[1]}" = "javac 1.8.0_999" ]
  # stub-compile keeps the javac PATH gave before the JDK 8 went first: its baseline holds javac 9+'s message text
  fake_javac "$TMPDIR_T/host/bin" "javac 21.0.1"
  # shellcheck disable=SC2016  # the script text expands in the child shell
  run env JAVA8_HOME="$TMPDIR_T/jdk8" PATH="$TMPDIR_T/host/bin:$PATH" ROOT="$ROOT" WORK="$TMPDIR_T/work" bash -c \
    '. "$ROOT/scripts/lib/ci-local-javac8.sh"; javac8_provision >/dev/null; printf "%s\n" "$KIT_JAVAC_HOST"'
  [ "$output" = "$TMPDIR_T/host/bin/javac" ]
}

@test "J5: with no JDK 8 the row names the shim over the javac found, and PATH's javac refuses --release" {
  # Mutation: J5 -- a silent fallback to the bare javac leaves the run with no JDK 8 contract and no row saying so.
  fake_javac "$TMPDIR_T/jdk21/bin" "javac 21.0.1"
  run javac8_driver JAVA8_HOME= JAVA8= KIT_JAVA8_PATHS= PATH="$TMPDIR_T/jdk21/bin:$PATH"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "ci-local: javac: shim over $TMPDIR_T/jdk21/bin/javac (javac 21.0.1): no JDK 8 found (JAVA8_HOME); rejects --release and a missing -d directory" ]
  [ "${lines[1]}" = "javac 1.8.0-kit-shim" ]
}

@test "J6: ci-local prints the javac row before the steps, and stub-compile run by hand prints it too" {
  fake_javac "$TMPDIR_T/jdk21/bin" "javac 21.0.1"
  run env JAVA8_HOME= JAVA8= KIT_JAVA8_PATHS= PATH="$TMPDIR_T/jdk21/bin:$PATH" "$ROOT/scripts/ci-local.sh" \
    --ci-file "$ROOT/tests/fixtures/ci-local/semantics.yml" --cache-dir "$TMPDIR_T/cache" --only 'runs after'
  [ "$status" -eq 0 ]
  [[ "$output" == *"ci-local: javac: shim over $TMPDIR_T/jdk21/bin/javac (javac 21.0.1)"* ]]
  run env -u KIT_JAVAC8_KIND -u KIT_REQUIRE_STUBS JAVA8_HOME= JAVA8= KIT_JAVA8_PATHS= PATH="$TMPDIR_T/jdk21/bin:$PATH" \
    KIT_STUBS_ROOT="$TMPDIR_T/none" bash "$ROOT/scripts/lib/ci-local-stubs.sh"
  [ "$status" -eq 0 ]
  [[ "${lines[0]}" == "ci-local: javac: shim over $TMPDIR_T/jdk21/bin/javac (javac 21.0.1)"* ]]
  [ "${lines[2]}" = 'unchecked skip: stub-compile: stubs not available, run stub-gen (no stub-compile verdict: nothing was compiled)' ]
  [[ "$output" != *'PASS stub-compile'* && "$output" != *'NOT AVAILABLE'* ]]
}
