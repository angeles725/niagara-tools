#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
# runtime-lab-java.bats — the Baja-free logic of build-n4-module-kit/labs/RuntimeLab (the thread log, the value log and
# the delay of the four lab components) runs under toolbelt/run-pure-test.sh, and the module's shape is whole: a source
# per type, a palette and lexicon entry per type, a row per file in MODULE-MAP.md. The Baja adapters are compiled by
# go/internal/runtimelab (labmodule_test.go), which runs Slot-o-Matic as the build does.

bats_require_minimum_version 1.5.0 # run --separate-stderr

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  go_tool_bin "$ROOT/go" run-pure-test >/dev/null
}

setup() {
  unset NIAGARA_HOME
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  MOD="$KIT/labs/RuntimeLab/RuntimeLab"
  # fail, never skip: a missing JUnit is a setup that broke (run one gradle build to fetch it)
  if ! find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q .; then
    echo "junit-4.13.2.jar not in ~/.gradle (run one gradle build, or the ci.yml pre-fetch step)" >&2
    false
  fi
}

@test "RLJ1: the pure tests of the lab module pass (thread log, value log, delay)" {
  run --separate-stderr "$KIT/toolbelt/run-pure-test.sh" --all "$MOD/RuntimeLab-rt"
  [ "$status" -eq 0 ]
  [[ "$stderr" == *"run-pure-test: 3 classes, 19 tests, 0 failures"* ]]
}

@test "RLJ2: every type of module-include.xml has a source, a palette entry, a lexicon name and a MODULE-MAP row" {
  rt="$MOD/RuntimeLab-rt"
  n=0
  while IFS= read -r cls; do
    n=$((n+1))
    [ -f "$rt/src/${cls//.//}.java" ] || { echo "no source for $cls"; false; }
    name="$(grep "class=\"$cls\"" "$rt/module-include.xml" | sed 's/.*name="\([^"]*\)".*/\1/')"
    grep -q "t=\"rl:$name\"" "$rt/module.palette" || { echo "no palette entry for $name"; false; }
    grep -q "^$name.displayName=" "$rt/module.lexicon" || { echo "no lexicon name for $name"; false; }
    grep -q "${cls##*.}.java" "$MOD/MODULE-MAP.md" || { echo "no MODULE-MAP row for $cls"; false; }
  done < <(grep -o 'class="[^"]*"' "$rt/module-include.xml" | sed 's/class="//; s/"$//')
  [ "$n" -eq 4 ]
}

@test "RLJ3: the only Thread.sleep of the module is in Delay.java, behind the clamp" {
  run grep -rn 'Thread\.sleep' "$MOD/RuntimeLab-rt/src"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | wc -l)" -eq 1 ]
  [[ "$output" == *"model/Delay.java"* ]]
}
