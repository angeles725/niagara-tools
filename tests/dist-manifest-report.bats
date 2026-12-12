#!/usr/bin/env bats
# dist-manifest-report.sh — read the manifest and the entry list of a backup .dist without extracting it (issue #1305).
# Every .dist here is SYNTHETIC: tests/fixtures/dist-manifest/mkdist.py zips tests/fixtures/dist-manifest/dist.xml, whose
# element names come from the code that writes the manifest, not from a real file. A fixture that is derived, not
# observed, proves the reader against the code's own printing only.

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  SCRIPT="$ROOT/build-n4-module-kit/toolbelt/dist-manifest-report.sh"
  FIX="$BATS_TEST_DIRNAME/fixtures/dist-manifest"
  DIST="$BATS_TEST_TMPDIR/a.dist"
}

# mk OUT [args...]: build a synthetic .dist (python3 -I: the fixture generator is data, not a module search path)
mk() {
  local out="$1"
  shift
  python3 -I "$FIX/mkdist.py" "$out" "$@"
}

@test "DM1: two modules and one *.hdb: the dependencies print and the *.hdb count is 1" {
  mk "$DIST" --entry stations/S/config.bog --entry stations/S/history/a.hdb --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [[ "$output" == *"installable: backupdist"* ]]
  [[ "$output" == *"alphaModule"* ]]
  [[ "$output" == *"betaModule"* ]]
  [[ "$output" == *"*.hdb: 1"* ]]
  [[ "$output" == *"*.adb: 0"* ]]
}

@test "DM2: host id, licence mode, target OS and the clean directories print" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [[ "$output" == *"host id: Syn-0000-1111-2222-3333"* ]]
  [[ "$output" == *"licence mode: Perpetual"* ]]
  [[ "$output" == *"target OS: syn-os-x64 10.0 (exact)"* ]]
  [[ "$output" == *"directories marked clean: ~stations, ~lexicon"* ]]
  [[ "$output" == *"dir ~stations"* ]]
}

@test "DM3: .kr and keystore entries are counted; directory entries are not" {
  mk "$DIST" --entry security/.kr --entry security/keystore/k1 --entry security/keystore/ --entry stations/S/x.adb --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [[ "$output" == *".kr: 1"* ]]
  [[ "$output" == *"keystore: 1"* ]]
  [[ "$output" == *"*.adb: 1"* ]]
}

@test "DM4: the account count prints and no password hash or validator value does" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [[ "$output" == *"platform accounts: 2"* ]]
  [[ "$output" != *"SYNTHETIC-HASH"* ]]
  [[ "$output" != *"SYNTHETIC-VALIDATOR"* ]]
  [[ "$output" != *"synuser1"* ]]
  [[ "$output" == *"passphrase validator: present"* ]]
  [[ "$output" == *"cannot be installed without the passphrase"* ]]
}

@test "DM5: --facts missing one module: exit 1 and the module is named" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST" --facts "$FIX/facts-missing-beta.json"
  [ "$status" -eq 1 ]
  [[ "$output" == *"unmet dependencies (1)"* ]]
  [[ "$output" == *"betaModule"* ]]
  [[ "$output" == *"not on the target"* ]]
}

@test "DM6: --facts with an older module: exit 1 with the file's and the target's version" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST" --facts "$FIX/facts-old-alpha.json"
  [ "$status" -eq 1 ]
  [[ "$output" == *"alphaModule"* ]]
  [[ "$output" == *"file 4.14.0.162"* ]]
  [[ "$output" == *"target 4.13.0.1"* ]]
}

@test "DM7: --facts that meets everything: exit 0, nothing unmet" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST" --facts "$FIX/facts-full.json"
  [ "$status" -eq 0 ]
  [[ "$output" == *"unmet dependencies (0)"* ]]
}

@test "DM8: no META-INF/dist.xml: exit 3 with a clear message" {
  mk "$DIST" --entry stations/S/config.bog
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no META-INF/dist.xml"* ]]
}

@test "DM9: an entry name with .. is refused (exit 3) and nothing is written" {
  mk "$DIST" --entry ../evil.txt --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 3 ]
  [[ "$output" == *"refused"* ]]
  [[ "$output" == *"../evil.txt"* ]]
  [ ! -e "$BATS_TEST_TMPDIR/evil.txt" ]
  [ ! -e "$ROOT/build-n4-module-kit/evil.txt" ]
}

@test "DM10: an absolute entry name is refused" {
  mk "$DIST" --entry /etc/syn-evil --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 3 ]
  [[ "$output" == *"refused"* ]]
}

@test "DM11: usage errors exit 3: no file, a missing file, --facts without a value, a missing facts file" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT"
  [ "$status" -eq 3 ]
  run "$SCRIPT" "$BATS_TEST_TMPDIR/absent.dist"
  [ "$status" -eq 3 ]
  run "$SCRIPT" "$DIST" --facts
  [ "$status" -eq 3 ]
  run "$SCRIPT" "$DIST" --facts "$BATS_TEST_TMPDIR/absent.json"
  [ "$status" -eq 3 ]
}

@test "DM12: --help says the file is untrusted input and which element names are code-derived" {
  run "$SCRIPT" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"untrusted input"* ]]
  [[ "$output" == *"code-derived"* ]]
  [[ "$output" == *"not yet checked against a real"* ]]
}

@test "DM13: the report states which names are code-derived and unchecked" {
  mk "$DIST" --xml "$FIX/dist.xml"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [[ "$output" == *"code-derived"* ]]
  [[ "$output" == *"not yet checked against a real backup"* ]]
}

@test "DM14: the script is read-only: it writes nothing next to the .dist" {
  mk "$DIST" --entry stations/S/config.bog --xml "$FIX/dist.xml"
  before="$(ls -A "$BATS_TEST_TMPDIR")"
  run "$SCRIPT" "$DIST"
  [ "$status" -eq 0 ]
  [ "$before" = "$(ls -A "$BATS_TEST_TMPDIR")" ]
}
