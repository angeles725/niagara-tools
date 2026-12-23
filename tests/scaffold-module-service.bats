#!/usr/bin/env bats
# scaffold-module --type service and --with-doc: the emitted trees, their lints and their doctrine.
# Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# usage_types <usage text>: the --type names of the scaffold's own usage (the scaffold run with no arguments),
# one per line, so no test lists them by hand: a new type is the Go table's one row (go/internal/scaffoldmodule/types.go).
usage_types() { sed -n 's/.*\[--type <\([^>]*\)>\].*/\1/p' <<<"$1" | tr '|' '\n'; }

# ---------------------------------------------------------------------------------------------------------
# --type service: a library-fixture root with templates/service laid over its -rt part (the minimal service,
# types/service.md; issue #1747).
# ---------------------------------------------------------------------------------------------------------

@test "TC-MSVC1: --type service emits a minimal service: the class, one pure model and its test, no export sample and no kitCommon" {
  # Named mutation: point the service row of types.go back at service-job -> the file list differs.
  run "$SC" Acme "$OUT" --type service --vendor Example
  [ "$status" -eq 0 ]
  M="$OUT/Acme/Acme"
  want="MODULE-MAP.md
Acme-rt/Acme-rt.gradle.kts
Acme-rt/module-include.xml
Acme-rt/module-permissions.xml
Acme-rt/module.lexicon
Acme-rt/module.palette
Acme-rt/src/com/example/Acme/BAcmeService.java
Acme-rt/src/com/example/Acme/model/AcmeGate.java
Acme-rt/srcTest/test/com/example/Acme/model/AcmeGateTest.java"
  [ "$(cd "$M" && find . -type f | sed 's|^\./||' | LC_ALL=C sort)" = "$(LC_ALL=C sort <<<"$want")" ]
  [ ! -e "$OUT/Acme/kitCommon" ]
  run grep -rIl -e kitCommon -e ExportJob -e exportNow -e MinimalLibrary -e Angeles -e angeles "$OUT/Acme"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
  S="$M/Acme-rt/src/com/example/Acme/BAcmeService.java"
  grep -q 'return new Type\[\] { TYPE };' "$S"
  grep -q 'public void serviceStarted()' "$S"
  grep -q 'public void serviceStopped()' "$S"
  grep -q 'implements BIRestrictedComponent' "$S"
  # one registered type, with its source, its palette entry and its display name
  [ "$(grep -c 'class="' "$M/Acme-rt/module-include.xml")" -eq 1 ]
  grep -q 'class="com.example.Acme.BAcmeService" name="AcmeService"' "$M/Acme-rt/module-include.xml"
  grep -q 't="a:AcmeService"' "$M/Acme-rt/module.palette"
  grep -q '^AcmeService.displayName=' "$M/Acme-rt/module.lexicon"
  run grep -c '^type:' "$M/MODULE-MAP.md"
  [ "$output" -eq 0 ]
}

@test "TC-MSVC2: the minimal service passes the module-map and structure lints silently and report-module --lint-only with 0 FAIL" {
  # Named mutation: list AcmeGate.java in no row of templates/service/MODULE-MAP.md -> MM4 FAIL.
  run "$SC" Acme "$OUT" --type service --vendor Example
  [ "$status" -eq 0 ]
  for l in lint-module-map lint-structure; do
    run "$KIT/toolbelt/$l.sh" "$OUT/Acme/Acme"
    [ "$status" -eq 0 ] || { echo "$output"; false; }
    [ -z "$output" ] || { echo "$output"; false; }
  done
  run "$KIT/toolbelt/report-module.sh" --lint-only "$OUT/Acme/Acme"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · "*"->  CLEAN"* ]] || { echo "$output"; false; }
  [ ! -e "$OUT/Acme/Acme/Acme-rt/moduleTest-include.xml" ]
}

@test "TC-MSVC3: the minimal service's pure test passes (a missing javac is a failure)" {
  # Named mutation: return operational alone from mayWork -> noWorkBeforeStart fails.
  command -v javac >/dev/null || { echo "javac is required: this test never skips"; false; }
  run "$SC" Acme "$OUT" --type service --vendor Example
  [ "$status" -eq 0 ]
  run env -u NIAGARA_HOME "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$OUT/Acme/Acme/Acme-rt"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"1 classes, "*" tests, 0 failures"* ]] || { echo "$output"; false; }
}

@test "TC-MSVC4: --with-sample on a type without one, or an unknown sample, is exit 2 and writes nothing" {
  run "$SC" Acme "$OUT" --vendor Example --type logic --with-sample export
  [ "$status" -eq 2 ]
  [ "$output" = "scaffold-module: --with-sample needs --type service; logic has no sample" ]
  run "$SC" Acme "$OUT" --vendor Example --type service --with-sample import
  [ "$status" -eq 2 ]
  [ "$output" = "scaffold-module: unknown --with-sample: import (--type service has: export)" ]
  [ ! -e "$OUT/Acme" ]
}

# ---------------------------------------------------------------------------------------------------------
# --type service --with-sample export: templates/service-job instead (the service, its background export job;
# types/logic-authoring.md § Job contract). [ev: course Lab 10 + exam export service]
# ---------------------------------------------------------------------------------------------------------

@test "TC-SVC1: --with-sample export emits the service, its job, a pure class and test, with no library or fixture name left" {
  # Named mutation: drop BModuleAExportJob from templates/service-job/ModuleA-rt/module-include.xml -> the job has no type.
  run "$SC" AcmeExport "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  M="$OUT/AcmeExport/AcmeExport"
  P="$M/AcmeExport-rt/src/com/example/AcmeExport"
  for f in "$P/BAcmeExportService.java" "$P/BAcmeExportExportJob.java" "$P/model/AcmeExportExport.java" \
           "$M/AcmeExport-rt/srcTest/test/com/example/AcmeExport/model/AcmeExportExportTest.java" \
           "$M/AcmeExport-rt/module.palette" "$M/AcmeExport-rt/module.lexicon" "$M/AcmeExport-rt/module-permissions.xml"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  # every registered type has its source
  n=0
  while IFS= read -r cls; do
    n=$((n+1))
    [ -f "$M/AcmeExport-rt/src/${cls//.//}.java" ] || { echo "no source for $cls"; false; }
  done < <(grep -o 'class="[^"]*"' "$M/AcmeExport-rt/module-include.xml" | sed 's/class="//; s/"$//')
  [ "$n" -eq 2 ]
  # a component module, not a library: no `type:` header, and the library plumbing is replaced
  run grep -c '^type:' "$M/MODULE-MAP.md"
  [ "$output" -eq 0 ]
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles "$OUT/AcmeExport"
  [ "$status" -eq 1 ]
}

@test "TC-SVC2: the emitted service tree passes lint-module-map and lint-structure with no row, and has no station-test overlay" {
  # Named mutation: list BModuleAExportJob.java in no row of templates/service-job/MODULE-MAP.md -> MM4 FAIL.
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  run "$KIT/toolbelt/lint-module-map.sh" "$OUT/Acme/Acme"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$KIT/toolbelt/lint-structure.sh" "$OUT/Acme/Acme"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  [ ! -e "$OUT/Acme/Acme/Acme-rt/moduleTest-include.xml" ]
}

@test "TC-SVC3: the job keeps the job contract: snapshot in the constructor, cooperative cancel, plain file name; the action submits with the caller's Context (#1548)" {
  # Named mutation: read service.getFileName() inside run() (the live slot) -> the snapshot check fails.
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme"
  job="$P/BAcmeExportJob.java"
  grep -q 'this.fileName = service.getFileName();' "$job"
  grep -q 'if (!isAlive()) throw new JobCancelException();' "$job"
  grep -q 'AcmeExport.isPlainFileName(fileName)' "$job"
  grep -q 'StandardCharsets.UTF_8' "$job"
  grep -q 'createFileToOverwrite' "$job"
  run grep -c 'service\.get' "$job"
  [ "$output" -eq 3 ]   # the constructor's three reads (file name, overwrite, names), none in run()
  # Named mutation: submit(null) again (or drop the Context parameter) -> the job has no user or audit record.
  grep -q 'public void doExportNow(Context cx)' "$P/BAcmeService.java"
  grep -q 'new BAcmeExportJob(this).submit(cx);' "$P/BAcmeService.java"
  run grep -c 'submit(null)' "$P/BAcmeService.java"
  [ "$output" -eq 0 ]
  grep -q 'getServiceTypes' "$P/BAcmeService.java"
  grep -q 'implements BIRestrictedComponent' "$P/BAcmeService.java"
}

@test "TC-SVC4: the scaffolded export neutralises CSV formula cells and its pure test passes (a missing javac is a failure)" {
  # Named mutation: return the quoted field without the leading apostrophe -> the pure test fails.
  command -v javac >/dev/null || { echo "javac is required: this test never skips"; false; }
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$OUT/Acme/Acme/Acme-rt"
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 classes, "*" tests, 0 failures"* ]]
  # the rule is kitCommon's CsvCell (the export model is its thin adapter, KC5 in scaffold-module-kit-common.bats)
  grep -q "NUMBER.matcher" "$OUT/Acme/kitCommon/kitCommon-rt/src/com/example/kitCommon/model/CsvCell.java"
}

@test "TC-SVC5: the job streams its rows through a writer and logs every Nth row, not every row (#1567 F7)" {
  # Named mutation: collect the output in a StringBuilder again, or log every name -> a check below fails.
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme"
  job="$P/BAcmeExportJob.java"
  run grep -c 'StringBuilder' "$job"
  [ "$output" -eq 0 ]
  grep -q 'new BufferedWriter(new OutputStreamWriter(os, StandardCharsets.UTF_8))' "$job"
  grep -q 'AcmeExport.logRow(i, names.length)' "$job"
  run grep -c 'log().message(names' "$job"
  [ "$output" -eq 0 ]
  grep -q 'log().message(' "$job"
}

@test "TC-SVC6: the job writes the export power-safe (temp file, sync, move) and lint-power-safe-write is clean on it (#1614)" {
  # Named mutation: write straight to the target again (drop the .tmp, the sync or the replace) -> the lint WARNs.
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme"
  job="$P/BAcmeExportJob.java"
  grep -q 'file:^" + fileName + ".tmp"' "$job"
  grep -q 'getFD().sync()' "$job"
  grep -q 'AcmeExport.replace(' "$job"
  run grep -c 'power-safe-ok' "$job"
  [ "$output" -eq 0 ]   # a real fix, not a marker
  run "$KIT/toolbelt/lint-power-safe-write.sh" --strict "$OUT/Acme/Acme/Acme-rt/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"WARN"* ]]
}

@test "TC-SVC7: the export refuses a list past the cap before it touches a file, and the cap test passes (#1548)" {
  # Named mutation: drop requireWithinCap from run() (or raise MAX_NAMES without the test) -> a check below fails.
  command -v javac >/dev/null || { echo "javac is required: this test never skips"; false; }
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme"
  job="$P/BAcmeExportJob.java"
  grep -q 'AcmeExport.requireWithinCap(names.length);' "$job"
  # the cap is checked before the temp file is created, so a refused list leaves the previous export whole
  [ "$(grep -n 'requireWithinCap' "$job" | head -1 | cut -d: -f1)" -lt "$(grep -n 'createFileToOverwrite' "$job" | head -1 | cut -d: -f1)" ]
  grep -q 'MAX_NAMES = 1000;' "$P/model/AcmeExport.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$OUT/Acme/Acme/Acme-rt" com.example.Acme.model.AcmeExportTest
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK ("* ]]
}

@test "TC-SVC8: an existing export file is refused unless the overwrite slot is set; the decision is pure and tested (#1567 G5)" {
  # Named mutation: drop requireMayWrite from run() (or default overwrite to true) -> a check below fails.
  command -v javac >/dev/null || { echo "javac is required: this test never skips"; false; }
  run "$SC" Acme "$OUT" --type service --with-sample export --vendor Example
  [ "$status" -eq 0 ]
  P="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme"
  job="$P/BAcmeExportJob.java"
  grep -q 'AcmeExport.requireMayWrite(fileName, files.exists(destPath), overwrite);' "$job"
  grep -q 'this.overwrite = service.getOverwrite();' "$job"
  # the check runs before a row is written, and the refused run takes its own temp file out again
  [ "$(grep -n 'requireMayWrite' "$job" | head -1 | cut -d: -f1)" -lt "$(grep -n 'out.write(' "$job" | head -1 | cut -d: -f1)" ]
  grep -q 'files.delete(tmpPath);' "$job"
  # the slot defaults to false and needs admin to write (no operator flag), and has a lexicon name
  grep -q '@NiagaraProperty(name = "overwrite", type = "boolean", defaultValue = "false")' "$P/BAcmeService.java"
  grep -q '^overwrite=' "$OUT/Acme/Acme/Acme-rt/module.lexicon"
  grep -q 'requireMayWrite("export-1.csv", true, false)' "$OUT/Acme/Acme/Acme-rt/srcTest/test/com/example/Acme/model/AcmeExportTest.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$OUT/Acme/Acme/Acme-rt" com.example.Acme.model.AcmeExportTest
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK ("* ]]
  run "$KIT/toolbelt/lint-structure.sh" "$OUT/Acme/Acme"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

# ---------------------------------------------------------------------------------------------------------
# --with-doc: the -doc help part (types/structure.md § -doc help profile). [ev: course slides-doc, SDK envCtrlDriver-doc]
# ---------------------------------------------------------------------------------------------------------

@test "TC-DOC-A: --with-doc adds the -doc part, the page named by the registered type (no B), a plumbing row; lints stay clean" {
  # Named mutation: name the page doc/Acme-BAcme.html (the class name) -> the page-name check fails.
  run "$SC" Acme "$OUT" --vendor Example --with-doc
  [ "$status" -eq 0 ]
  D="$OUT/Acme/Acme/Acme-doc"
  for f in Acme-doc.gradle.kts module-include.xml module-permissions.xml src/doc/toc.xml src/doc/index.html src/doc/Acme-Acme.html; do
    [ -f "$D/$f" ] || { echo "missing: $f"; false; }
  done
  grep -q 'runtimeProfile.set(doc)' "$D/Acme-doc.gradle.kts"
  grep -q 'moduleName.set("Acme")' "$D/Acme-doc.gradle.kts"
  grep -q 'bajadocs(project(":Acme-rt"))' "$D/Acme-doc.gradle.kts"
  grep -q 'target="Acme-Acme.html"' "$D/src/doc/toc.xml"
  grep -q 'name="Acme"' "$OUT/Acme/Acme/Acme-rt/module-include.xml"   # the registered type name the page is named after
  run grep -c 'Acme-doc/src/doc/Acme-Acme.html' "$OUT/Acme/Acme/MODULE-MAP.md"
  [ "$output" -eq 1 ]
  run "$KIT/toolbelt/lint-module-map.sh" "$OUT/Acme/Acme"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$KIT/toolbelt/lint-structure.sh" "$OUT/Acme/Acme"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TC-DOC-B: the page follows the type: Network for a driver, Service for a service; the flag position is free" {
  run "$SC" Acme "$OUT" --with-doc --type driver --vendor Example
  [ "$status" -eq 0 ]
  [ -f "$OUT/Acme/Acme/Acme-doc/src/doc/Acme-AcmeNetwork.html" ]
  grep -q 'name="AcmeNetwork"' "$OUT/Acme/Acme/Acme-rt/module-include.xml"
  run "$SC" Svc "$OUT" --vendor Example --type service --with-doc
  [ "$status" -eq 0 ]
  [ -f "$OUT/Svc/Svc/Svc-doc/src/doc/Svc-SvcService.html" ]
  grep -q 'name="SvcService"' "$OUT/Svc/Svc/Svc-rt/module-include.xml"
}

@test "TC-DOC-C: a run without --with-doc emits no -doc part; --with-doc on a library is exit 2 and writes nothing" {
  run "$SC" Plain "$OUT" --vendor Example
  [ "$status" -eq 0 ]
  [ ! -e "$OUT/Plain/Plain/Plain-doc" ]
  run "$SC" Lib "$OUT" --type library --with-doc --vendor Example
  [ "$status" -eq 2 ]
  [ "$output" = "scaffold-module: --with-doc needs a type that registers a component type; library has none" ]
  [ ! -e "$OUT/Lib" ]
}

@test "TC-DOC-D: the usage names --type service, --with-doc, --with-offload and --with-sample" {
  run "$SC"
  [ "$status" -eq 2 ]
  grep -qxF service <<<"$(usage_types "$output")"
  [[ "$output" == *"--type <"*">] [--with-doc] [--with-offload] [--with-sample export]"* ]]
}
