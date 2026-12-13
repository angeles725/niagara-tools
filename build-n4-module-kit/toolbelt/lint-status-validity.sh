#!/usr/bin/env bash
# lint-status-validity.sh — WARNs a hand-written validity test that leaves out down and stale (isFault || isNull), and isOk() used to decide whether a value counts.
#
# Two tests on a point's status look like validity checks and are not. `isFault() || isNull()` accepts a value that is down, stale or
# disabled, so a dead sensor keeps feeding its last number into control math. `getStatus().isOk()` used to decide whether a value counts is
# false for any bit, alarm and overridden included, so good values are dropped. BStatus.isValid() is true when disabled, fault, down, stale
# and null are all clear; isOk() is bits == 0. Both methods exist in 4.13.2.18, 4.14.0.162 and 4.15.6.20. [ev: issue #1259]
# [ev: code BStatus.java:287-294] [ev: code BStatus.java:299] [ev: corpus B736 §736.3] [ev: corpus B1107] [ev: corpus B1141 §1141.3]
# [ev: doc module-best-practices §7 rule F12] [ev: doc bajadoc BStatus.html isValid isOk]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only); a -wb, -se or -doc
# part is not read (the rule is for -rt and -ux code). Java is read as code, one statement at a time: a call in a comment, a Javadoc or a
# string never matches. Row 1: a condition (the parenthesis of the statement's first if or while, else the statement) that calls
# isFault() and isNull() on one status expression (the same receiver text) and calls none of isDown(), isStale() or isDisabled() on any;
# the text suggests `!getStatus().isValid()`. Row 2: an isOk() on a getStatus() chain or on a local or parameter declared BStatus whose
# result gates a value: assigned to a variable named ok, valid or good in the statement, or tested in an if whose branch holds continue,
# break or return. A statement that calls an assert* method is not judged. One row per call, at its line.
# Escape: a `// status-ok: <reason>` comment line directly above the line of the row; a marker with no reason, one further up, one that
# trails code and a block comment do not silence it. Advisory: WARN, never FAIL.
# Limits: names only, no types are resolved (an isOk() on a receiver that is neither a getStatus() chain nor a BStatus local is not
# read) and the use of `ok` after `boolean ok = ...` is not followed. What a module does with an invalid value is not judged.
#
# Implementation: rule package go/internal/lint/rules/statusvalidity on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-status-validity <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-status-validity.sh [--strict] <src-root>
#   Row:  WARN  lint-status-validity  <file>:<line>  condition tests isFault() and isNull() of <status> but none of isDown(), ... | isOk() of <status> decides whether a value counts (...): ... (types/logic.md § status validity)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: SV1 -- reading isFault() and isNull() of different receivers WARNs two unrelated tests
# Mutation: SV2 -- not looking for isDown(), isStale() or isDisabled() WARNs the complete hand-written test
# Mutation: SV3 -- reading every isOk() WARNs a log call and a receiver that is no status
# Mutation: SV4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# Mutation: SV5 -- reading srcTest/ and the -wb and -se parts WARNs a test assertion and workbench code
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-status-validity: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-status-validity "$@"
