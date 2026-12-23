#!/usr/bin/env bash
# lint-deprecated-api.sh — FAILs a build that uses an API deprecated in the Niagara version it targets; WARNs for the next version (--next).
#
# Nothing told a module author that a call is deprecated in the version the module is built for, or will be after an upgrade. Each version has a
# bajadoc deprecated list: 4.13.2.18 holds 189 entries, 4.14.0.162 208 (1 interface, 38 classes, 22 fields, 142 methods, 5 constructors), 4.15.6.20
# 1,224 (923 of the new ones under javax.baja.bacnet), and a review of two production modules had to write its own parser to learn that both were
# clean. The lists are data/deprecated-api/<version>.tsv (kind, member, the page's replacement text), rebuilt by toolbelt/gen-deprecated-api.sh from
# the bajadoc copies. [ev: issue #1255] [ev: doc bajadoc/deprecated-list.html of 4.13.2.18, 4.14.0.162 and 4.15.6.20]
# [ev: doc module-api-conformance-2026-11-30 §2, §6 K1] [ev: doc types/module-wiring.md § Deprecated API]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a name in
# a comment, a Javadoc or a string never matches. --version names the build's target: a registered version (4.14.0.162) or its major.minor (4.14); the
# kit records it as `niagara_target` in the module's build-state envelope (#1158) and report-module passes its --target-version. --next <version> adds
# the entries that version deprecates and the target does not. Rows (one per use and entry, at its line; the first row names the lists used):
#   FAIL  an import of a deprecated type; a use whose receiver resolves to the class of a deprecated member with the same arity: a static call or
#         field through an imported class (explicit, or a wildcard whose package holds an entry), an instance call on a name the file declares with
#         such a class, an unqualified, this. or super. call in a class that extends one (the file's own classes are followed to their imported
#         superclass), a constructor. A method the class itself declares with that name and arity is the class's own call, not the deprecated one.
#   WARN  a call that may be another overload: the deprecated one takes a Collection and the file does not show the argument's type
#   WARN  the same as FAIL for an entry that --next adds (the version after the target; it never changes the exit status without --strict)
# A receiver that does not resolve is NOT judged: a name-only match is noise (24 such pairs in the research probe, all false), so a List's add or a
# toString() gives no row. The row prints the page's replacement text. Limits: a regex-level resolver, not a compiler: a name that is a field of a
# superclass in another file, a lambda parameter, an overload that differs only by parameter types and a call chain are not resolved.
# Out of scope: deprecated BajaScript forms (lint-bajascript-calls), com.tridium use (lint-private-api-import), fixing the call.
#
# Implementation: rule package go/internal/lint/rules/deprecatedapi on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-deprecated-api --data <kit>/data/deprecated-api <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-deprecated-api.sh [--strict] --version <version> [--next <version>] [--data <dir>] <src-root>
#   Row:  ADVISORY  lint-deprecated-api  <root>  checked against the deprecated list of Niagara <version> (<n> entries)[; next Niagara <version> (<n> entries)]
#   Row:  FAIL  lint-deprecated-api  <file>:<line>  <member> is deprecated in Niagara <version>: <replacement> (types/module-wiring.md § Deprecated API)
#   Row:  WARN  lint-deprecated-api  <file>:<line>  <member> is deprecated in the next version, Niagara <next> (the build targets <version>): <replacement> (...)
#   Exit: 0  clean (or WARN-only) · 1  any FAIL, or any WARN under --strict · 3  usage/env: no --version, a version with no list ("no deprecated list
#         for Niagara <v> (lists: ...)"), an unreadable list or source file. A root with no *.java is clean (report-module runs it on every artifact).
# Mutation: DA1 -- matching a call by its name alone FAILs a List's add and a toString()
# Mutation: DA2 -- ignoring the arity FAILs add(String) of a class whose deprecated overload is add(String, Command)
# Mutation: DA3 -- not reading the import of a deprecated type passes StringToIntMap
# Mutation: DA4 -- reading the next list as the target FAILs a use that only the next version deprecates
# Mutation: DA5 -- not following an in-file subclass to its imported superclass passes an unqualified call of the deprecated method
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-deprecated-api: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-deprecated-api --data "$here/../data/deprecated-api" "$@"
