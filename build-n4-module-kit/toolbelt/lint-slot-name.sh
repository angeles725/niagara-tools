#!/usr/bin/env bash
# lint-slot-name.sh — WARNs a slot name used on a Niagara type that has no such slot, FAILs one held as another kind, and WARNs a property that says it mirrors a Tridium default and does not.
#
# A wrong slot name (getSlot("x") of a slot that is not there, set("x", ...) of an action, a BajaScript get('x') of a misspelt property) fails when the code runs, at best with a null. Every
# install ships the slots of every type: the bajadoc <property>, <action> and <topic> of docDeveloper (4.15.6.20: 7025 properties, 980 actions, 162 topics) and the @NiagaraProperty annotations of
# docSource. toolbelt/type-index.sh reads them once into a per-version index, and this lint reads the index. It also tells which slots are actions (type-index.sh slots --kind action),
# the answer a link-into-an-action check needs. [ev: issue #1557] [ev: issue #1271]
#
# Scans *.java, *.js, *.bog (zipped too) and *.palette under <root> (a module or a part), dot-dirs, srcTest/, build/, node_modules, vendor, dist and a part's own test/ and build/ not entered.
# Receivers are read, never guessed:
#   Java        getSlot, get, set, getProperty, getAction or getTopic with a string literal first argument on a variable declared in the file with a class the index knows (imports and wildcard
#               imports resolve it), on this, or on no receiver inside the file's one class when that extends such a class (its own @NiagaraProperty, @NiagaraAction and @NiagaraTopic names count)
#   BajaScript  get, getSlot, set, invoke or fire on a variable assigned from baja.$("module:Type"), the slot being the string argument or the slot: key of the object argument
#   .bog, palette  the n= of a <p> with no t= and no h= (a frozen property is saved bare, a dynamic slot carries its type) and of an <a>, under the nearest element that has a t= type
#   WARN  a name that is on no class of the chain (a dynamic slot is not in the index; BComponent, BComplex, BFolder and the other generic containers are not judged for a missing name)
#         Nor is a variable of a base class whose value is a subclass (BStruct, BWidget, BControlPoint, BWeeklySchedule, BOverride, BOffnormalAlgorithm, BRdbms).
#         Limit: slots a class adds at run time (BBacnetAnalog get("resolution"), a BProgram, a BLonData element) are not in the index and stay WARN rows.
#   FAIL  a name that is a slot of another kind (a property used as an action or the reverse): a frozen slot holds the name, so no dynamic one can
#   WARN  a @NiagaraProperty whose line above is `// tridium-default: module:Type.slot` (it says it mirrors that Tridium slot) and whose defaultValue differs from the docSource literal in the
#         index, white space aside; ADVISORY when the index was built without docSource (type-index.sh --source)
# `// slot-name-ok: <reason>` on the line above a Java or script line waives it. Not checked: a cast, a generic or a field of another class as the receiver, a name built at run time.
#
# Implementation: rule package go/internal/lint/rules/slotname on the shared engine go/internal/lint (go/README.md), reading go/internal/typeindex. This wrapper is the stable entry
# point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs `n4lint lint-slot-name <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-slot-name.sh [--strict] --version <version> [--index-dir <dir>] <root>
#   Row:  WARN  lint-slot-name  <file>:<line>  get("x") on <Type>: no slot "x" on <class> or its supertypes in the <version> index (a dynamic slot is not in it)[; did you mean "y"?] (types/module-wiring.md § 4.8)
#         FAIL  lint-slot-name  <file>:<line>  getAction("x") on <Type>: "x" is a property of <class>, not an action (...)
#         WARN  lint-slot-name  <file>:<line>  @NiagaraProperty "x": defaultValue "<a>" differs from the docSource default "<b>" of <module:Type>.<slot>, which "// tridium-default:" says it mirrors (...)
#   Exit: 0  clean or WARN-only · 1  any FAIL, or any WARN under --strict · 3  usage/env: no --version, a root with none of the files above, an unreadable or malformed file or index
#         · 4  no type index for the version ("lint-slot-name: type index not available, run type-index"): never a pass; report-module reports it as a SKIP row
# Mutation: SN1 -- reading a missing name on BComponent as a WARN flags every dynamic extension lookup
# Mutation: SN2 -- looking a slot up on the declared class only, not its supertypes, flags every inherited slot
# Mutation: SN3 -- not comparing the kind passes getAction("enabled") of a property
# Mutation: SN4 -- reading a <p> with a t= as a frozen property flags every dynamic child of a bog
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-slot-name: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-slot-name "$@"
