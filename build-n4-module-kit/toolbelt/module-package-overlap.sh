#!/usr/bin/env bash
# module-package-overlap.sh — read-only report of every Java package that two or more module jars of an installation's
# modules/ directory carry, with the module.xml dependency relation of each pair of jars.
#
# The N4 module class loader takes a class from the first dependency that holds it, and a later copy of the same class
# name is never loaded, with no error (types/third-party-libraries.md; corpus B1125). A package in two jars that do not
# depend on each other is therefore where an embedded library or a copied utility is shadowed: the jar that is loaded
# first wins, and which that is depends on the consumer's dependency order. A package in a module's -rt and -wb parts
# is the normal split and shows as "-wb -> -rt (direct)". [ev: issue #1581] [ev: corpus B1125]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/build.txt (an `uberjar` dependency is copied into the module jar)
#
# Usage:  module-package-overlap.sh [--counts] <modules-dir>
#   Row:  OVERLAP  <package>  <jar>, <jar>...  <n> same class  <relation>[; <relation>...]
#         relation = "<b> -> <a> (direct)" | "<b> -> <a> (via <c>, ...)" | "<a> and <b>: unrelated"
#         SUMMARY  module-package-overlap  <J> jars, <P> overlapping packages, <U> with an unrelated pair, <C> with a same class
#   --counts prints the SUMMARY row alone. "<n> same class" counts the class names that two or more of the jars hold.
#   Class entries only: META-INF/ and META-INF/versions/ are not read; nothing is written.
#   Exit: 0 the report is not a verdict · 2 usage (not one <modules-dir>, an unknown option) · 3 environment, a directory with no *.jar, a jar that cannot be read
#
# Implementation: the Go module at <repo>/go (go/internal/pkgoverlap). This wrapper is the stable entry point:
# go/go-tool.sh `go_tool_bin` builds go/bin/module-package-overlap when the binary is missing or older than a Go source,
# then this script execs it. Needs `go` on PATH to build (exit 3 otherwise). VCS-free by design.
set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'module-package-overlap: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" module-package-overlap)" || exit 3
exec "$BIN" "$@"
