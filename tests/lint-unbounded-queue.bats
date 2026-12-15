#!/usr/bin/env bats
# lint-unbounded-queue.bats — `new Queue()` and `new CoalesceQueue()` with no size, in a file that hands queues to a
# Worker, WARN (issue #1204): the no-argument forms have a max size of Integer.MAX_VALUE, so behind one blocked worker
# the queue grows in the heap without limit (the station's own alarm service fails that way, corpus B667 §667.3). The
# rule's golden cases live in go/internal/lint/rules/unboundedqueue; the fixtures are tests/fixtures/lint-unbounded-queue.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-unbounded-queue.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-unbounded-queue"
  W='has no size, so its max size is Integer.MAX_VALUE: behind a Worker it grows in the heap for as long as the worker is blocked; pass a size, new Queue(200), and decide what a full queue does, enqueue throws QueueFullException (types/logic-authoring.md § Provider-in-service pattern)'
}

_row() { # <file> <line> <form>
  printf 'WARN  lint-unbounded-queue  %s:%s  %s %s' "$FX/$1" "$2" "$3" "$W"
}

@test "UQ-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-unbounded-queue.sh [--strict] <src-root>" ]
}

@test "UQ-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UQ1: new Queue() and new CoalesceQueue() beside a Worker WARN at their line; a size clears them (exit 0; 1 under --strict)" {
  # Mutation: UQ1 -- dropping the empty-argument test WARNs new Queue(100) and new CoalesceQueue(100) too
  run "$L" "$FX/worker"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row worker/A.java 6 'new Queue()')
$(_row worker/A.java 7 'new CoalesceQueue()')
$(_row worker/A.java 10 'new Queue()')" ]
  run "$L" --strict "$FX/worker"
  [ "$status" -eq 1 ]
}

@test "UQ2: a no-argument queue in a file with no Worker is clean" {
  # Mutation: UQ2 -- dropping the Worker condition WARNs a queue that feeds no worker
  run "$L" --strict "$FX/noworker"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UQ3: a call in a comment, a Javadoc or a string is clean" {
  # Mutation: UQ3 -- matching the raw line (no comment/literal blanking) WARNs the commented and string calls
  run "$L" --strict "$FX/notcode"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UQ4: a no-argument queue in test source (srcTest/, a part's test/ and build/) is clean" {
  # Mutation: UQ4 -- dropping the srcTest/test/build prune WARNs the queues in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UQ-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-unbounded-queue  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}

@test "UQ5: the JDK executors and queues are WARNed in a file with no Worker; a bounded executor and queue are clean" {
  # Mutation: UQ5 -- requiring a Worker for the JDK rows too misses Executors.newFixedThreadPool( in a file with no Worker
  mkdir -p "$BATS_TEST_TMPDIR/jdk"
  printf '%s\n' 'class A {' '  Object a = Executors.newFixedThreadPool(2, f);' '  Object b = new LinkedBlockingQueue<>(100);' \
    '  Object c = new LinkedBlockingQueue<Runnable>();' \
    '  Object d = new ThreadPoolExecutor(1, 1, 0L, MILLISECONDS, new ArrayBlockingQueue<>(8), f, new AbortPolicy());' '}' \
    > "$BATS_TEST_TMPDIR/jdk/A.java"
  run "$L" "$BATS_TEST_TMPDIR/jdk"
  [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:2  Executors.newFixedThreadPool() queues its work in an unbounded LinkedBlockingQueue"* ]]
  [[ "$output" == *"A.java:4  new LinkedBlockingQueue() has no capacity"* ]]
  run grep -c . <<<"$output"
  [ "$output" -eq 2 ]
}
