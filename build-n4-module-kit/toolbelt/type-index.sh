#!/usr/bin/env bash
# type-index.sh — builds and queries the per-version index of an install's types, slots, flags and defaults (issue #1557).
#
# lint-type-spec and lint-slot-name read it: a module:Type, a slot name or a default that is not in the install's own registry is found when the
# lint runs, not when the module loads. The index is facts only (names, classes, slot kinds, value classes, flags and the @NiagaraProperty default
# literal, and each module's lexicon key names), never Tridium source text or a lexicon value, and it is written to ${NIAGARA_TYPEINDEX_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/typeindex}/<version>.json,
# outside every repository. [ev: issue #1557] [ev: issue #1271]
#
# Sources (read-only): the META-INF/module.xml of every <niagara-home>/modules/*.jar (module:Type -> class, vendor, vendorVersion, dependencies) and, from the same jar, its root
# lexicon (<module.xml name>.lexicon, else module.lexicon) for the key names only (language lexicon jars name other modules' files and are not read);
# the .bajadoc XML (class, superclass, <property>, <action>, <topic>) of docDeveloper-doc.jar, or of each --bajadoc <dir>; and, with --source <dir>, the
# docSource Java files for the defaultValue of @NiagaraProperty and @NiagaraAction and the slots of a class with no bajadoc.
# A slot's flags are the letters of javax.baja.sys.Flags its .bajadoc states ("-": none), else those of its annotation; unknown when
# neither states them. An index built before this has no flags: run build again. `slots` does not print them.
#
# Usage:  type-index.sh [build] --niagara-home <dir> [--bajadoc <dir>]... [--source <dir>] [--out <dir>]
#         type-index.sh check [--version <v>] [--index-dir <dir>]
#         type-index.sh slots [--version <v>] [--index-dir <dir>] [--kind property|action|topic] <module:Type>
#   Row:  build   type-index: <version>: <n> types in <n> modules, <n> classes, <n> slots (<n> properties, <n> actions, <n> topics), <n> defaults, <n> lexicon keys -> <file>
#         check   type-index: <version>: <n> types in <n> modules
#         slots   <name><TAB><kind><TAB><value class><TAB><default><TAB><declaring class>, the type and its superclasses, nearest first
#   Exit: 0  done · 3  usage/env (no module.xml in the install, an unreadable jar or index, a type not in the index) · 4  no index for the version
#         ("type-index: type index not available, run type-index"): never a pass, a lint that needs it exits 4 as well
#
# Implementation: the Go module at <repo>/go (go/internal/typeindex, go/cmd/type-index). This wrapper is the stable entry point: go/go-tool.sh
# `go_tool_bin` builds go/bin/type-index when it is missing or older than a Go source, then this script execs it. Needs `go` on PATH to build
# (exit 3 otherwise).
set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'type-index: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" type-index)" || exit 3
exec "$BIN" "$@"
