#!/usr/bin/env bash
# lint-async-audit.sh — WARNs a visible ASYNC action whose class keeps no Context in post(), so a queued run leaves no audit record.
#
# An action flagged ASYNC on the DEFAULT post() is queued with its Context dropped (BComponent.java:590-593 in 4.14,
# :1259-1262 in 4.15.6.20), the engine runs it
# with a null Context (EngineManager.java:310), and the framework writes the audit record only when the Context has a user
# (EngineUtil.java:33-35): no record, even when a logged-in user invoked it. A post(Action, ...) override that queues
# `new Invocation(this, action, arg, cx)` keeps the Context (Invocation.java:24-26), so the run is permission-checked and
# audited. A command that must be traceable is synchronous, keeps the Context in post(), or its handler writes its own record.
# WARN rows, on the action's name line, for an action declared through the NiagaraAction annotation with Flags.ASYNC and without
# Flags.HIDDEN, in a class with no post(Action, ...) override whose `new Invocation(...)` ends in the Context parameter; a
# handler that calls getAuditor() or builds an AuditEvent writes its own record and clears the row; a do<Name> the file does
# not hold (inherited) is not judged. A post() override that queues an Invocation without the Context still WARNs. This is
# the lint for rule A6 of docs/module-best-practices.md § 7. Only named flags are read (Flags.ASYNC, a static import), not
# numeric flag values, as the sibling lints read them. WARN only, never FAIL.
# [ev: issue #1208] [ev: corpus B1471 §1471.3.4] [ev: corpus B1477 §1477.2]
#
# Implementation: rule package go/internal/lint/rules/asyncaudit on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-async-audit <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-async-audit.sh [--strict] <src-root>...
#   Row:  WARN  lint-async-audit  <file>:<line>  ASYNC action "x" is visible and the class has no post() override that queues new Invocation(this, action, arg, cx) ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: AA1 -- judging a HIDDEN action WARNs an internal timer callback
# Mutation: AA2 -- ignoring a post() override that queues the Context WARNs the sanctioned pattern
# Mutation: AA3 -- accepting an Invocation that does not end in the Context parameter clears a queued run that keeps no Context
# Mutation: AA4 -- ignoring the handler's own getAuditor() record WARNs an action that writes its own record
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-async-audit: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-async-audit "$@"
