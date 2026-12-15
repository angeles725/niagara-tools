#!/usr/bin/env bats
# templates/bounded-queue (issue #1561 item 10): the tree, the pure test of BoundedOffer, Java 8, lint-unbounded-queue and the adapter contract.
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
  T="$KIT/templates/bounded-queue"
  R="$T/ModuleA-rt"
  P="$R/src/com/example/ModuleA"
}

_junit() {
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1
}

@test "TB1: the template has its README, the adapter, the policy, the pure offer and its test" {
  # Named mutation: delete model/FullPolicy.java -> the adapter and the offer no longer compile and the tree check fails.
  for f in "$T/README.md" "$P/IngestQueue.java" "$P/model/FullPolicy.java" "$P/model/BoundedOffer.java" \
           "$R/srcTest/test/com/example/ModuleA/model/BoundedOfferTest.java"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles "$T"
  [ "$status" -eq 1 ]
}

@test "TB2: the pure test of BoundedOffer passes: each policy, the two races, the counters, bad input" {
  # Named mutation: drop 'dropped.incrementAndGet()' after a failed retry in BoundedOffer (DROP_OLDEST) -> the race test reads 1, not 2.
  [ -n "$(_junit)" ] || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$R"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (8 tests)"* ]] || { echo "$output"; false; }
}

@test "TB3: the pure offer, the policy and the test compile as Java 8 without Baja, with no lint warning" {
  # Named mutation: a var or a List.of in BoundedOffer.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  junit="$(_junit)"
  [ -n "$junit" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$P/model/FullPolicy.java" "$P/model/BoundedOffer.java" "$R/srcTest/test/com/example/ModuleA/model/BoundedOfferTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "TB4: the source passes lint-unbounded-queue and lint-unbounded-thread under --strict (exit 0, no row)" {
  # Named mutation: 'new Queue(checked(capacity))' -> 'new Queue()' in IngestQueue.java: lint-unbounded-queue needs a Worker in the
  # file to WARN, so the mutation must also add 'Worker' as an identifier (the lint reads the file, not the queue's user).
  for l in lint-unbounded-queue lint-unbounded-thread; do
    run "$KIT/toolbelt/$l.sh" --strict "$R/src"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
}

@test "TB5: the adapter has no way to build a queue without a size, and a full Queue is answered by the policy" {
  # Named mutation: add a public IngestQueue(Queue, FullPolicy) constructor -> a caller can hand it new Queue().
  w="$P/IngestQueue.java"
  grep -q 'new Queue(checked(capacity))' "$w"
  grep -q 'new CoalesceQueue(checked(capacity))' "$w"
  grep -q 'private IngestQueue(Queue queue, FullPolicy policy)' "$w"
  grep -q 'catch (QueueFullException full)' "$w"
  grep -q 'return queue.dequeue() != null;' "$w"
  run grep -nE 'new (Coalesce)?Queue\(\)|dequeue\((-1|[0-9]+)\)' "$w"
  [ "$status" -eq 1 ]
}

@test "TB6: logic-authoring.md points at the template from the bounded-queue bullet" {
  # Named mutation: delete the 'templates/bounded-queue/' lines from types/logic-authoring.md -> the guide does not name the template.
  grep -q 'templates/bounded-queue/' "$KIT/types/logic-authoring.md"
  grep -q 'Give every queue behind a worker a size' "$KIT/types/logic-authoring.md"
}
