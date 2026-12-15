#!/usr/bin/env bash
# lint-type-spec.sh — FAILs a module:Type in code, a .bog, a palette, a .px or module-include.xml that is not in the type registry of the Niagara version the module targets, a lexicon key the install lacks, and a dependency floor the install cannot meet.
#
# A type name that does not exist (an invented module:TypeName, a misspelt one, a type of another version) was found only when the module ran: Sys.getType threw, an agent never
# registered, a bog or palette entry loaded as an unresolved type. The registry ships with every install: the META-INF/module.xml of each module jar maps module:Type to its class
# (4.15.6.20: 8826 types in 552 modules). toolbelt/type-index.sh reads it once into a per-version index outside the repository, and this lint reads the index, not the install.
# [ev: issue #1557]
#
# Scans *.java, *.js, *.bog (zipped too), *.px, *.palette, module-include.xml and *.gradle.kts under <root> (a module or a part), dot-dirs, srcTest/, build/, node_modules, vendor, dist and a
# part's own test/ and build/ not entered. A spec is a whole string literal of the form module:Type (the Type starts upper-case), the type of a BQL `from` clause inside a literal, a
# .bog, .px or palette t= or media= attribute (the module read through the m="prefix=module" declarations) and the type= of an <on> in module-include.xml.
#   FAIL  a spec in a type context (the argument of Sys.getType, loadType and the like, @AgentOn, a BQL from clause, an XML attribute, baja.$ in script) whose module is in the registry and
#         whose type is not; the nearest type names are given ("did you mean alpha:Point?"); and a spec of this module's own name that no module-include.xml of it declares
#   WARN  a spec in a type context whose module is not in the registry (not installed, or misspelt); the same text in any other string, only when its module is in the registry
#         ("Mode:Auto" is no type)
# The module's own types are the <type name> lines of its module-include.xml files (beside, above or among the sources, and the sibling parts); with none found, nothing is judged
# about the module's own name. `// type-spec-ok: <reason>` on the line above a Java or script line waives it. Not checked: a spec built at run time, a .px element named by its type.
#
# Lexicon keys (the index holds each module's key names, never a value; types/module-wiring.md § 4.9): %lexicon(module:key)% in any scanned file, Lexicon.make("m").getText("k") (get, getHtmlSafeText),
# the same through a variable bound by Lexicon.make("m") or LexiconModule.make("m"), and new LocalizableRuntimeException("m", "k", ...) / toLocalizable("m", "k"). A key in the registry's lexicon of that
# module, or in the module's own module.lexicon / <module>.lexicon files, is present.
#   FAIL  a getText, getHtmlSafeText, exception or %lexicon()% key that neither has (the nearest keys are given)      WARN  the same through Lexicon.get (null is its answer), a key absent from the
#         module's own lexicon, a module the registry lacks      SKIP  an index built before lexicons were recorded: one row, with the type-index.sh command that rebuilds it; nothing is judged
# Dependencies: a part build script (*.gradle.kts with a moduleManifest) is read for ":module[:floor]" and "Tridium:module[:floor]" forms (api(":baja:4.14.0")).
#   FAIL  a floor above the version the install has of that module (the module cannot load there)      WARN  a floor below its major.minor (API added since is unchecked); a registry type in a type
#         context (Sys.getType, @AgentOn, BQL from, a t= attribute) of a part whose script declares no dependency on the type's module (baja, nre and the module's own parts excepted)
#   A dependency written with no floor (the plugin stamps it) and a file with no build script above it are not judged. Row: FAIL  lint-type-spec  <script>:<line>  <module> floor <f> is above <v>, the <module> version of the <version> install: ...
#
# Implementation: rule package go/internal/lint/rules/typespec on the shared engine go/internal/lint (go/README.md), reading go/internal/typeindex. This wrapper is the stable entry
# point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs `n4lint lint-type-spec <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-type-spec.sh [--strict] --version <version> [--index-dir <dir>] <root>
#   --version  the build's target, a registered version (4.15.6.20) or its major.minor (4.15: the greatest indexed 4.15.x)
#   Row:  FAIL  lint-type-spec  <file>:<line>  <module:Type> is not a type of module <module> in the <version> registry[; did you mean ...?] (types/module-wiring.md § 4.7)
#         WARN  lint-type-spec  <file>:<line>  <module:Type>: module <module> is not in the <version> registry (not installed, or a misspelled module name) (...)
#   Exit: 0  clean or WARN-only · 1  any FAIL, or any WARN under --strict · 3  usage/env: no --version, a root with none of the files above, an unreadable or malformed file or index
#         · 4  no type index for the version ("lint-type-spec: type index not available, run type-index"): the lint never passes without one; report-module reports it as a SKIP row
# Mutation: TS1 -- reading every string literal as strong makes "Mode:Auto" a WARN and any known-module string a FAIL
# Mutation: TS2 -- not reading the m= prefixes of a .bog reads b:Folder as module b and WARNs every typed element
# Mutation: TS3 -- treating a missing index as clean passes a build the lint never checked
# Mutation: TS4 -- judging the module's own name against the registry only FAILs every type the module declares itself
# Mutation: TS5 -- judging a key absent from the index without reading the module's own module.lexicon FAILs every key the module declares itself
# Mutation: TS6 -- treating an index with no lexicon as 'every key is present' passes keys that were never checked
# Mutation: TS7 -- reading a dependency floor of a root build script (no moduleManifest) judges a script that declares no part's dependencies
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-type-spec: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-type-spec "$@"
