#!/usr/bin/env bats
# templates/subscriber (issue #1559 item 3): the tree, the pure test of VisibleSet, Java 8, the lints and the contract of the adapter.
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
  T="$KIT/templates/subscriber"
  R="$T/ModuleA-rt"
  P="$R/src/com/example/ModuleA"
}

_junit() {
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1
}

@test "TS1: the template has its README, the watcher, the pure set and its test, and the type has a source" {
  # Named mutation: drop BModuleAWatcher from templates/subscriber/ModuleA-rt/module-include.xml -> the type is not registered.
  for f in "$T/README.md" "$P/BModuleAWatcher.java" "$P/model/VisibleSet.java" \
           "$R/srcTest/test/com/example/ModuleA/model/VisibleSetTest.java" "$R/module-include.xml" "$R/module.lexicon"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  n=0
  while IFS= read -r cls; do
    n=$((n+1))
    [ -f "$R/src/${cls//.//}.java" ] || { echo "no source for $cls"; false; }
  done < <(grep -o 'class="[^"]*"' "$R/module-include.xml" | sed 's/class="//; s/"$//')
  [ "$n" -eq 1 ]
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles "$T"
  [ "$status" -eq 1 ]
}

@test "TS2: the pure test of VisibleSet passes: the first view, a scroll, the limit, hideAll, bad input" {
  # Named mutation: drop the limit cut in VisibleSet.show (next.size() < limit) -> a long view subscribes every row and two tests fail.
  [ -n "$(_junit)" ] || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$R"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (7 tests)"* ]] || { echo "$output"; false; }
}

@test "TS3: the pure set and its test compile as Java 8 without Baja, with no lint warning" {
  # Named mutation: a var or a List.of in VisibleSet.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  junit="$(_junit)"
  [ -n "$junit" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$P/model/VisibleSet.java" "$R/srcTest/test/com/example/ModuleA/model/VisibleSetTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "TS4: the source has no WARN under the subscribe, queue and thread lints (--strict)" {
  # Named mutation: delete the unsubscribeAll() in BModuleAWatcher.stopped() path (hide) -> lint-subscribe-without-unsubscribe WARNs.
  for l in lint-subscribe-without-unsubscribe lint-subscribe-in-loop lint-unbounded-queue lint-unbounded-thread lint-intrinsic-lock; do
    run "$KIT/toolbelt/$l.sh" --strict "$R/src"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
}

@test "TS5: the watcher keeps the contract: depth 0 in one batch, a bounded set, a release before super.stopped(), a private lock" {
  # Named mutation: change 'subscribe(change.toSubscribe.toArray(new BComponent[0]), 0, cx)' to depth 3 -> a whole-tree subscribe.
  w="$P/BModuleAWatcher.java"
  grep -q 'subscriber.subscribe(change.toSubscribe.toArray(new BComponent\[0\]), 0, cx)' "$w"
  grep -q 'subscriber.unsubscribe(change.toUnsubscribe.toArray(new BComponent\[0\]), cx)' "$w"
  grep -q 'new VisibleSet<BComponent>(LIMIT)' "$w"
  grep -q 'private final Object lock = new Object();' "$w"
  [ "$(grep -n '^    hide(null);' "$w" | cut -d: -f1)" -lt "$(grep -n '^    super.stopped();' "$w" | cut -d: -f1)" ]
  [ "$(grep -n '^    super.started();' "$w" | cut -d: -f1)" -lt "$(grep -n 'Subscriber.make(this::onEvent)' "$w" | cut -d: -f1)" ]
  code="$(sed -E '/^[[:space:]]*(\/\*|\*)/d; s://.*$::' "$w")"   # the code, with comment lines and line comments gone
  run grep -nE 'synchronized \(this\)|\.subscribe\([^)]*, *[1-9][0-9]*,' <<<"$code"
  [ "$status" -eq 1 ]
}

@test "TS6: the guides point at the template, and the wiring guide has the other-module example" {
  # Named mutation: delete the 'templates/subscriber/' pointer from types/logic-authoring.md -> the template is not found from the guide.
  grep -q 'templates/subscriber/' "$KIT/types/logic-authoring.md"
  grep -q 'templates/subscriber/' "$KIT/types/module-wiring.md"
  grep -q '^### 4.10 Watching another module' "$KIT/types/module-wiring.md"
  grep -q 'class BModuleAFollower extends BComponent' "$KIT/types/module-wiring.md"
}
