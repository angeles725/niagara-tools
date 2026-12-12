#!/usr/bin/env bash
# lint-code-link-check.sh — WARNs a method that adds a link in code (linkTo, new BLink) and never calls checkLink.
#
# A link made in Workbench is validated: a second link into a writable's priority input, a type mismatch or a read-only
# target is refused. A link made in code with `linkTo(...)` or `add(name, new BLink(...))` skips that check (LinkCheck is
# run only by `checkLink`) and is accepted, so two sources can fan in to one slot with no arbiter (the slot holds the value
# of the last source that changed) or the station can hold a link it would have refused. The author asks for the check:
# `target.checkLink(source, sourceSlot, targetSlot, cx)` and require `isValid()`. [ev: issue #1253]
# [ev: code BComponent.java:1580] [ev: code BComponent.java:1767] [ev: code LinkCheck.java:425]
# [ev: corpus B1468 §1468.1]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is
# read as code: a call in a comment, a Javadoc or a string never matches. A -wb part is not read (Workbench code uses linkTo
# to wire widget events). Trigger: a method or constructor body (a lambda or anonymous class inside it included) that has
# `.linkTo(` with three or four arguments or `new BLink(` and no `checkLink(` call; one row per method, at the first trigger.
# Escape: a `// link-check-ok: <reason>` comment line directly above the method (annotation lines between are read past);
# a marker with no reason, one further up and one that trails code do not silence it. Advisory: WARN, never FAIL. The check
# is not required to be followed by an `isValid()` test, and a helper that checks is invisible (one method body only).
#
# Implementation: rule package go/internal/lint/rules/codelinkcheck on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-code-link-check <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-code-link-check.sh [--strict] <src-root>
#   Row:  WARN  lint-code-link-check  <file>:<line>  <Class>.<method>() adds a link in code with <linkTo(...)|new BLink(...)> and never calls checkLink(...): ... (types/logic.md § Link lifecycle)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: CLC1 -- dropping the checkLink( test WARNs a method that checks the link
# Mutation: CLC2 -- dropping the -wb skip WARNs Workbench widget wiring
# Mutation: CLC3 -- accepting a marker with no reason, or one that is not directly above the method, silences the method
# Mutation: CLC4 -- matching any linkTo( arity WARNs a linkTo of another meaning
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-code-link-check: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-code-link-check "$@"
