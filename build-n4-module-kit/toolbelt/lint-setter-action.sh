#!/usr/bin/env bash
# lint-setter-action.sh — WARNs an action used as a setter, and a boolean command property that code sets back to false.
#
# Setting a slot and invoking an action are two contracts. A command sent as a property is lost when the value is already there (a set of an equal
# value returns before any callback), is saved in the bog and is audited as "Changed"; a state sent as an action leaves nothing for a graphic, a link
# or a restart to read; a command property set back to false is two writes, two change events and two audit rows. [ev: issue #1267]
# [ev: code ComplexSlotMap.java:637] [ev: code ComplexSlotMap.java:814] [ev: code ComponentSlotMap.java:1366] [ev: corpus B1477 §1477.2]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a call in a
# comment, a Javadoc or a string never matches. Two rows:
#   - setter-action: a visible (no HIDDEN flag) @NiagaraAction named `set` and an upper-case letter (setThreshold) whose do<Name> handler in the class is
#     one statement, a set call (set..., optionally on this) or a field assignment; the row is on the handler line. An action named reset whose handler
#     clears counters, a name like `setup`, a HIDDEN action, a handler of several statements and an action with no handler in the file are clean.
#   - pulse-property: in changed(Property p, ...), a branch `if (p == X)` (also X == p, p.equals(X), X.equals(p)) that sets X back to false: setX(false...),
#     set(X, BBoolean.FALSE) or setBoolean(X, false...) with no receiver or this; the row is on the call. A branch that sets another property or sets X
#     to true is clean (an unguarded write-back of any value is lint-changed-self-write).
# Advice: a property for what the station must remember or show (OPERATOR, with facets), an action for a command (CONFIRM_REQUIRED where it applies), a
# topic for "it happened" (types/actions.md § Property, action or topic). Escape: a `// setter-action-ok: <reason>` comment line directly above the
# handler (its annotations too) or the call; a marker with no reason, one that trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (names only, no types resolved): a handler that delegates to a helper and a write-back through a helper are not read.
#
# Implementation: rule package go/internal/lint/rules/setteraction on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-setter-action <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-setter-action.sh [--strict] <src-root>
#   Row:  WARN  lint-setter-action  <file>:<line>  setter-action: action "<name>", handler do<Name>() is one slot assignment: ... (types/actions.md § Property, action or topic)
#         WARN  lint-setter-action  <file>:<line>  pulse-property: changed() sets <X> back to false with <call>: a command property treated as a pulse ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: SA1 -- reading a handler of two or more statements as a setter WARNs the reset action that clears counters
# Mutation: SA2 -- dropping the HIDDEN test WARNs a hidden setter action
# Mutation: SA3 -- reading a set to true, or a set of another property, as a pulse WARNs the clean branch
# Mutation: SA4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-setter-action: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-setter-action "$@"
