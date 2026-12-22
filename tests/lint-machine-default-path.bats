#!/usr/bin/env bats
# lint-machine-default-path.bats — G43: a default value that is an absolute machine path (developer home,
# temporary directory, scratchpad) in Java, rc JavaScript or .properties is a WARN row; the rule's table tests live in
# go/internal/lint/rules/machinedefaultpath. [ev: retro go-lint-machine-default-path Δ1]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  MDP="$KIT/toolbelt/lint-machine-default-path.sh"
  SRC="$BATS_TEST_TMPDIR/Mod/src/com/x"
  mkdir -p "$SRC"
}

@test "MDP-usage: no argument prints the usage and exits 3" {
  run "$MDP"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-machine-default-path.sh [--strict] <module-root>..." ]
}

@test "MDP-K20: an empty root is the ERROR row, exit 3, never a clean pass" {
  # Mutation: MDP-K20 -- dropping the engine empty-root guard reports an empty root as a clean exit 0
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-machine-default-path  $BATS_TEST_TMPDIR/Mod  no *.java or *.js or *.properties sources found (wrong path or empty source tree)" ]
}

HINT=" -- take it from a slot, a station-relative ORD, an environment variable or the site table (METHODOLOGY.md § rt)"

@test "MDP1: a home-directory field default is one WARN row, exit 0" {
  # Mutation: MDP1 -- dropping the field-initializer context passes static final String DIR = "/home/me/x" clean
  printf 'package com.x;\npublic class BCfg {\n  static final String DIR = "/home/me/x";\n}\n' > "$SRC/BCfg.java"
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-machine-default-path  $SRC/BCfg.java:3  machine-specific default \"/home/me/x\" in a field initializer$HINT" ]
}

@test "MDP-strict: the same row exits 1 under --strict" {
  # Mutation: MDP-strict -- giving the rule a non-WARN severity exits 0 under --strict with a row
  printf 'package com.x;\npublic class BCfg {\n  static final String DIR = "/home/me/x";\n}\n' > "$SRC/BCfg.java"
  run "$MDP" --strict "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 1 ]
  [[ "$output" == "WARN  lint-machine-default-path  $SRC/BCfg.java:3  "* ]]
}

@test "MDP4: an rc JavaScript const default is a WARN row; the same line outside rc/ is not" {
  # Mutation: MDP4 -- dropping the rc JavaScript pass passes const DIR = "/home/me/x" in src/rc clean
  mkdir -p "$BATS_TEST_TMPDIR/Mod/src/rc/js" "$BATS_TEST_TMPDIR/Mod/tools"
  printf '(function () {\n  const DIR = "/home/me/x";\n})();\n' > "$BATS_TEST_TMPDIR/Mod/src/rc/js/app.js"
  printf 'const DIR = "/home/me/x";\n' > "$BATS_TEST_TMPDIR/Mod/tools/gen.js"
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-machine-default-path  $BATS_TEST_TMPDIR/Mod/src/rc/js/app.js:2  machine-specific default \"/home/me/x\" in a const/let/var initializer$HINT" ]
}

@test "MDP5: a Windows user home under another gradle.properties key is a WARN row with the loaded value" {
  # Mutation: MDP5 -- dropping the .properties pass passes export_dir=C:\\Users\\... clean
  printf 'niagara_home=C:\\\\Niagara\\\\Niagara-4.14\nexport_dir=C:\\\\Users\\\\me\\\\N4\n' > "$BATS_TEST_TMPDIR/Mod/gradle.properties"
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-machine-default-path  $BATS_TEST_TMPDIR/Mod/gradle.properties:2  machine-specific default \"C:\\Users\\me\\N4\" in a .properties value$HINT" ]
}

@test "MDP6: the four build-location keys in gradle.properties print no row, exit 0 under --strict (R10-D8: L10 owns them)" {
  # Mutation: MDP6 -- dropping the build-location-key check WARNs niagara_user_home=C:\\Users\\... and exits 1 under --strict
  printf 'niagara_home=/home/me/N4\nniagara_user_home=C:\\\\Users\\\\equipo\\\\Niagara4.14\\\\X\nnodeHome=/home/me/node\norg.gradle.java.installations.paths=/home/me/jdk8\n' > "$BATS_TEST_TMPDIR/Mod/gradle.properties"
  run "$MDP" --strict "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MDP7: the same key in a kit template fixture prints no row either (lint-structure L10 FAILs it, K16)" {
  # Mutation: MDP7 -- restoring a kit-fixture exception reports a fixture's niagara_user_home as a WARN row
  FIX="$BATS_TEST_TMPDIR/build-n4-module-kit/fixtures/MinimalPan"
  mkdir -p "$FIX"
  printf 'niagara_user_home=C:\\\\Users\\\\me\\\\N4\nexport_dir=/home/me/x\n' > "$FIX/gradle.properties"
  run "$MDP" --strict "$FIX"
  [ "$status" -eq 1 ]
  [ "$output" = "WARN  lint-machine-default-path  $FIX/gradle.properties:2  machine-specific default \"/home/me/x\" in a .properties value$HINT" ]
}

@test "MDP2: a path quoted in a Javadoc and a station-relative default are clean" {
  # Mutation: MDP2 -- reading comment text flags a /home/ path quoted in a Javadoc
  printf 'package com.x;\n/** Was String DIR = "/home/me/x". */\npublic class BCfg {\n  static final String DIR = "file:^data/x";\n}\n' > "$SRC/BCfg.java"
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MDP3: a local variable in a method is not a default" {
  # Mutation: MDP3 -- dropping the method-body check flags a local variable in a method
  printf 'package com.x;\npublic class BCfg {\n  void f() {\n    String d = "/tmp/x";\n  }\n}\n' > "$SRC/BCfg.java"
  run "$MDP" "$BATS_TEST_TMPDIR/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MDP8: a markdown file with a real account in a home or user path is a WARN row; a placeholder is not (#1504)" {
  # Mutation: MDP8 -- dropping the markdown pass passes a copied command that names a real WSL user directory
  mkdir -p "$BATS_TEST_TMPDIR/Docs"
  # shellcheck disable=SC2016  # the markdown text is literal, nothing is expanded
  printf '# Build\n\n```\ngradlew -Pniagara_user_home=/mnt/c/Users/jdoe/N4 build\ngradlew -Pniagara_user_home=/mnt/c/Users/<user>/N4 build\n```\n' > "$BATS_TEST_TMPDIR/Docs/R.md"
  run "$MDP" "$BATS_TEST_TMPDIR/Docs"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-machine-default-path  $BATS_TEST_TMPDIR/Docs/R.md:4  machine-specific path \"/mnt/c/Users/jdoe/N4\" in a markdown line -- name the account with a placeholder such as <user>; a real home directory is the developer's machine, not the module's" ]
  run "$MDP" --strict "$BATS_TEST_TMPDIR/Docs"
  [ "$status" -eq 1 ]
}

@test "MDP9: the repository's own docs/knowledge-base carries no machine path (#1504)" {
  # Mutation: MDP9 -- a real user directory back in docs/knowledge-base exits 1 here
  run "$MDP" --strict "$BATS_TEST_DIRNAME/../docs/knowledge-base"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "MDP10: all of docs/ and the root guides carry no machine path (#1504)" {
  # Mutation: MDP10 -- a real user directory in docs/GOTCHAS.md, CLAUDE.md, README.md or CONTRIBUTING.md exits 1 here
  root="$BATS_TEST_DIRNAME/.."
  mkdir -p "$BATS_TEST_TMPDIR/guides"
  cp "$root/CLAUDE.md" "$root/CONTRIBUTING.md" "$BATS_TEST_TMPDIR/guides/"
  if [ -e "$root/README.md" ]; then
    cp "$root/README.md" "$BATS_TEST_TMPDIR/guides/"
  fi
  for dir in "$root/docs" "$BATS_TEST_TMPDIR/guides"; do
    run "$MDP" --strict "$dir"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
  done
}

@test "MDP10b: the same sweep fails on a real account planted in a copy of the root guides" {
  root="$BATS_TEST_DIRNAME/.."
  mkdir -p "$BATS_TEST_TMPDIR/guides"
  cp "$root/CLAUDE.md" "$BATS_TEST_TMPDIR/guides/"
  printf '\n    gradlew -Pniagara_user_home=/mnt/c/Users/jdoe/N4 build\n' >> "$BATS_TEST_TMPDIR/guides/CLAUDE.md"
  run "$MDP" --strict "$BATS_TEST_TMPDIR/guides"
  [ "$status" -eq 1 ]
  [[ "$output" == *"CLAUDE.md:"*"/mnt/c/Users/jdoe/N4"* ]]
}
