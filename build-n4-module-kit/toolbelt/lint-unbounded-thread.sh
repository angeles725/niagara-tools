#!/usr/bin/env bash
# lint-unbounded-thread.sh — WARNs a `new Thread(` or an unbounded Executors factory in main sources (exit 1 under --strict).
#
# Work that must leave the engine thread has three homes: Clock.schedule for a short timed callback, a BJob for a long
# run with progress and cancel, and a BWorker over a bounded Queue for a stream of work items. A bare `new Thread(` is
# none of them: nothing caps how many a caller starts and the framework never stops one a component started. The
# Executors factories are no better: newCachedThreadPool starts a thread for every task that finds none idle, and
# newFixedThreadPool and newSingleThreadExecutor queue in a LinkedBlockingQueue with no capacity. The Baja Queue's own
# no-argument constructor holds Integer.MAX_VALUE, so the bound is the argument. [ev: issue #1549]
# [ev: code javax/baja/util/Queue.java:9-15] [ev: code javax/baja/util/Worker.java:45-66]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:46-62
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java
# is read as code: a call in a comment or a string is not one. A row is each `new [pkg.]Thread(` and each
# `Executors.newCachedThreadPool(`, `newFixedThreadPool(` and `newSingleThreadExecutor(`, at its line. The `new Thread(`
# of a ThreadFactory's newThread(Runnable) is no row: that factory is how a bounded pool names its threads. A
# ThreadPoolExecutor over an ArrayBlockingQueue of a capacity is clean; an unbounded queue handed to one is
# lint-unbounded-queue's. Escape: `// unbounded-thread-ok: <reason>` on the comment line directly above, or at the end of
# the line; a marker with no reason, or one further up, does not. Advisory: WARN, never a verdict.
# Limits: one file, no data flow; a thread started through a helper or a static import is not read.
#
# Implementation: rule package go/internal/lint/rules/unboundedthread on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-unbounded-thread <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-unbounded-thread.sh [--strict] <src-root>
#   Row:  WARN  lint-unbounded-thread  <file>:<line>  <call> ... (types/background-worker.md § 2)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: UT1 -- dropping the new-Thread test leaves the thread fixture clean
# Mutation: UT2 -- reading every Executors method WARNs the scheduled pool and the thread factory
# Mutation: UT3 -- accepting a marker with no reason silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-unbounded-thread: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-unbounded-thread "$@"
