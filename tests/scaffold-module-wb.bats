#!/usr/bin/env bats
# scaffold-module --type wb (issue #1563): an -rt part with a struct, the component that holds it and the pure range
# rule, and a -wb part with the field editor registered on the struct (rung 1 of types/wb-widgets.md): the emitted
# tree, its map, its lints, its editor contract and the pure test of its rule.
# A missing JUnit jar is a failure here, never a skip. Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# usage_types <usage text>: the --type names of the scaffold's own usage (the scaffold run with no arguments),
# one per line, so no test lists them by hand: a new type is the Go table's one row (go/internal/scaffoldmodule/types.go).
usage_types() { sed -n 's/.*\[--type <\([^>]*\)>\].*/\1/p' <<<"$1" | tr '|' '\n'; }

# _emit: scaffold Acme (vendor Acme) as a wb module; M is the module root, RT and WB its parts, FE the editor.
_emit() {
  run "$SC" Acme "$OUT" --type wb --vendor Acme
  [ "$status" -eq 0 ]
  M="$OUT/Acme/Acme"
  RT="$M/Acme-rt"
  WB="$M/Acme-wb"
  FE="$WB/src/com/acme/Acme/wb/BAcmeRangeFE.java"
}

@test "WB1: --type wb emits both parts, the editor, the rule and its test, the map rows, and no fixture name" {
  # Named mutation: drop ModuleARangeFE from templates/wb-field-editor/ModuleA-wb/module-include.xml -> the editor has no type.
  _emit
  for f in "$RT/src/com/acme/Acme/BAcmeRange.java" "$RT/src/com/acme/Acme/BAcmeBand.java" \
           "$RT/src/com/acme/Acme/model/RangeRule.java" "$RT/srcTest/test/com/acme/Acme/model/RangeRuleTest.java" \
           "$RT/Acme-rt.gradle.kts" "$RT/module-include.xml" "$RT/module.palette" "$RT/module.lexicon" "$RT/module-permissions.xml" \
           "$WB/Acme-wb.gradle.kts" "$WB/module-include.xml" "$WB/module.lexicon" "$WB/module-permissions.xml" \
           "$FE" "$M/MODULE-MAP.md" "$OUT/Acme/odd/VERSION-LEDGER.md" "$OUT/Acme/settings.gradle.kts"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  # every type a module-include.xml lists has its source in its own part
  n=0
  for part in "$RT" "$WB"; do
    while IFS= read -r cls; do
      n=$((n+1))
      [ -f "$part/src/${cls//.//}.java" ] || { echo "no source for $cls in $part"; false; }
    done < <(grep -o 'class="[^"]*"' "$part/module-include.xml" | sed 's/class="//; s/"$//')
  done
  [ "$n" -eq 3 ]
  # the palette holds the component; the struct and the editor are not dropped from a palette
  grep -q 't="a:AcmeBand"' "$RT/module.palette"
  run grep -c '<p n=' "$RT/module.palette"
  [ "$output" -eq 1 ]
  # a module that registers types declares no `type:` kind, and its map names the three concerns
  run grep -c '^type:' "$M/MODULE-MAP.md"
  [ "$output" -eq 0 ]
  for concern in range-value range-editor plumbing; do
    grep -q "^| $concern | " "$M/MODULE-MAP.md" || { echo "no map row $concern"; false; }
  done
  grep -q '^| range-editor | wb | Acme-wb/src/com/acme/Acme/wb/BAcmeRangeFE.java | ' "$M/MODULE-MAP.md"
  grep -q '^| plumbing | rt, wb | .*Acme-wb/Acme-wb.gradle.kts; Acme-wb/module-include.xml; Acme-wb/module.lexicon; Acme-wb/module-permissions.xml | ' "$M/MODULE-MAP.md"
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles -e ModuleA -e 'com\.example' "$OUT/Acme"
  [ "$status" -eq 1 ]
  [ ! -e "$RT/moduleTest-include.xml" ]
  [ ! -e "$OUT/Acme/kitCommon" ]
}

@test "WB2: lint-module-map, lint-structure and the agent lints are silent on the emitted tree" {
  # Mutation: WB2 -- a row naming a file the template does not ship fails lint-module-map (MM3); a wb row with no existing srcTest path fails MM5.
  _emit
  for l in lint-module-map lint-structure lint-agent-on-include-sync lint-agent-on-shape; do
    run "$KIT/toolbelt/$l.sh" "$M"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
}

@test "WB3: report-module --lint-only is CLEAN with zero FAIL and zero WARN (the struct slot is a value, #1636)" {
  # Mutation: WB3 -- a `new Thread(` in the editor, `set("low", x, null)`, or dropping the sibling-struct check in
  # lint-ws-placement's WSP2, adds a WARN row.
  _emit
  run "$KIT/toolbelt/report-module.sh" --lint-only "$M"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$output"; false; }
  # the editor's one write-looking call, the read-only cascade, carries its reasoned waiver and nothing else is flagged
  run "$KIT/toolbelt/lint-null-context-write.sh" --strict "$WB/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [ -z "$output" ] || { echo "$output"; false; }
  grep -q '// null-context-ok: .' "$FE"
  run "$SC" Doc "$OUT" --type wb --vendor Acme --with-doc
  [ "$status" -eq 0 ]
  [ -f "$OUT/Doc/Doc/Doc-doc/src/doc/Doc-DocBand.html" ]
  run "$KIT/toolbelt/report-module.sh" --lint-only "$OUT/Doc/Doc"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$output"; false; }
}

@test "WB4: the editor keeps the rung-1 contract: an agent on the struct, modified wiring, edit-by-reference save, validation before any write" {
  # Named mutation: `return range;` -> `return (BStruct) range.newCopy();` -> Workbench refuses a complex editor that returns another instance.
  _emit
  grep -q 'extends BWbFieldEditor' "$FE"
  grep -q '@NiagaraType(agent = @AgentOn(types = { "Acme:AcmeRange" }))' "$FE"
  grep -q '<on type="Acme:AcmeRange"/>' "$WB/module-include.xml"
  grep -q 'makeFor(BDouble.DEFAULT)' "$FE"
  # an edit in either field marks the editor modified: one link per child, to setModified
  [ "$(grep -c 'linkTo(null, [a-z]*, pluginModified, setModified);' "$FE")" -eq 2 ]
  grep -q 'protected void doLoadValue(BObject value, Context cx)' "$FE"
  grep -q 'protected BObject doSaveValue(BObject value, Context cx)' "$FE"
  grep -q 'protected void doSetReadonly(boolean readonly)' "$FE"
  # the struct is edited by reference: the same instance is returned, and the range is judged before a slot is written
  grep -q '^    return range;$' "$FE"
  run grep -n 'newCopy' "$FE"
  [ "$status" -eq 1 ]
  [ "$(grep -n 'RangeRule.check(' "$FE" | cut -d: -f1)" -lt "$(grep -n 'range.set("low"' "$FE" | cut -d: -f1)" ]
  grep -q 'throw new CannotSaveException(refused);' "$FE"
  # a thin adapter: no Swing, no Baja-free rule inlined, and nothing of the -wb part reaches the -rt part
  run grep -nE 'javax\.swing|java\.awt' "$FE"
  [ "$status" -eq 1 ]
  run grep -rIl 'workbench\|\.wb\.' "$RT/src"
  [ "$status" -eq 1 ]
  # the -wb gradle file declares the plugin the -wb part does not inherit, the Workbench modules and the companion -rt
  grep -q 'id("com.tridium.convention.niagara-home-repositories")' "$WB/Acme-wb.gradle.kts"
  grep -q 'runtimeProfile.set(wb)' "$WB/Acme-wb.gradle.kts"
  for dep in 'api(":workbench-wb")' 'api(":bajaui-wb")' 'api(project(":Acme-rt"))'; do
    grep -qF "$dep" "$WB/Acme-wb.gradle.kts" || { echo "no $dep"; false; }
  done
  # the lexicon keys the editor reads are in its own part's lexicon
  for key in lowLabel highLabel; do
    grep -q "getText(\"$key\")" "$FE"
    grep -q "^$key=" "$WB/module.lexicon" || { echo "no lexicon key $key"; false; }
  done
}

@test "WB5: the rule's pure test passes on the emitted tree: legal, equal, reversed, NaN and infinite bounds" {
  # Named mutation: `low > high` -> `low >= high` in RangeRule.check -> equal bounds are refused and one test fails.
  _emit
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q . || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$RT" com.acme.Acme.model.RangeRuleTest
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (5 tests)"* ]] || { echo "$output"; false; }
}

@test "WB6: the template's own pure sources compile as Java 8 without Baja (the rule and its test)" {
  # Named mutation: a `var` or a List.of in RangeRule.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q . || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  junit="$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1)"
  T="$KIT/templates/wb-field-editor/ModuleA-rt"
  # --release 8 (JDK 9+) also refuses newer JDK APIs; a JDK 8 javac (CI) lacks the flag and is Java 8 already.
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"   # a JDK 8 javac does not create the -d directory (JDK 9+ does)
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$T/src/com/example/ModuleA/model/RangeRule.java" "$T/srcTest/test/com/example/ModuleA/model/RangeRuleTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "WB7: the usage and the unknown-type message name the new type, and --with-offload is refused" {
  local types prose
  run "$SC"
  [ "$status" -eq 2 ]
  types="$(usage_types "$output")"
  grep -qxF wb <<<"$types"
  # the unknown-type message names the same types, as prose: "a, b or c"
  prose="$(awk '{ a[NR] = $0 } END { for (i = 1; i < NR; i++) s = s (i > 1 ? ", " : "") a[i]; print s " or " a[NR] }' <<<"$types")"
  run "$SC" Acme "$OUT" --type nope --vendor Acme
  [ "$status" -eq 2 ]
  [[ "$output" == *"(must be $prose)"* ]]
  run "$SC" Acme "$OUT" --type wb --with-offload --vendor Acme
  [ "$status" -eq 2 ]
  [[ "$output" == *"--with-offload needs --type logic; wb has no async-offload component"* ]]
  [ ! -e "$OUT/Acme" ]
}
