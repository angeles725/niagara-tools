#!/usr/bin/env bats
# stub-gen.bats — black-box tests of go/cmd/stub-gen (#1571): signature-only Java stubs written from the class files of
# an install's modules/*.jar. The install here is a tiny one built with javac and jar; a host without either FAILS
# the file (a missing tool is never a skip). The Go suite (go/internal/stubgen) holds the signature-level cases.

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  command -v javac >/dev/null || { echo "stub-gen.bats needs javac on PATH" >&2; return 1; }
  command -v jar >/dev/null || { echo "stub-gen.bats needs jar on PATH" >&2; return 1; }
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  SG="$(go_tool_bin "$ROOT/go" stub-gen)" || return 1
  export SG
}

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  INSTALL="$BATS_TEST_TMPDIR/Niagara-9.8.7.6"
  mkdir -p "$INSTALL/modules" "$BATS_TEST_TMPDIR/src/demo" "$BATS_TEST_TMPDIR/classes"
  cat > "$BATS_TEST_TMPDIR/src/demo/BThing.java" <<'JAVA'
package demo;
public class BThing {
  public static final int MAX = 7;
  public BThing(String name) { System.out.println("SECRET_BODY_MARKER " + name); }
  public String getName() { return "SECRET_BODY_MARKER"; }
  private void hidden() { }
}
JAVA
  javac -source 8 -target 8 -nowarn -d "$BATS_TEST_TMPDIR/classes" "$BATS_TEST_TMPDIR/src/demo/BThing.java" 2>/dev/null
  jar cf "$INSTALL/modules/demo-rt.jar" -C "$BATS_TEST_TMPDIR/classes" .
  export KIT_STUBS_ROOT="$BATS_TEST_TMPDIR/stubs"
}

@test "SG1: no --install is a usage error, exit 2" {
  run "$SG"
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: stub-gen --install"* ]]
}

@test "SG2: the stub keeps the signature and the constant and drops every body and private member" {
  run "$SG" --install "$INSTALL"
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 jars, "*"stub types written to $KIT_STUBS_ROOT/9.8.7.6"* ]]
  stub="$KIT_STUBS_ROOT/9.8.7.6/src/demo/BThing.java"
  grep -q 'public static final int MAX = 7;' "$stub"
  grep -q 'public java.lang.String getName() { throw new UnsupportedOperationException(); }' "$stub"
  ! grep -q 'SECRET_BODY_MARKER' "$stub" || return 1
  ! grep -q 'hidden' "$stub" || return 1
}

@test "SG3: the version comes from the install directory name, and a rerun replaces its own output" {
  run "$SG" --install "$INSTALL"
  [ "$status" -eq 0 ]
  run "$SG" --install "$INSTALL"
  [ "$status" -eq 0 ]
  [ -f "$KIT_STUBS_ROOT/9.8.7.6/manifest.txt" ]
}

@test "SG4: an install without modules/*.jar is exit 1 naming the directory" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$SG" --install "$BATS_TEST_TMPDIR/empty" --out "$BATS_TEST_TMPDIR/out"
  [ "$status" -eq 1 ]
  [[ "$output" == *"no modules/*.jar under $BATS_TEST_TMPDIR/empty"* ]]
}

@test "SG5: an output directory holding someone else's src is refused, not emptied" {
  mkdir -p "$BATS_TEST_TMPDIR/out/src"
  echo keep > "$BATS_TEST_TMPDIR/out/src/mine.txt"
  run "$SG" --install "$INSTALL" --out "$BATS_TEST_TMPDIR/out"
  [ "$status" -eq 1 ]
  [[ "$output" == *"did not write"* ]]
  [ -f "$BATS_TEST_TMPDIR/out/src/mine.txt" ]
}
