#!/usr/bin/env bash
# lint-subscribe-without-unsubscribe.sh — flags a Subscriber leak: a class that calls
# `.subscribe(` but never `unsubscribe`.
#
# A `Subscriber.subscribe(BComponent)` in started() holds a BIDIRECTIONAL reference to the
# watched component: the Subscriber keeps a List<BComponent> and the component keeps the
# Subscriber. Without a matching unsubscribe() in stopped(), the watched component cannot be
# GC'd, the handler keeps firing after the subscriber is removed, and enable/disable cycles
# stack DUPLICATE subscriptions. Use lease() for a transient read; BLink self-manages its
# subscription. See types/logic-authoring.md §Subscribe / unsubscribe symmetry rule.
# [ev: retro module-hardening-failure-modes-deltas Δ3] [ev: corpus B1122]
#
# Implementation: go/internal/lint/rules/subscribeleak on the Go lint engine (go/README.md); this wrapper execs
# `n4lint lint-subscribe-without-unsubscribe <args>`, built on demand by go/go-tool.sh (needs `go` on PATH, exit 3 otherwise). An
# unreadable sub-directory prints the env line, then the listed files' rows, exit 3 (as awk_lint_strip_run did).
#
# Usage:  lint-subscribe-without-unsubscribe.sh [--strict] <src-root>
#   Scans *.java under <src-root>, dot-dirs pruned. Matches the code only: comments, Javadoc and
#   literal text never count (a commented-out subscribe never WARNs, a commented or quoted
#   unsubscribe never pairs a leak) and a `//` inside a string never hides the rest of a line.
#   Per RECEIVER: a `recv.subscribe(` call with no `recv.unsubscribe(` / `recv.unsubscribeAll(` anywhere in the
#   same file is the leak shape; one row per unpaired receiver, at its first subscribe call. The receiver is the
#   last name before the dot (`this.sub.subscribe(` and `sub.subscribe(` are one), the called method's name for
#   `getSub().subscribe(`, and a call with no dot is on the object itself (`subscribe(c)` pairs `unsubscribe(c)`).
#   The calls are read as tokens, so `.subscribe (` with spaces, or a dot at the start of the next line, counts, and
#   a method declaration `void subscribe(` is not a call. An unsubscribe of another receiver pairs nothing.
#   Row:   WARN  lint-subscribe-without-unsubscribe  <file>:<line>  <trimmed source>
#   Exit:  0  no WARN (clean) or WARN-only · 1  any WARN under --strict · 3  usage/env
#
# Heuristic (advisory, hence WARN not FAIL): a receiver that both subscribes and unsubscribes in the file is
# assumed paired; one that only subscribes is the leak candidate a reviewer must confirm. The lint does not follow
# a receiver passed to another class, nor judge that the unsubscribe is reached from stopped().
# VCS-free by design; kit-links.bats L2 enforces the no-VCS rule.
# Mutation: SWU5 -- matching the raw line (no comment/literal blanking) lets a commented unsubscribe pair a leak
# Mutation: SWU6 -- pairing per file (any unsubscribe clears every receiver) passes a second subscriber that leaks
# Mutation: SWU2 -- drop the unsubscribe-absent guard so a file WITH unsubscribe still WARNs
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-subscribe-without-unsubscribe: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-subscribe-without-unsubscribe "$@"
