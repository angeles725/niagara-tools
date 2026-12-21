#!/usr/bin/env bats
# templates/algorithms (issue #1774): run hours, tariff periods, sunrise and sunset; their pure tests, Java 8 and the card.
# A missing JUnit jar or javac is a failure here, never a skip.

setup_file() {
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin "$root/go" run-pure-test >/dev/null
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  R="$KIT/templates/algorithms/ModuleA-rt"
  SRC="$R/src/com/example/ModuleA/model"
  TST="$R/srcTest/test/com/example/ModuleA/model"
}

@test "AL1: the three classes pass their pure tests" {
  # Named mutation: 'long next = end;' in RunHours.add -> a run over midnight is booked whole on its first day.
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$R"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (30 tests)"* ]] || { echo "$output"; false; }
}

@test "AL2: classes and tests compile as Java 8 without Niagara, with no warning" {
  # Named mutation: a var or a List.of in RunHours.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  junit="$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1)"
  [ -n "$junit" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" "$SRC"/*.java "$TST"/*.java
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
  run grep -rnE '^import (static )?(javax\.baja|com\.tridium)' "$R"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
}

@test "AL3: the card names each class and the framework object to use instead, in lines of 120 or less" {
  # Named mutation: delete the DiscreteTotalizerExt line from types/algorithms.md -> the card no longer says when it is enough.
  card="$KIT/types/algorithms.md"
  for word in templates/algorithms/ RunHours TariffTable SunTimes DiscreteTotalizerExt SunPosition EnumSchedule; do
    grep -q "$word" "$card" || { echo "card lacks $word"; false; }
  done
  run awk 'length($0) > 120 { print FILENAME ":" FNR }' "$card" "$SRC"/*.java "$TST"/*.java
  [ -z "$output" ] || { echo "$output"; false; }
}
