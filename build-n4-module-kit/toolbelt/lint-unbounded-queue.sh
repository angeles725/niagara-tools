#!/usr/bin/env bash
# lint-unbounded-queue.sh — WARNs `new Queue()` and `new CoalesceQueue()` with no size in a file that uses a Worker,
# and the unbounded JDK executors and queues in any file.
#
# Both no-argument constructors give a max size of Integer.MAX_VALUE (javax/baja/util/Queue.java:35-37,
# CoalesceQueue.java:37-39): a queue behind one blocked worker grows in the heap without limit. The station's own
# alarm service fails that way: one shared worker behind an unbounded CoalesceQueue, so a recipient that blocks
# stalls all routing and the queue fills the heap (block 667 §667.2, §667.3). types/platform.md asks for bounded
# queues; pass a size, `new Queue(200)`, and decide what a full queue does (enqueue throws QueueFullException).
# [ev: issue #1204] [ev: corpus B667 §667.2] [ev: corpus B667 §667.3]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only).
# Java is read as code: a call in a // or /* */ comment, a Javadoc or a string never matches, and a call split across
# lines (`new\n  Queue ( )`) is one call, reported at its `new`. A row is a `new Queue()` or `new CoalesceQueue()`
# (a package-qualified name too) with an empty argument list, in a file that names Worker or BWorker as an identifier.
# The queue is not followed to the worker: a file with a Worker and an unrelated no-argument queue gets a row, and a
# queue handed to a worker defined in another file is not seen. The JDK has the same shape, and a row needs no Worker
# there (issue #1565 D2): Executors.newSingleThreadExecutor( and Executors.newFixedThreadPool( (any arguments: the
# pool queues in an unbounded LinkedBlockingQueue), `new LinkedBlockingQueue()` and `new LinkedBlockingDeque()` with no
# capacity (`new LinkedBlockingQueue<>(100)` is clean), and any `new ConcurrentLinkedQueue`, which has no bound.
# The fix is `new ThreadPoolExecutor(n, n, 0L, MILLISECONDS, new ArrayBlockingQueue<>(cap), factory, new AbortPolicy())`
# (fixtures/MinimalPan BPanOffload). Other collections used as queues are not read; lint-timers jdk-thread reads thread
# creation. Advisory: WARN, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/unboundedqueue on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-unbounded-queue <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-unbounded-queue.sh [--strict] <src-root>
#   Row:  WARN  lint-unbounded-queue  <file>:<line>  <new Queue()|new CoalesceQueue()> has no size, so its max size is Integer.MAX_VALUE ... (types/logic-authoring.md § Provider-in-service pattern)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: UQ1 -- dropping the empty-argument test WARNs new Queue(100) and new CoalesceQueue(100) too
# Mutation: UQ2 -- dropping the Worker condition WARNs a queue that feeds no worker
# Mutation: UQ3 -- matching the raw line (no comment/literal blanking) WARNs the commented and string calls
# Mutation: UQ5 -- requiring a Worker for the JDK rows too misses Executors.newFixedThreadPool( in a file with no Worker
# Mutation: UQ4 -- dropping the srcTest/test/build prune WARNs the queues in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-unbounded-queue: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-unbounded-queue "$@"
