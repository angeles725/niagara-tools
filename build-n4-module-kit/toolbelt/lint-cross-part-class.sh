#!/usr/bin/env bash
# lint-cross-part-class.sh — WARNs an -rt class that loads a class of its own -ux or -wb part by name (Class.forName, loadClass).
#
# Each module part is its own jar and its own class loader and sees only its declared dependencies, and an rt part must not
# depend on ux. A `Class.forName("com.acme.mod.ux.Helper")` in rt either fails at run time (a catch then turns it into a
# warning at every start) or works only on a station where both parts happen to be loaded, and it hides the missing
# dependency. Move what rt needs into rt, or have the ux part register itself with the rt service. [ev: issue #1265]
# [ev: corpus B617] [ev: corpus B630]
#
# Scans every *.java under a -rt, -ux or -wb part's src/ of <module-root> (srcTest/, test/, build/ and dot-dirs not entered).
# Java is read as code. Trigger: in an -rt file, `Class.forName(` or `.loadClass(` whose first argument is a plain string
# literal (no concatenation, no call on it, no escape) whose package (the literal up to its last dot, a `$Inner` suffix dropped)
# is a package that a file of a -ux or -wb part of the same module declares and no -rt file of it declares (a split package is
# visible to rt). The parts of a module are those that share the directory holding them. A JDBC driver name, a computed name
# and a class of rt itself are clean. Escape: a `// cross-part-ok: <reason>` comment line directly above the call's line; a
# marker with no reason, one further up and one that trails code do not silence it. Advisory: WARN, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/crosspartclass on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-cross-part-class <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-cross-part-class.sh [--strict] <module-root>
#   Row:  WARN  lint-cross-part-class  <file>:<line>  <forName|loadClass>("<literal>") names a class of the -<ux|wb> part of this module: ... (types/structure.md § A class of another part loaded by name)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java under a part's src/
# Mutation: CPC1 -- dropping the Class.forName( read leaves the ux load clean (Helper$Inner)
# Mutation: CPC2 -- dropping the same-module test WARNs a ux class of another module under the same root
# Mutation: CPC3 -- dropping the declared-by-rt test WARNs a package both parts declare
# Mutation: CPC4 -- reading ux and wb files as callers WARNs a ux part that names its own classes
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-cross-part-class: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-cross-part-class "$@"
