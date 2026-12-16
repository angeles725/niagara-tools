#!/usr/bin/env bats
# lint-migration-readiness.bats — module code that breaks when the Niagara release leaves Java 8 WARNs, with one summary row (issue #1574).
# The rule's golden cases live in go/internal/lint/rules/migrationreadiness; the trees here are built in the test's temp dir.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-migration-readiness.sh"
  M="$BATS_TEST_TMPDIR/Mod"
  mkdir -p "$M/Mod-rt/src/com/x"
}

@test "MR-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-migration-readiness.sh [--strict] <module-root>" ]
}

@test "MR-empty: a root with no *.java and no build file is an env error (exit 3)" {
  rm -r "$M/Mod-rt"
  echo notes > "$M/README.txt"
  run "$L" "$M"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-migration-readiness  $M  no *.java and no build file under the root (wrong path: pass the module root)" ]
}

@test "MR-fixtures: the MinimalPan and MinimalDriver module roots are clean under --strict" {
  # Mutation: MR2 -- dropping the supported com.sun allow-list, or MR1 reading comments as code, WARNs a clean fixture
  for fx in MinimalPan MinimalDriver; do
    run "$L" --strict "$KIT/fixtures/$fx"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
  done
}

@test "MR1: each category WARNs with its name, the summary counts them, and a comment is no use" {
  cat > "$M/Mod-rt/src/com/x/BAll.java" <<'JAVA'
package com.x;

import sun.misc.Unsafe;
import javax.xml.bind.JAXBContext;

public class BAll
{
  // SecurityManager in a comment is no use
  private Thread worker;
  protected void finalize() {}
  void a(java.lang.reflect.Field f) throws Exception
  {
    System.setSecurityManager(null);
    f.setAccessible(true);
    worker.stop();
  }
}
JAVA
  printf 'tasks.withType<JavaCompile> {\n  options.compilerArgs += ["-source", "8"]\n}\n' > "$M/Mod-rt/build.gradle.kts"
  run "$L" "$M"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c '^WARN  lint-migration-readiness  ')" -eq 7 ]
  for c in security-manager jvm-internals reflection javaee-removed thread-stop finalizer java8-flags; do
    [[ "$output" == *"  $c: "* ]] || { echo "no $c row"; false; }
  done
  [[ "$output" != *"BAll.java:8 "* ]]
  [[ "$output" == *"ADVISORY  migration-summary  $M: findings 7: security-manager 1, jvm-internals 1, reflection 1, javaee-removed 1, thread-stop 1, finalizer 1, java8-flags 1; effort M"* ]]
  run "$L" --strict "$M"
  [ "$status" -eq 1 ]
}

@test "MR2: the supported com.sun APIs are clean" {
  printf 'package com.x;\n\nimport com.sun.jna.Native;\nimport com.sun.net.httpserver.HttpServer;\n\npublic class BOk {}\n' > "$M/Mod-rt/src/com/x/BOk.java"
  run "$L" --strict "$M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MR3: a build file with a --release is clean, without it the pin WARNs" {
  # Mutation: MR3 -- ignoring --release WARNs a build file that checks the Java 8 API
  printf 'package com.x;\n\npublic class BOk {}\n' > "$M/Mod-rt/src/com/x/BOk.java"
  printf 'tasks.withType<JavaCompile> {\n  options.release.set(8)\n  sourceCompatibility = JavaVersion.VERSION_1_8\n}\n' > "$M/Mod-rt/build.gradle.kts"
  run "$L" --strict "$M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  printf 'java { sourceCompatibility = JavaVersion.VERSION_1_8 }\n' > "$M/Mod-rt/build.gradle.kts"
  run "$L" "$M"
  [ "$status" -eq 0 ]
  [[ "$output" == *"build.gradle.kts:1  java8-flags: sourceCompatibility 8 pins Java 8 with no --release"* ]]
}

@test "MR4: srcTest/ and a part's build/ output are not read" {
  mkdir -p "$M/Mod-rt/srcTest/com/x" "$M/Mod-rt/build/gen"
  printf 'package com.x;\n\nimport sun.misc.Unsafe;\n\npublic class BT {}\n' | tee "$M/Mod-rt/srcTest/com/x/BT.java" "$M/Mod-rt/build/gen/BG.java" > /dev/null
  printf 'package com.x;\n\npublic class BOk {}\n' > "$M/Mod-rt/src/com/x/BOk.java"
  run "$L" --strict "$M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MR-guide: the lint index cites the official documentation for it (LDC) and the guide names it" {
  run bash "$KIT/toolbelt/kit-state.sh" lint-index
  [ "$status" -eq 0 ]
  row="$(printf '%s\n' "$output" | grep -F 'toolbelt/lint-migration-readiness.sh' | head -n 1)"
  [[ "$row" == *"types/java-migration.md:"* ]]
  doc="$(printf '%s\n' "$row" | awk -F'|' '{ d=$(NF-1); gsub(/ /, "", d); print d }')"   # the Doc column
  [[ "$doc" == types/java-migration.md:* ]] || { echo "Doc column: $doc"; false; }
}
