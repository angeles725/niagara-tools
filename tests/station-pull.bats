#!/usr/bin/env bats
# station-pull.bats — the launcher of station-pull (issues #1169, #1183). The unit cases (plat route, CRC
# check, exclusions, the --local copy and its change detection) live in go/internal/stationpull; here the
# wrapper builds the binary and one --local run zips a fixture station directory. No plat, no daemon.

setup() {
  T="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt/station-pull.sh"
  S="$BATS_TEST_TMPDIR/stations/LAB"
  mkdir -p "$S/history" "$S/sub"
  printf bog > "$S/config.bog"; printf a > "$S/a.txt"; printf h > "$S/history/h.hdb"
  printf c > "$S/console.log"; printf b > "$S/config.bog.b1"
}

@test "SP1: --local zips a station directory without the BackupService exclusions" {
  run "$T" --local "$S" --dest "$BATS_TEST_TMPDIR/out"
  [ "$status" -eq 0 ]
  [[ "$output" =~ ^station-pull:\ .*/out/LAB-[0-9]{8}T[0-9]{6}Z\.zip\ copied=5\ verified=2\ byname=0\ zipped=2\ bytes=[0-9]+\ excluded=3$ ]]
  run unzip -Z1 "$BATS_TEST_TMPDIR"/out/LAB-*.zip
  [ "$status" -eq 0 ]
  [ "$output" = $'LAB/a.txt\nLAB/config.bog' ]
}

@test "SP2: --local --dry-run prints the plan and creates nothing" {
  run "$T" --local "$S" --dest "$BATS_TEST_TMPDIR/out" --dry-run
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "station-pull: dry run, nothing done" ]
  [ ! -e "$BATS_TEST_TMPDIR/out" ]
}

@test "SP3: --local with --station is a usage error, exit 3" {
  run "$T" --local "$S" --station LAB --dest "$BATS_TEST_TMPDIR/out"
  [ "$status" -eq 3 ]
  [[ "$output" == *"--local takes no --station, --env or --home"* ]]
  [ ! -e "$BATS_TEST_TMPDIR/out" ]
}
