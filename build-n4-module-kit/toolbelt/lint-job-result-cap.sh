#!/usr/bin/env bash
# lint-job-result-cap.sh — WARNs a job that adds one child per result to itself with no cap.
#
# A BSimpleJob or BJob that adds one component per result to itself keeps the whole result set in the heap until the JobService sweeps it,
# and the sweep removes finished jobs of one type only when more than three exist and the oldest finished at least 10 minutes ago, and runs
# on submit only. A discovery of a large network, or a job that mirrors a big table, can hold thousands of components for ten minutes or
# more. The platform's own discovery job adds one component per device or point to itself with no bound. Kit text bounded the callback a job
# is submitted from (lint-job-submit-in-callback) and nothing bounded what a job keeps. [ev: issue #1328] [ev: corpus B1489 §1489.4]
# [ev: code ServiceManager.java:37-38] [ev: code ServiceManager.java:383-423] [ev: code BBacnetDiscoverDevicesJob.java:149] [ev: corpus B1489 §1489.7]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a
# call in a comment, a Javadoc or a string never matches. A job class is one that extends BSimpleJob or BJob, or a class of the same file that
# extends one (followed within the file). A row is an add( on the job itself (no receiver, or this.) with two, three or five arguments inside a
# for, while, do or forEach( body of a job class that names no cap. One row per add, at its line.
#   Cap in the class: an identifier named like max, limit or cap (a constant or a slot: MAX_RESULTS, maxResults, resultLimit, RESULT_CAP) anywhere
#                     in the class; or a break or return under an if whose condition compares with a number (`if (n >= 200) break;`).
#   Bounded loop:     a classic for whose condition, or a while whose condition, holds a number or an upper-case constant (`i < 4`, `n < MAX`);
#                     an enhanced for over an upper-case constant. A job that adds a fixed number of children is clean.
# Escape: a `// job-cap-ok: <the bound>` comment line directly above the line of the add names why the set is bounded; a marker with no reason,
# one further up, one that trails code and a block comment do not. Advisory: WARN, never FAIL.
# Limits (one class, no data flow): a cap in another class, a loop bounded by a variable that holds a small number and an add through a helper
# are not seen; a collection's add (another receiver) is not read. Tuning the sweep is out of scope.
#
# Implementation: rule package go/internal/lint/rules/jobresultcap on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-job-result-cap <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-job-result-cap.sh [--strict] <src-root>
#   Row:  WARN  lint-job-result-cap  <file>:<line>  result-uncapped: add(<name>, ...) in a loop of the job <Class> keeps one child per result with no cap in the class: ... (types/logic-authoring.md § Job results)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: JRC1 -- dropping the loop walk WARNs an add outside a loop, and reading only for loops misses a forEach( and a while
# Mutation: JRC2 -- not reading a cap constant, a maxResults slot or a break on a count WARNs the capped jobs
# Mutation: JRC3 -- not reading a numeric or constant loop bound WARNs a job that adds a fixed number of children
# Mutation: JRC4 -- accepting a marker with no reason, or one that is not directly above, silences the add
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-job-result-cap: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-job-result-cap "$@"
