#!/usr/bin/env bats
# kit-matrix — build-n4-module-kit/matrices/*.md are generated from the .json files beside them (issue #1772). This
# runs the command on the real tree, so it fails on a scaffold type with no row, a row naming a missing file, a
# template directory in no row, or a stale table. go/internal/kitmatrix covers each rule on a fixture.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  KIT="$REPO/build-n4-module-kit"
  . "$REPO/go/go-tool.sh"
  BIN="$(go_tool_bin "$REPO/go" kit-matrix)"
}

# a repository whose kit links to the real one, with copies of what a test edits
fake_repo() {
  fake="$BATS_TEST_TMPDIR/repo"
  mkdir -p "$fake/build-n4-module-kit"
  for n in toolbelt types retros PREREQS.md; do ln -s "$KIT/$n" "$fake/build-n4-module-kit/$n"; done
  ln -s "$REPO/tests" "$fake/tests"
  ln -s "$REPO/n4-platform" "$fake/n4-platform"
  cp -R "$KIT/templates" "$KIT/matrices" "$fake/build-n4-module-kit/"
}

@test "KM1: the committed tables are current and every row matches the tree" {
  run "$BIN" --check "$KIT"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}

@test "KM2: a scaffold type with no row, a missing file and a template in no row each fail" {
  fake_repo
  run "$BIN" --check "$fake/build-n4-module-kit"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  data="$fake/build-n4-module-kit/matrices/module-types.json"
  sed -i '/"type": "history-chart"/d' "$data"
  mkdir "$fake/build-n4-module-kit/templates/orphan"
  sed -i 's|types/theme.md|types/gone.md|' "$data"
  run "$BIN" --check "$fake/build-n4-module-kit"
  [ "$status" -eq 1 ]
  [[ "$output" == *'scaffold type "history-chart" has no row'* ]]
  [[ "$output" == *"templates/history-chart is in no row"* ]]
  [[ "$output" == *"templates/orphan is in no row"* ]]
  [[ "$output" == *"types/gone.md: no such file"* ]]
}

@test "KM3: cve prints the rows of an exact version, and no match is not proof of safety" {
  run "$BIN" cve 4.14.0.162 "$KIT"
  [ "$status" -eq 0 ]
  [[ "$output" == *CVE-2025-3937* && "$output" == *CVE-2026-11804* && "$output" != *CVE-2024-1309* ]]
  run "$BIN" cve 4.15.6.20 "$KIT"
  [ "$status" -eq 1 ]
  [[ "$output" != *CVE-20* && "$output" == *"no match is not proof of safety"* ]]
}
