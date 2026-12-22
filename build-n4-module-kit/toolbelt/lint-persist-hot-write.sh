#!/usr/bin/env bash
# lint-persist-hot-write.sh — flags a persisted (non-transient) property SETTER called from
# changed() or any of its one-hop callees with no cadence guard nearby the call site.
#
# Shape (PER8, B1159): a NON-transient @NiagaraProperty slot (declared without Flags.TRANSIENT
# in the raw slot-o-matic form `Property <name> = newProperty(<flags>, ...)`) is correctly
# non-transient (it MUST survive restart, e.g. for fair lead/lag rotation) but its setter is
# called EVERY CYCLE from changed()/execute(), so each call marks the station config dirty and
# fires every link off that slot. Pairs with lint-changed-hot-write.sh (RUN8): that lint flags
# the callback-rate SHAPE (fan-in + no rate guard); this lint flags the SETTER CALL SITE itself,
# independent of branch count, so a single always-executed persisted write still WARNs.
# Rule: integrate in memory; checkpoint the non-transient slot on a periodic tick + in
# stopped(); seed the value once on start (seedHours()-style guard). See
# types/issues-and-gotchas.md §I2. [ev: retro live-diagnosis-hardening-deltas Δ3]
# The WARN names the flags (issue #1323): a rebuildable slot is Flags.NON_CRITICAL, a computed one Flags.TRANSIENT, never a
# setpoint (types/logic.md, the Non-Critical slot rule; the DataRecoveryService records every change of any other slot, a
# synchronous append to a small non-volatile store). [ev: issue #1323] [ev: corpus B1487 §1487.2.2]
# Timer row (issue #1323): a persisted slot with neither flag whose setter is called from do<Action> of an action a
# Clock.schedule* call names, at a LITERAL interval under 60 s (BRelTime.makeSeconds(5), make(5000)), or from a zero-arg
# method that callback calls (one hop), with the same hot-write judgement as above (not under an on-change if; a simple slot
# only when the value changes every cycle). A named or computed interval is not judged. `// persist-timer-ok: <reason>` on the
# line above the setter call waives that row (a bare marker does not); the changed() row has no waiver.
#   Row:  WARN  lint-persist-hot-write  <file>:<line>  setX(...) writes persisted slot 'x' (neither Flags.NON_CRITICAL nor Flags.TRANSIENT) in doTick(), a timer callback scheduled every <n> s by Clock.schedulePeriodically: ...
# Real shape: CompPan v2.1.0 BCompressorControl lines 326, 1403, 2019 (in no client checkout now; B1159
# quotes them). [ev: corpus B1159 §1159.1]
#
# Usage:  lint-persist-hot-write.sh [--strict] <src-root>
#   Scans *.java under <src-root> (dot-dirs pruned). Only the raw slot-o-matic declaration
#   `Property <name> = newProperty(<flags>, ...)` is recognized (the @NiagaraProperty
#   annotation form is not parsed -- false-negative, not false-positive, documented
#   limitation). A setter CALL (not its method DECLARATION) inside changed()'s body or ANY
#   zero-arg method changed() calls (one hop, every callee) is a candidate, and so is one in a PRIVATE method of the
#   same class with parameters that changed() or the timer callback calls, unless a cadence or on-change check comes
#   before the call (issue #1800). A row from a callee names it. A cadence guard is a
#   `Clock.millis(` comparison or a `%` (modulo/counter) test within 5 lines above the call,
#   in the SAME method.
#   Row:  WARN  lint-persist-hot-write  <file>:<line>  <detail>
#   Exit: 0  no WARN (or WARN without --strict) · 1  any WARN under --strict · 3  usage/env, an unscannable source file or a sub-directory find cannot enter
# Empty root: a root with no *.java is `ERROR  lint-persist-hot-write  <root>  no files to scan (K20: wrong path or
# empty scaffold)` on stdout, exit 3.
#
# Implementation: rule package go/internal/lint/rules/persisthotwrite on the shared engine go/internal/lint (walker,
# parser, row formatter; go/README.md), sharing changed(), bodies, callees and properties with its sibling
# lint through go/internal/lint/rules/hotwrite. This wrapper is the stable entry point: go/go-tool.sh
# `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs
# `n4lint lint-persist-hot-write <args>`. Needs `go` on PATH to build (exit 3 otherwise).
# Truth fix T1 (2026-10-24): code is read with comments blanked and literal contents removed (go/internal/javasrc
# Strip + BlankLiterals, shared with the sibling lint): the bash/awk cut each line at its first "//" (inside a
# string too) and read block comments, Javadoc and strings as code, so a Javadoc `{@code execute()}` was taken
# for execute()'s declaration and a "}" in a string ended a body early.
# Truth fix T2 (2026-10-24): changed(), execute() and every callee body come from javasrc.Methods (a zero-arg
# method's body is the one whose signature holds `name()`); the awk took the first `name()` not followed by ";"
# as the declaration (`if (execute())`, `pending(tick())`, `this.device() + "..."`) and counted braces from there.
# Truth fix T3 (2026-10-24): a setter call starts at an identifier boundary and may have blanks before "("
# (hotwrite.SetterCall, shared with lint-changed-hot-write #151); the awk matched "set<X>(" as a substring, so
# resetXHours( was a write of xHours and setXHours ( was missed.
# Truth fix T6 (2026-10-24): a Clock.millis() read is a cadence guard only in a condition that gates the write --
# a comparison or if on one of the 5 lines above (reading Clock.millis() or a local assigned from it), or an if
# before the setter on its own line; the awk counted any `Clock.millis(` on the write's line or above, so
# `setX((double) Clock.millis())` and a write after a bare `long now = Clock.millis();` were suppressed.
# Truth fix T5 (2026-10-24, equal-value skip): Baja's ComplexSlotMap skips a write whose new value equals the
# current one for a simple value -- setDouble `!BDouble.equals(old, new)`, setBoolean `old != new`,
# set(Property, BValue) `!old.isSimple() || !old.equals(new)` (niagara-research organized/baja/baja/vineflower/
# com/tridium/sys/schema/ComplexSlotMap.java:1239, :860, :637). So a write reports only when it can dirty the
# station every cycle: not under an `if` that tests the slot's own getter or a change flag (a name holding
# Changed/Dirty), and, for a simple-typed slot (its newProperty default is a number, boolean or string literal
# or a BDouble/BFloat/BInteger/BLong/BBoolean/BString value), only when the value is computed fresh: a clock
# read, the slot's own getter in arithmetic, or a field the tree accumulates by a non-literal delta
# (`hours[k] += dtH`). A non-simple value (a BStatusValue, a BRelTime, a component) has no framework skip and
# keeps reporting. Statically the rule cannot prove that a mirrored model field changes on every call, nor
# follow a value through a helper method: a field moved only by event counters (`++`, `+= 1`) or plain
# assignments counts as changing on events, not every cycle.
# Truth fix T4 (2026-10-24): every `Property <name> = newProperty(` of a line is read, its flags from its own
# "newProperty(" to the first "," (across lines when the call wraps); the awk read one declaration per line and its
# flags after the line's last "newProperty(", on that line only.
# VCS-free by design (kit-links L2).
# Mutation: PHW13 -- dropping the timer row passes a persisted counter rewritten from a 5-second callback
# Mutation: PHW12 -- counting any Clock.millis( within 5 lines suppresses setLastRunMs((double) Clock.millis())
# Mutation: PHW11 -- ignoring Baja's equal-value skip WARNs setXAutoLocked(ctl.autoLocked[0]) every cycle
# Mutation: PHW10 -- reading the flags on the declaration line only takes a wrapped Flags.TRANSIENT slot as persisted
# Mutation: PHW9 -- matching "setXHours(" as a substring FAILs resetXHours(1.0) as a write of xHours
# Mutation: PHW8 -- taking the first tick() not followed by ";" as the declaration reads pending(tick()) instead of tick()'s body
# Mutation: PHW7 -- cutting each line at its first "//" hides a setter written after a URL string
# Mutation: PHW2 -- drop the cadence-guard lookback so a guarded setter call still false-WARNs
# Mutation: PHW6 -- keeping only the last callee drops a hot write in an earlier callee
# Mutation: PHW-awkfail -- ignoring the awk exit status reports an unreadable source file as clean
# Mutation: PHW-finderr -- ignoring the find exit status skips an unreadable sub-directory and reports clean
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-persist-hot-write: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-persist-hot-write "$@"
