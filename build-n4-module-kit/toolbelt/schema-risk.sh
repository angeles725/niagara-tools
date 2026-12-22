#!/usr/bin/env bash
# schema-risk.sh <before-dir> <after-dir>
# B795 §795.4 slot-diff survival classifier for Niagara N4 modules.
# Classifies each slot change between two module snapshots and returns the worst-cell verdict,
# so a saved-data-breaking change is caught BEFORE deploy (a .bog binds by name, ungated).
#
# Snapshot dir layout: module-include.xml + <pkg-path>/*.java  (B799 fixture shape).
# A slot is a @NiagaraProperty, @NiagaraAction or @NiagaraTopic annotation (written short or qualified, on any
# line), or a static field of type Property, Action or Topic with none, whatever initializes it; each class owns
# those of its own body and annotations. srcTest, and the build/ and test/ of a part, are not read. String,
# baja:String and BString are one type, as are the other primitive names and their B classes.
#
# The slots of a type are its own and those it inherits from the superclasses inside the snapshot. When the first
# superclass outside it differs between the sides, the row is `change_superclass  <Type> <before>-><after>:`
# (LOSSY): what each one gives is not compared. An `override = true` slot that is removed while its base is outside the snapshot is no loss.
#
# Documented limits (D4 L1-L4):
#   L1  Multiple simultaneous renames (>=2 removed + >=2 added) are not paired; they surface
#       as separate remove_slot_unknown + add_slot rows. Verdict unchanged (LOSSY-or-worse).
#   L2  remove_slot_complex (SAFE) and retype_complex (LOSSY) are unreachable by design:
#       every unresolved removal -> remove_slot_unknown (LOSSY), every unresolved retype ->
#       retype_unknown (OUTAGE). Never downgrade on uncertainty (B795 §795.2).
#   L3  An annotation whose parentheses never balance in its file, or whose name (or a property's type) is not
#       one string literal, and a slot-kind swap (property, action, topic at same name) emit UNKNOWN -> OUTAGE (`<unparsed>@<file>:<line>`
#       for the annotation; the lines after an unbalanced one are still read). No silent skips.
#   L4  The range of a @NiagaraEnum is compared by tag, what a .bog saves (BFrozenEnum.java:181-196): a removed or
#       renamed tag is remove_or_rename_enum_tag (OUTAGE: loading it throws, BEnumRange.java:326-338), a new one
#       add_enum_tag and a new ordinal renumber_enum_ordinals (both SAFE). A BDynamicEnum saves the ordinal
#       (BDynamicEnum.java:20): what a renumber does to one that uses this range is not detected. A range or tag
#       that is not read, or a range on one side only, is UNKNOWN (OUTAGE); a hand-written enum with no
#       @NiagaraEnum on either side has no range to compare.
#   L5  A property whose flags newly name TRANSIENT is add_transient (LOSSY: not saved, Flags.java:32-33); new
#       flags that are not Flags constants are UNKNOWN (OUTAGE). The flags of a field-only property that is
#       assigned outside its declaration, or added inside a helper method, are not read.
#   L6  A property that only a field declares has no known type: its retype is not detected.
#   L7  An annotation removed while its generated field stays reads as still there: run Slot-o-Matic first.
#   L8  A superclass not in the snapshot ends the chain: its slots are not compared; compare the part that holds it
#       (which compares them only when one of its own types is that class or extends it).
#   L9  Not followed: a static import of a base, a member type inherited as base, an import that changes which
#       class an unchanged type name means, symbolic links, the second name of one field declaration.
#
# Exit: 0=SAFE  1=LOSSY  2=OUTAGE  3=usage  4=env (unreadable snapshot or *.java, a damaged one, a declared type with no source, a class declared twice / missing tool / no Go toolchain or a failed build)
# Exit-code justification: usage (3) and env (4) sit ABOVE the verdict domain (0-2) so that a
# bad invocation never masquerades as OUTAGE in a deployment script.  This deviates from the
# kit's usual 2=usage/3=env convention by design (D4a).
#
# Rows: `<verdict>  <change_kind>  <Type>.<slot>: <evidence> (<note>)`, then `verdict=<V>` (the worst cell).
# Each type is compared with itself by name, an inherited slot under the type's name; a class that is neither a type
# nor above one holds no saved data. When the before side's module-include.xml declares no class for any type, each
# class is compared by its qualified name and <Type> is its simple name (a <dependency> or a commented-out <type>
# never names one). A type that is gone is one remove_type row
# (`<Type>:`, LOSSY: the station skips its components and all they hold). A module-include.xml that is not
# well-formed XML is env (4).
# Several rows of one category list in declaration order: the after snapshot's for add_slot, the before
# snapshot's for removals, kind swaps and retypes (the bash classifier printed gawk for-in hash order).
#
# Implementation: go/internal/schemarisk (the B795 §795.4 table is go/internal/schemarisk/b795-795.4.csv,
# diff-guarded by SR-CSV in schema-risk.bats). go/go-tool.sh `go_tool_bin` builds go/bin/schema-risk when it
# is missing or older than a Go source, then this script execs it. VCS-free by design (kit-links L2).
# An empty before snapshot (no slot) adds every after slot: SAFE (the bash classifier read them as removed).
# An unreadable *.java is env (exit 4, `error: cannot read <file>: <reason>`, no row): the bash classifier
# stopped at it and computed a verdict from the slots read before it (retro go-schema-risk Δ2).
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'schema-risk: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 4; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" schema-risk)" || exit 4
exec "$BIN" "$@"
