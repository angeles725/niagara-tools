#!/usr/bin/env bats
# scaffold-module --type third-party (issue #1581): a library module wrapping one third-party library plus a consumer
# module, from templates/library-module over the library fixture. Shared setup: tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

@test "TC-TPL1: --type third-party emits the wrapper, its licence files and a consumer, with no template name left" {
  run "$SC" Acmejson "$OUT" --type third-party --vendor Example
  [ "$status" -eq 0 ]
  M="$OUT/Acmejson/Acmejson"
  for f in "$M/Acmejson-rt/Acmejson-rt.gradle.kts" "$M/Acmejson-rt/third-party/LICENSE-gson.txt" \
           "$M/Acmejson-rt/third-party/THIRD-PARTY.md" "$M/Acmejson-rt/src/com/example/Acmejson/model/AcmejsonWrapper.java" \
           "$M/AcmejsonConsumer-rt/AcmejsonConsumer-rt.gradle.kts" "$M/AcmejsonConsumer-rt/module-include.xml"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  # the embedded library, its licence copy and the consumer's module dependency
  grep -q 'uberjar("com.google.code.gson:gson:' "$M/Acmejson-rt/Acmejson-rt.gradle.kts"
  grep -q 'from("third-party") { into("META-INF") }' "$M/Acmejson-rt/Acmejson-rt.gradle.kts"
  grep -q 'api(project(":Acmejson-rt"))' "$M/AcmejsonConsumer-rt/AcmejsonConsumer-rt.gradle.kts"
  # no uberjar in the consumer: a second copy of the library is shadowed (corpus B1125)
  run grep -q 'uberjar(' "$M/AcmejsonConsumer-rt/AcmejsonConsumer-rt.gradle.kts"
  [ "$status" -ne 0 ]
  # a library module declares its kind
  grep -q '^type: library$' "$M/MODULE-MAP.md"
  run grep -rIl 'ModuleA\|MinimalLibrary' "$OUT/Acmejson"
  [ -z "$output" ] || { echo "template or fixture name left in: $output"; false; }
}

@test "TC-TPL2: the emitted module passes the structure and module-map lints (strict modularity, tests named)" {
  run "$SC" Acmejson "$OUT" --type third-party --vendor Example
  [ "$status" -eq 0 ]
  run "$KIT/toolbelt/report-module.sh" --lint-only "$OUT/Acmejson/Acmejson"
  [[ "$output" == *"0 FAIL"* && "$output" == *"->  CLEAN"* ]] || { echo "$output" | grep '  FAIL  '; false; }
}

@test "TC-TPL3: --with-doc is exit 2 (the module registers no component type)" {
  run "$SC" Acmejson "$OUT" --type third-party --with-doc --vendor Example
  [ "$status" -eq 2 ]
  [[ "$output" == *"--with-doc needs a type that registers a component type; third-party has none"* ]]
}
