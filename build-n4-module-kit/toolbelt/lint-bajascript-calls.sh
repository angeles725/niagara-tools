#!/usr/bin/env bash
# lint-bajascript-calls.sh — WARNs a BajaScript call form that cannot work (Complex.set with a bare value) and the deprecated forms (ok:/fail:, baja.lex, getValueOf).
#
# `set` on a BajaScript component takes one object literal, `{slot, value}`, and the value must be a baja value. A call such as `p.set(23.5)`
# cannot work on any version: the argument is not an object literal, so `slot` and `value` are undefined, and the error surfaces as "Cannot
# read properties of undefined (reading 'getName')" (argument validation is off on a production station). A module that meets this message can
# conclude that "set is broken on this platform version" and fall back to its own REST route for good, hiding the real error. A JavaScript
# number is rejected even in the literal form ("Can only set BValue Types as Component Properties"): use baja.Double.make(v). [ev: issue #1261]
# [ev: doc baja.Complex.txt:1071-1104] [ev: doc baja.txt:1108-1124] [ev: code Complex.js:663-667, :710, :385-392] [ev: code bajaUtils.js:274-288]
# [ev: corpus B171 §171.2] [ev: doc module-api-conformance §11h, §2, §6 K11] The `webdev`-off reading of the production message is [INFER].
#
# Scans *.js under <src-root> (*.min.js, dot-dirs, build/, node_modules/, vendor/ and dist/ not entered). Read as tokens: a comment, a string or a
# regex never matches. Only a file that is BajaScript is read: it names `baja` (a name that is not a property, or a module id baja!, baja/ or
# bajaScript). Rows, one per call, at its line: (a) `.set(` with one argument that is not an object literal, on a receiver that is a parameter of a
# function given to then( or as an ok: callback, a variable initialised from an expression that names baja, or a name the file never declares;
# (b) an object literal given to `.set(` or `.invoke(` with a `slot` key and a `value` key whose value is a number or a string literal; (c) an `ok:`
# or `fail:` key in an object literal given to set, invoke, get, resolve, loadSlots, subscribe, unsubscribe, unsubscribeAll or serverSideCall (both
# are "Deprecated: use Promise"); (d) `baja.lex(` (deprecated for the lex module); (e) `.getValueOf(` (deprecated in 4.15).
# Escape: a `// bajascript-ok: <reason>` comment line directly above the line of the call; a marker with no reason, one further up and one that
# trails code do not silence it. Advisory: WARN, never FAIL.
# Limits: no type inference on the receiver beyond the file; a callback bound to a name first is not followed. Whether a fallback is right (a
# permission denial is not a transport error) is not judged: the guide says so.
#
# Implementation: rule package go/internal/lint/rules/bajascriptcalls on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-bajascript-calls <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-bajascript-calls.sh [--strict] <src-root>
#   Row:  WARN  lint-bajascript-calls  <file>:<line>  <what is wrong with the call> (types/frontend-standard.md § BajaScript call forms)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env (a root with no *.js is clean: a -ux part with no script has nothing to check)
# Mutation: BSC1 -- reading every .set( with one argument WARNs a Map, an Immutable store and a variable that never came from baja
# Mutation: BSC2 -- dropping the value-literal test WARNs a set({slot, value: baja.Double.make(v)}) call
# Mutation: BSC3 -- reading ok: and fail: in any object literal WARNs a plain options object that no BajaScript call receives
# Mutation: BSC4 -- reading a file that does not name baja WARNs a store.set(key) of another library
# Mutation: BSC5 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-bajascript-calls: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-bajascript-calls "$@"
