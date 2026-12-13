#!/usr/bin/env bats
# lint-no-audit-visible.bats — a slot flagged NO_AUDIT that is not hidden FAILs (issue #1208): a visible action loses the
# audit record of every operator call, a property loses the record of every write. A `// lint-no-audit-visible: waived
# <reason>` comment turns the row into a WARN that prints the reason. The rule's golden cases live in
# go/internal/lint/rules/noauditvisible.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-no-audit-visible.sh"
  SRC="$BATS_TEST_TMPDIR/Mod-rt/src/com/x"; mkdir -p "$SRC"
}

# cls <name> <annotation line>...: a Niagara class at $SRC/<name>/X.java (annotations start at line 2).
cls() {
  local d="$SRC/$1" f; shift; mkdir -p "$d"; f="$d/X.java"
  { printf '@NiagaraType\n'; printf '%s\n' "$@"; printf 'public class X extends BComponent\n{\n}\n'; } > "$f"
}

@test "NAV-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-no-audit-visible.sh [--strict] <src-root>..." ]
}

@test "NAV-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-no-audit-visible.sh — FAILs a slot flagged NO_AUDIT"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "NAV1: a visible action with NO_AUDIT FAILs (exit 1); a hidden timer callback HIDDEN | ASYNC | NO_AUDIT passes" {
  # Mutation: NAV1 -- judging a HIDDEN action FAILs the hidden timer callback the flag is for
  cls Vis '@NiagaraAction(name = "reset", flags = Flags.OPERATOR | Flags.NO_AUDIT)'
  run "$LINT" "$SRC/Vis"
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL  lint-no-audit-visible  $SRC/Vis/X.java:2  NO_AUDIT on the visible action \"reset\": no invocation of it by a person is audited; add Flags.HIDDEN (an internal callback), drop NO_AUDIT, or waive with // lint-no-audit-visible: waived <reason> (types/actions.md § 3, types/security.md § 2.4)" ]
  cls Hid '@NiagaraAction(name = "tick", flags = Flags.HIDDEN | Flags.ASYNC | Flags.NO_AUDIT)'
  run "$LINT" --strict "$SRC/Hid"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NAV2: a property with NO_AUDIT FAILs, hidden or not" {
  # Mutation: NAV2 -- skipping a property with the flag leaves a property no write of which is audited
  cls Prop '@NiagaraProperty(name = "limit", type = "int", defaultValue = "5", flags = Flags.NO_AUDIT)' \
    '@NiagaraProperty(name = "secret", type = "String", defaultValue = "", flags = Flags.HIDDEN | Flags.NO_AUDIT)'
  run "$LINT" "$SRC/Prop"
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL  lint-no-audit-visible')" -eq 2 ]
  [[ "$output" == *"X.java:2  NO_AUDIT on the property \"limit\": no write to it is audited, hidden or not"* ]]
  [[ "$output" == *"X.java:3  NO_AUDIT on the property \"secret\""* ]]
}

@test "NAV3: a waiver with a reason is a WARN that prints it; a bare marker or one further up still FAILs" {
  # Mutation: NAV3 -- accepting a waiver with no reason, or one further up, silences a row it must not
  cls Waive '// lint-no-audit-visible: waived probe sent by the poll loop' '@NiagaraAction(name = "ping", flags = Flags.NO_AUDIT)'
  run "$LINT" "$SRC/Waive"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-no-audit-visible  $SRC/Waive/X.java:3  NO_AUDIT on the visible action \"ping\" is waived: probe sent by the poll loop" ]
  run "$LINT" --strict "$SRC/Waive"
  [ "$status" -eq 1 ]
  cls Bare '// lint-no-audit-visible: waived' '@NiagaraAction(name = "ping", flags = Flags.NO_AUDIT)'
  run "$LINT" "$SRC/Bare"
  [ "$status" -eq 1 ]
  [[ "$output" == "FAIL  lint-no-audit-visible  $SRC/Bare/X.java:3  NO_AUDIT on the visible action \"ping\""*"the waiver has no reason"* ]]
  cls Far '// lint-no-audit-visible: waived a reason' '' '@NiagaraAction(name = "ping", flags = Flags.NO_AUDIT)'
  run "$LINT" "$SRC/Far"
  [ "$status" -eq 1 ]
}

@test "NAV4: a numeric flags value and flag text in a comment or a string are not read" {
  # Mutation: NAV4 -- reading a numeric flags value or comment text flags a slot the lint does not read
  cls Quiet '@NiagaraAction(name = "reset", flags = 2048)' '// @NiagaraAction(name = "x", flags = Flags.NO_AUDIT)'
  run "$LINT" --strict "$SRC/Quiet"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NAV-fixture: the MinimalPan and MinimalDriver -rt sources are clean under --strict" {
  run "$LINT" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src" "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NAV-empty: a root with no *.java is an ERROR, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$LINT" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-no-audit-visible  $BATS_TEST_TMPDIR/empty  no *.java sources found (wrong path or empty source tree)" ]
}
