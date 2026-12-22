#!/usr/bin/env bats
# templates/stopped-cleanup (issue #1561): the tree, the pure tests of StopSequence and ShutdownWait, Java 8, the lints and the order in stopped().
# A missing JUnit jar or javac is a failure here, never a skip.

bats_require_minimum_version 1.5.0

setup_file() {
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin "$root/go" run-pure-test >/dev/null
  go_tool_bin "$root/go" n4lint >/dev/null
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  T="$KIT/templates/stopped-cleanup"
  R="$T/ModuleA-rt"
  P="$R/src/com/example/ModuleA"
}

_junit() {
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1
}

@test "TC1: the template has its README, the component, both pure classes, their tests and the permission request, and a source for the type" {
  # Named mutation: drop BModuleACleanup from templates/stopped-cleanup/ModuleA-rt/module-include.xml -> the type is not registered.
  for f in "$T/README.md" "$P/BModuleACleanup.java" "$P/model/StopSequence.java" "$P/model/ShutdownWait.java" \
           "$R/srcTest/test/com/example/ModuleA/model/StopSequenceTest.java" \
           "$R/srcTest/test/com/example/ModuleA/model/ShutdownWaitTest.java" \
           "$R/module-include.xml" "$R/module.lexicon" "$R/module-permissions.xml"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  n=0
  while IFS= read -r cls; do
    n=$((n+1))
    [ -f "$R/src/${cls//.//}.java" ] || { echo "no source for $cls"; false; }
  done < <(grep -o 'class="[^"]*"' "$R/module-include.xml" | sed 's/class="//; s/"$//')
  [ "$n" -eq 1 ]
  grep -q '<name>MANAGE_EXECUTION</name>' "$R/module-permissions.xml"
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles "$T"
  [ "$status" -eq 1 ]
}

@test "TC2: the pure tests pass: the order, a failed step, a second run, an interrupt, the bound, the grace period" {
  # Named mutation: make StopSequence.run() return at the first failed step -> the steps after it never run and two tests fail.
  [ -n "$(_junit)" ] || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$R"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (10 tests)"* ]] || { echo "$output"; false; }
}

@test "TC3: the pure classes and their tests compile as Java 8 without Baja, with no lint warning" {
  # Named mutation: a var or a List.of in StopSequence.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  junit="$(_junit)"
  [ -n "$junit" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$P/model/StopSequence.java" "$P/model/ShutdownWait.java" \
    "$R/srcTest/test/com/example/ModuleA/model/StopSequenceTest.java" \
    "$R/srcTest/test/com/example/ModuleA/model/ShutdownWaitTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "TC4: the source has no WARN under the queue, thread and subscribe lints (--strict) and lint-timers PASSes timer-ticket" {
  # Named mutation: drop the 'if (ticket != null) ticket.cancel();' line from cancelTimers() -> lint-timers WARNs timer-ticket.
  for l in lint-unbounded-queue lint-unbounded-thread lint-subscribe-without-unsubscribe lint-intrinsic-lock; do
    run "$KIT/toolbelt/$l.sh" --strict "$R/src"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
  run "$KIT/toolbelt/lint-timers.sh" "$R/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"PASS  timer-ticket"* ]] || { echo "$output"; false; }
  [[ "$output" != *"WARN  timer-ticket"* ]] || { echo "$output"; false; }
  [[ "$output" != *"FAIL "* ]] || { echo "$output"; false; }
}

@test "TC5: stopped() runs timers, then executors, then subscriptions, as three steps of one sequence, and super.stopped() last" {
  # Named mutation: swap the `.step("timers"` and `.step("executors"` lines in BModuleACleanup.stopped() -> the order test fails.
  w="$P/BModuleACleanup.java"
  t="$(grep -n '\.step("timers"' "$w" | cut -d: -f1)"
  e="$(grep -n '\.step("executors"' "$w" | cut -d: -f1)"
  s="$(grep -n '\.step("subscriptions"' "$w" | cut -d: -f1)"
  r="$(grep -n '^      \.run();' "$w" | cut -d: -f1)"
  z="$(grep -n '^    super.stopped();' "$w" | cut -d: -f1)"
  [ -n "$t" ]
  [ -n "$e" ]
  [ -n "$s" ]
  [ -n "$r" ]
  [ -n "$z" ]
  [ "$t" -lt "$e" ]
  [ "$e" -lt "$s" ]
  [ "$s" -lt "$r" ]
  [ "$r" -lt "$z" ]
  grep -q 'ShutdownWait.within(closing, GRACE_MILLIS)' "$w"
  grep -q 'subscriber.unsubscribeAll()' "$w"
  grep -q 'ticket.cancel()' "$w"
  [ "$(grep -n '^    super.started();' "$w" | cut -d: -f1)" -lt "$(grep -n 'ExecutorUtil.newSingleThreadBackgroundExecutor' "$w" | cut -d: -f1)" ]
  code="$(sed -E '/^[[:space:]]*(\/\*|\*)/d; s://.*$::' "$w")"   # the code, with comment lines and line comments gone
  run grep -nE 'new Thread\(|Executors\.|synchronized \(this\)' <<<"$code"
  [ "$status" -eq 1 ]
}

@test "TC6: logic-authoring.md names the template and the order in its 'Tear down in stopped()' bullet" {
  # Named mutation: delete the 'Order of the release' sub-bullet from types/logic-authoring.md -> the guide does not name the template.
  grep -q 'templates/stopped-cleanup/' "$KIT/types/logic-authoring.md"
  grep -q 'Order of the release' "$KIT/types/logic-authoring.md"
  grep -q 'templates/stopped-cleanup' "$KIT/templates/named-executor/README.md"
}
