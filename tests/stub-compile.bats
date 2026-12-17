#!/usr/bin/env bats
# stub-compile.bats — black-box tests of go/cmd/stub-compile and its ci-local wrapper (#1571). The stubs come from stub-gen
# over a tiny install built with javac and jar; a host without either FAILS the file (a missing tool is never a skip).
# The not-available state is an explicit exit code (3), asserted here, never a bats skip.

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  command -v javac >/dev/null || { echo "stub-compile.bats needs javac on PATH" >&2; return 1; }
  command -v jar >/dev/null || { echo "stub-compile.bats needs jar on PATH" >&2; return 1; }
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  SG="$(go_tool_bin "$ROOT/go" stub-gen)" || return 1
  SC="$(go_tool_bin "$ROOT/go" stub-compile)" || return 1
  export SG SC
}

# _guide <file> <fence info> <body> — write a guide with one fenced block (the fence built here: a literal one in a
# single-quoted printf trips shellcheck SC2016).
_guide() {
  local f=$'\x60\x60\x60'
  printf '# Guide\n\n%s%s\n%s\n%s\n' "$f" "$2" "$3" "$f" > "$T/repo/build-n4-module-kit/types/$1"
}

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  T="$BATS_TEST_TMPDIR"
  mkdir -p "$T/install/modules" "$T/jsrc/javax/baja/sys" "$T/classes" "$T/repo/build-n4-module-kit/types" \
    "$T/repo/build-n4-module-kit/templates/t/src"
  cat > "$T/jsrc/javax/baja/sys/BComponent.java" <<'JAVA'
package javax.baja.sys;
public class BComponent { public String getName() { return "x"; } }
JAVA
  javac -source 8 -target 8 -nowarn -d "$T/classes" "$T/jsrc/javax/baja/sys/BComponent.java" 2>/dev/null
  jar cf "$T/install/modules/baja.jar" -C "$T/classes" .
  export KIT_STUBS_ROOT="$T/stubs" KIT_JUNIT_JAR="$T/no-junit.jar" HOME="$T/home"
  mkdir -p "$HOME"
  "$SG" --install "$T/install" --version 1.2.3.4 >/dev/null
  _guide a.md java $'BComponent c = new BComponent();\nc.getName();'
  printf 'import javax.baja.sys.BComponent;\npublic class A { String f(BComponent c) { return c.getName(); } }\n' \
    > "$T/repo/build-n4-module-kit/templates/t/src/A.java"
}

@test "SC1: real API in a snippet and a template passes, exit 0, with the counts" {
  run "$SC" --root "$T/repo"
  [ "$status" -eq 0 ]
  [[ "$output" == *"files: 1 compile in 1 groups"* ]]
  [[ "$output" == *"snippets: 1 compile (0 failed"* ]]
  [[ "$output" == *"stub-compile: PASS"* ]]
}

@test "SC2: a wrong API name in a guide snippet fails the gate, exit 1, naming the guide and the symbol" {
  _guide a.md java $'BComponent c = new BComponent();\nc.postAsync();'
  run "$SC" --root "$T/repo"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL snippet:build-n4-module-kit/types/a.md:"* ]]
  [[ "$output" == *"cannot find symbol (method postAsync())"* ]]
}

@test "SC3: a wrong API name in a template fails the gate, exit 1" {
  printf 'import javax.baja.sys.BComponent;\npublic class A { Object f(BComponent c) { return c.getNom(); } }\n' \
    > "$T/repo/build-n4-module-kit/templates/t/src/A.java"
  run "$SC" --root "$T/repo"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL file:build-n4-module-kit/templates/t/src/A.java"* ]]
}

@test "SC4: --update-baseline records the failure with its reason and the rerun passes; a new one fails again" {
  _guide a.md java 'c.nope();'
  run "$SC" --root "$T/repo" --update-baseline
  [ "$status" -eq 0 ]
  grep -q ' | cannot find symbol (variable c)' "$T/repo/build-n4-module-kit/stub-compile-baseline.txt"
  run "$SC" --root "$T/repo"
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 baselined"* ]]
  _guide b.md java 'BComponent.nothing();'
  run "$SC" --root "$T/repo"
  [ "$status" -eq 1 ]
}

@test "SC5: a java-pseudo fence is not compiled and is counted" {
  _guide b.md java-pseudo 'this is not java'
  run "$SC" --root "$T/repo"
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 pseudo skipped"* ]]
}

@test "SC6: no stubs is exit 3 with the stub-gen hint, never a pass" {
  KIT_STUBS_ROOT="$T/none" run "$SC" --root "$T/repo"
  [ "$status" -eq 3 ]
  [[ "$output" == *"stubs not available, run stub-gen"* ]]
  [[ "$output" != *"PASS"* ]]
}

@test "SC7: the ci-local wrapper reports missing stubs without failing unless KIT_REQUIRE_STUBS is set" {
  KIT_STUBS_ROOT="$T/none" KIT_REQUIRE_STUBS='' run bash "$ROOT/scripts/lib/ci-local-stubs.sh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"unchecked skip: stub-compile: stubs not available, run stub-gen"* ]]
  KIT_STUBS_ROOT="$T/none" KIT_REQUIRE_STUBS=1 run bash "$ROOT/scripts/lib/ci-local-stubs.sh"
  [ "$status" -eq 1 ]
  [[ "$output" == *"KIT_REQUIRE_STUBS is set"* ]]
}

@test "SC8: no javac is exit 4, distinct from no stubs" {
  run "$SC" --root "$T/repo" --javac "$T/no-such-javac"
  [ "$status" -eq 4 ]
}

@test "SC9: a template written before slotomatic ran compiles; a wrong accessor still fails; nothing is written" {
  local src="$T/repo/build-n4-module-kit/templates/t/src/A.java" body c
  for c in Property Type; do # named by the emulated members; the tiny install has BComponent only
    printf 'package javax.baja.sys;\npublic class %s { }\n' "$c" > "$KIT_STUBS_ROOT/1.2.3.4/src/javax/baja/sys/$c.java"
  done
  body='double f() { setSetpoint(getSetpoint()); return getSetpoint(); }'
  printf '%s\n' 'import javax.baja.sys.BComponent;' \
    '@interface NiagaraProperty { String name(); String type(); String defaultValue(); }' \
    '@NiagaraProperty(name = "setpoint", type = "double", defaultValue = "0d")' \
    "public class A extends BComponent { $body }" > "$src"
  before="$(find "$T/repo" -type f | sort | xargs ls -l --time-style=+%s)"
  run "$SC" --root "$T/repo"
  [ "$status" -eq 0 ]
  [ "$before" = "$(find "$T/repo" -type f | sort | xargs ls -l --time-style=+%s)" ]
  printf '%s\n' 'import javax.baja.sys.BComponent;' \
    '@interface NiagaraProperty { String name(); String type(); String defaultValue(); }' \
    '@NiagaraProperty(name = "setpoint", type = "double", defaultValue = "0d")' \
    'public class A extends BComponent { double f() { return getSetpont(); } }' > "$src"
  run "$SC" --root "$T/repo"
  [ "$status" -eq 1 ]
  [[ "$output" == *"A.java:4"* ]]
  [[ "$output" == *"cannot find symbol (method getSetpont())"* ]]
}

@test "SC10: a snippet that declares its own class fails on a wrong API name, exit 1" {
  _guide a.md java 'public class Mine extends BComponent { Object f() { return getNom(); } }'
  run "$SC" --root "$T/repo"
  [ "$status" -eq 1 ]
  [[ "$output" == *"cannot find symbol (method getNom())"* ]]
}

@test "SC-JVM: tune short-lived compilers only if supported, keeping the same gate result" {
  bats_require_minimum_version 1.5.0
  export TRACE="$T/trace"
  cat > "$T/compiler" <<\SH
#!/bin/sh
mode=plain
if [ "$1" = -J-XX:TieredStopAtLevel=1 ]; then
  [ "$2" = -J-XX:+UseSerialGC ] && [ "$3" = -J-XX:ActiveProcessorCount=2 ] || exit 2
  [ "$SUPPORT" = tuned ] || exit 1
  mode=tuned
  shift 3
fi
if [ "$1" != -version ]; then echo "$mode" >> "$TRACE"; fi
exec javac "$@"
SH
  chmod +x "$T/compiler"
  run --separate-stderr "$SC" --root "$T/repo"
  [ "$status" -eq 0 ]
  local expected="$output" diagnostics="${stderr?missing Bats stderr capture}"
  for SUPPORT in tuned plain; do
    export SUPPORT
    : > "$TRACE"
    run --separate-stderr "$SC" --root "$T/repo" --javac "$T/compiler"
    [ "$status" -eq 0 ]
    [ "$output" = "$expected" ]
    [ "$stderr" = "$diagnostics" ]
    [ "$(sort -u "$TRACE")" = "$SUPPORT" ]
  done
}
