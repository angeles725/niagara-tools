#!/usr/bin/env bats
# lint-backup-excluded-names.bats — a module file written under a name or into a folder the online backup leaves out WARNs
# (issue #1306). The rule's golden cases live in go/internal/lint/rules/backupexcluded; the fixtures are
# tests/fixtures/lint-backup-excluded-names.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-backup-excluded-names.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-backup-excluded-names"
  N=': a file with that name in the station folder is left out of every online backup, so it is missing after a restore (BBackupService.java:129-158): name it so no default exclude matches, put "// backup-excluded-ok: <reason>" on the line above, or export it (types/logic-authoring.md § A module that keeps data must survive a restore)'
}

@test "BEN-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-backup-excluded-names.sh [--strict] <src-root>" ]
}

@test "BEN-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "BEN1: run-backup.json and a write under file:^^history WARN (exit 0; exit 1 under --strict)" {
  # Mutation: BEN1 -- dropping the name rule or the folder rule loses a row
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-backup-excluded-names  $FX/fires/A.java:5  excluded-name: \"shared/mod/run-backup.json\" matches the online backup's exclude pattern *backup*$N
WARN  lint-backup-excluded-names  $FX/fires/A.java:6  excluded-folder: \"file:^^history/export.csv\" is under the station's history folder and is left out of every online backup, so it is missing after a restore (BBackupService.java:129-158): write it outside history, alarm, webFileCache and dataRecovery, put \"// backup-excluded-ok: <reason>\" on the line above, or export it (types/logic-authoring.md § A module that keeps data must survive a restore)" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "BEN2: <instance>-<name>.json built at run time and a shared-folder path are clean" {
  # Mutation: BEN2 -- judging a name built at run time, or reading file:^ as the station folder, WARNs the clean fixture
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "BEN3: a marker with a reason directly above the literal is clean; a bare marker is not" {
  # Mutation: BEN3 -- accepting a marker with no reason silences the second row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-backup-excluded-names  $FX/waived/A.java:8  excluded-name: \"shared/mod/bare-backup.csv\" matches the online backup's exclude pattern *backup*$N" ]
}

@test "BEN-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-backup-excluded-names  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
