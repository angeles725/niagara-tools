#!/usr/bin/env bash
# lint-no-forced-gc.sh — WARNs System.gc(), Runtime.getRuntime().gc() and Runtime.gc() in module main source.
#
# A forced full collection pauses every thread of the JVM; on a single-core controller that stops the engine for as
# long as the pause lasts. The platform itself forces collections only in a few named places (the Spyder check on every
# call, the IRM check between retries, the system-monitor heap monitor every 15 minutes by default, the controller
# low-heap test, the Spyder load job); module code that does it adds to them. The console `gc` verb is not code and
# stays documented in types/diagnostics.md. [ev: issue #1326] [ev: corpus B1489 §1489.5.2]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only).
# Java is read as code: a call in a // or /* */ comment, a Javadoc, a string or a text block never matches, and a call
# split across lines (`System\n  .gc()`) is one statement, reported at its first line. A call is silenced by a
# `// gc-ok: <reason>` comment on the line directly above (a line holding nothing else); a marker with no reason, a
# marker further up and a comment that trails code do not silence it. Advisory: WARN, never FAIL, so a lab or
# install-time call can be kept with its reason.
#
# Implementation: rule package go/internal/lint/rules/noforcedgc on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-no-forced-gc <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-no-forced-gc.sh [--strict] <src-root>
#   Row:  WARN  lint-no-forced-gc  <file>:<line>  <System.gc()|Runtime.getRuntime().gc()|Runtime.gc()> forces a full collection ... (types/diagnostics.md § Forced garbage collection)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: NFG1 -- dropping the Runtime.gc() (or the getRuntime()) alternative leaves that form clean
# Mutation: NFG2 -- accepting a marker with no reason, or one that is not on the line above, silences the call
# Mutation: NFG3 -- matching the raw line (no comment/literal blanking) WARNs a commented or string call
# Mutation: NFG4 -- dropping the srcTest/test/build prune WARNs a call in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-no-forced-gc: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-no-forced-gc "$@"
