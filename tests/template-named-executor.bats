#!/usr/bin/env bats
# templates/named-executor (issue #1559 item 6): the tree, the pure test of BoundedExecutor, Java 8, the lints and the contract of the adapter.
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
  T="$KIT/templates/named-executor"
  R="$T/ModuleA-rt"
  P="$R/src/com/example/ModuleA"
}

_junit() {
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1
}

@test "TN1: the template has its README, the exporter, the pure executor and its test, the permission request, and a source for the type" {
  # Named mutation: drop BModuleAExporter from templates/named-executor/ModuleA-rt/module-include.xml -> the type is not registered.
  for f in "$T/README.md" "$P/BModuleAExporter.java" "$P/model/BoundedExecutor.java" \
           "$R/srcTest/test/com/example/ModuleA/model/BoundedExecutorTest.java" "$R/module-include.xml" \
           "$R/module.lexicon" "$R/module-permissions.xml"; do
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

@test "TN2: the pure test of BoundedExecutor passes: the bound, one task at a time, the name, the idle thread, bad input" {
  # Named mutation: swap ArrayBlockingQueue for LinkedBlockingQueue in BoundedExecutor -> the third task is accepted and the bound test fails.
  [ -n "$(_junit)" ] || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$R"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (5 tests)"* ]] || { echo "$output"; false; }
}

@test "TN3: the pure executor and its test compile as Java 8 without Baja, with no lint warning" {
  # Named mutation: a var or a List.of in BoundedExecutor.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  junit="$(_junit)"
  [ -n "$junit" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$P/model/BoundedExecutor.java" "$R/srcTest/test/com/example/ModuleA/model/BoundedExecutorTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "TN4: the source has no WARN under lint-unbounded-thread and lint-unbounded-queue (--strict) and no FAIL under lint-timers" {
  # Named mutation: Executors.newFixedThreadPool(1) in BModuleAExporter -> both unbounded lints WARN.
  for l in lint-unbounded-thread lint-unbounded-queue; do
    run "$KIT/toolbelt/$l.sh" --strict "$R/src"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
  run "$KIT/toolbelt/lint-timers.sh" "$R/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"FAIL "* ]] || { echo "$output"; false; }
}

@test "TN5: the exporter keeps the contract: a named bounded executor made in started(), shut down in stopped() before super, a counted refusal" {
  # Named mutation: delete the ExecutorUtil.shutdown(closing) call from stopped() -> the executor thread outlives the component.
  w="$P/BModuleAExporter.java"
  grep -q 'ConcurrencyUtil.defaultThreadFactory(THREAD_PREFIX)' "$w"
  grep -q 'BoundedExecutor.singleThread(CAPACITY, KEEP_ALIVE_MILLIS' "$w"
  grep -q 'ExecutorUtil.shutdown(closing)' "$w"
  grep -q 'catch (RejectedExecutionException full)' "$w"
  [ "$(grep -n '^    executor = null;' "$w" | cut -d: -f1)" -lt "$(grep -n 'ExecutorUtil.shutdown(closing)' "$w" | cut -d: -f1)" ]
  [ "$(grep -n 'ExecutorUtil.shutdown(closing)' "$w" | cut -d: -f1)" -lt "$(grep -n '^    super.stopped();' "$w" | cut -d: -f1)" ]
  [ "$(grep -n '^    super.started();' "$w" | cut -d: -f1)" -lt "$(grep -n 'BoundedExecutor.singleThread' "$w" | cut -d: -f1)" ]
  run grep -nE 'new Thread\(|Executors\.' "$w"
  [ "$status" -eq 1 ]
}

@test "TN6: logic.md has the Named executors section, names the template and the two Niagara classes" {
  # Named mutation: rename the 'Named executors' heading in types/logic.md -> the guide no longer names the template.
  grep -q '^### Named executors' "$KIT/types/logic.md"
  grep -q 'templates/named-executor/' "$KIT/types/logic.md"
  grep -q 'newSingleThreadBackgroundExecutor' "$KIT/types/logic.md"
  grep -q 'defaultThreadFactory' "$KIT/types/logic.md"
}
