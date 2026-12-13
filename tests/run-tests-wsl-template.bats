#!/usr/bin/env bats
# run-tests-wsl-template.bats — build-n4-module-kit/templates/run-tests-wsl.sh (#1493).
#
# A client's WSL test runner takes the caller's scratch dir (SCRATCH_DIR, else TMPDIR), never a literal /tmp: a WSL
# restart wipes it. It makes its own subdirectory, hands that to run-pure-test.sh --scratch and removes only that.
# The toolbelt is a stub whose run-pure-test.sh logs its arguments.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  TPL="$REPO/build-n4-module-kit/templates/run-tests-wsl.sh"
  TB="$BATS_TEST_TMPDIR/toolbelt"
  mkdir -p "$TB" "$BATS_TEST_TMPDIR/rt"
  cat > "$TB/run-pure-test.sh" <<STUB
#!/usr/bin/env bash
printf '%s\n' "\$*" >> "$BATS_TEST_TMPDIR/calls.log"
# the scratch dir exists while the runner runs
while [ \$# -gt 0 ]; do [ "\$1" = --scratch ] && ls -d "\$2" >> "$BATS_TEST_TMPDIR/during.log"; shift; done
exit "\${STUB_EXIT:-0}"
STUB
  chmod +x "$TB/run-pure-test.sh"
  export N4_KIT_TOOLBELT="$TB"
  SCR="$BATS_TEST_TMPDIR/scratch"
  mkdir -p "$SCR"
  unset SCRATCH_DIR
}

@test "RTW1: SCRATCH_DIR unset and TMPDIR=/tmp fails (exit 3) naming both, and runs nothing" {
  # Mutation: RTW1 -- falling back to /tmp when no scratch dir is given.
  run env -u SCRATCH_DIR TMPDIR=/tmp bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 3 ]
  [[ "$output" == *"SCRATCH_DIR"* && "$output" == *"TMPDIR"* ]]
  [ ! -e "$BATS_TEST_TMPDIR/calls.log" ]
}

@test "RTW2: SCRATCH_DIR and TMPDIR both unset fails (exit 3): the system default is /tmp" {
  run env -u SCRATCH_DIR -u TMPDIR bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 3 ]
  [ ! -e "$BATS_TEST_TMPDIR/calls.log" ]
}

@test "RTW3: SCRATCH_DIR is passed through to run-pure-test.sh --scratch as a subdirectory; the run leaves nothing but the caller's files" {
  echo keep > "$SCR/mine.txt"
  run env SCRATCH_DIR="$SCR" TMPDIR=/tmp bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 0 ]
  grep -q -- "^--scratch $SCR/run-tests\.[A-Za-z0-9]* $BATS_TEST_TMPDIR/rt a.b.CTest$" "$BATS_TEST_TMPDIR/calls.log"
  [ -s "$BATS_TEST_TMPDIR/during.log" ]
  [ "$(ls -A "$SCR")" = "mine.txt" ]
}

@test "RTW4: a TMPDIR that is not /tmp is the default scratch dir; no class runs every test (--all)" {
  run env -u SCRATCH_DIR TMPDIR="$SCR" bash "$TPL" "$BATS_TEST_TMPDIR/rt"
  [ "$status" -eq 0 ]
  grep -q -- "^--scratch $SCR/run-tests\.[A-Za-z0-9]* --all $BATS_TEST_TMPDIR/rt$" "$BATS_TEST_TMPDIR/calls.log"
  [ -z "$(ls -A "$SCR")" ]
}

@test "RTW5: the runner's exit code is the template's, and the subdirectory is removed on a failing test too" {
  run env SCRATCH_DIR="$SCR" STUB_EXIT=1 bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 1 ]
  [ -z "$(ls -A "$SCR")" ]
}

@test "RTW6: a scratch dir that does not exist, no module dir, and no toolbelt are refused before anything runs" {
  run env SCRATCH_DIR="$SCR/nope" bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 3 ]
  run env SCRATCH_DIR="$SCR" bash "$TPL"
  [ "$status" -eq 2 ]
  run env SCRATCH_DIR="$SCR" N4_KIT_TOOLBELT="$BATS_TEST_TMPDIR/none" bash "$TPL" "$BATS_TEST_TMPDIR/rt" a.b.CTest
  [ "$status" -eq 3 ]
  [ ! -e "$BATS_TEST_TMPDIR/calls.log" ]
}
