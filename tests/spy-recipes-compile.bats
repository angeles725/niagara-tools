#!/usr/bin/env bats
# The spy-page recipes of types/observability.md § 2 compile against the platform jars (issue #1289).
# A leaf page for Spy.ROOT extends Spy and overrides write(SpyWriter); a component's own page overrides
# BObject.spy(SpyWriter). The old form (`implements SpyDir` + spy(SpyWriter)) did not compile and must stay refused.
# Needs javac and a Niagara install (baja.jar, driver-rt.jar): NIAGARA_MODULES, else NIAGARA_HOME/modules, else the
# newest /mnt/c/Niagara/*/modules; it skips on a host without them (local-only, the jars are not on a runner).
setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  DOC="${SPY_RECIPES_DOC:-$KIT/types/observability.md}"   # the override lets a test read another revision
  W="$BATS_TEST_TMPDIR/w"
  mkdir -p "$W"
}

# java_block <n>: the n-th ```java or ```java-pseudo block of "## 2 · Spy pages"
# (1 registration, 2 leaf page, 3 component page).
java_block() {
  awk -v want="$1" '
    /^## 2 · Spy pages/ { sec = 1; next }
    /^## 3 · / { sec = 0 }
    sec && /^```java(-pseudo)?$/ { n++; inb = (n == want); next }
    sec && /^```$/ { inb = 0; next }
    inb { print }' "$DOC"
}

need_jars() {
  command -v javac >/dev/null 2>&1 || skip "no javac on PATH"
  local m="${NIAGARA_MODULES:-}"
  [ -n "$m" ] || { [ -n "${NIAGARA_HOME:-}" ] && m="$NIAGARA_HOME/modules"; } || true
  if [ -z "$m" ]; then
    local d
    for d in /mnt/c/Niagara/*/modules; do [ -d "$d" ] && m="$d"; done   # the glob sorts: the last is the newest
  fi
  { [ -n "$m" ] && [ -f "$m/baja.jar" ] && [ -f "$m/driver-rt.jar" ] \
    && [ -f "$m/alarm-rt.jar" ]; } \
    || skip "no Niagara modules (baja.jar, driver-rt.jar, alarm-rt.jar) for the spy recipe compile (local-only)"
  CP="$m/baja.jar:$m/driver-rt.jar:$m/alarm-rt.jar"
}

compile() { # compile <file>...: javac for Java 8 against the platform jars (JDK 8's javac has no --release)
  local rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$W/out"   # JDK 8's javac does not create the -d directory
  run javac "${rel[@]}" -nowarn -proc:none -d "$W/out" -cp "$CP" "$@"
}

@test "SPY-C0: section 2 holds the three java blocks the other tests read" {
  [ -n "$(java_block 1)" ]
  [ -n "$(java_block 2)" ]
  [ -n "$(java_block 3)" ]
  [ -z "$(java_block 4)" ]
}

@test "SPY-C1: the registration and the leaf page (extends Spy, overrides write) compile" {
  need_jars
  {
    printf 'import javax.baja.spy.*;\nimport javax.baja.sys.*;\nimport java.util.*;\n'
    printf 'public abstract class BMyNetwork extends BComponent {\n'
    printf '  public static abstract class BMyDevice extends BComponent { int requests, noResponse; }\n'
    printf '  int totalCrcErrors; List<Object> queue = new ArrayList<>();\n'
    printf '  BMyDevice[] getDeviceList() { return new BMyDevice[0]; }\n'
    java_block 1
    java_block 2
    printf '}\n'
  } > "$W/BMyNetwork.java"
  compile "$W/BMyNetwork.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}

@test "SPY-C2: the component page (overrides spy, super first) compiles on BDeviceNetwork and BDevice" {
  need_jars
  {
    printf 'import javax.baja.spy.*;\nimport javax.baja.driver.*;\n'
    printf 'public abstract class PNet extends BDeviceNetwork {\n'
    java_block 3
    printf '}\n'
  } > "$W/PNet.java"
  {
    printf 'import javax.baja.spy.*;\nimport javax.baja.driver.*;\n'
    printf 'public abstract class PDev extends BDevice {\n'
    java_block 3
    printf '}\n'
  } > "$W/PDev.java"
  compile "$W/PNet.java" "$W/PDev.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}

@test "SPY-C3: the component page calls super.spy(out) before it prints" {
  run bash -c "$(declare -f java_block); DOC='$DOC'; java_block 3 | grep -n -E 'super\.spy\(out\)|startProps' | head -2"
  [ "$status" -eq 0 ]
  [[ "${lines[0]}" == *"super.spy(out)"* ]]
  [[ "${lines[1]}" == *"startProps"* ]]
}

@test "SPY-C4: the old form (implements SpyDir, an @Override of spy(SpyWriter)) is refused by javac" {
  # Mutation: SPY-C4 -- if the harness stops failing on this form, a wrong recipe would pass SPY-C1.
  need_jars
  cat > "$W/Old.java" <<'EOF'
import javax.baja.spy.*;
public class Old {
    private static class MyModuleSpy implements SpyDir {
        @Override
        public void spy(SpyWriter out) throws Exception { out.startProps(); out.endProps(); }
    }
}
EOF
  compile "$W/Old.java"
  [ "$status" -ne 0 ]
  [[ "$output" == *"interface expected here"* ]]
}

@test "SPY-C5: a leaf page that extends Spy without write(SpyWriter) is refused (the harness bites)" {
  need_jars
  {
    printf 'import javax.baja.spy.*;\nimport javax.baja.sys.*;\nimport java.util.*;\n'
    printf 'public abstract class BMyNetwork extends BComponent {\n'
    printf '  public static abstract class BMyDevice extends BComponent { int requests, noResponse; }\n'
    printf '  int totalCrcErrors; List<Object> queue = new ArrayList<>();\n'
    printf '  BMyDevice[] getDeviceList() { return new BMyDevice[0]; }\n'
    java_block 1
    java_block 2 | sed 's/public void write(/public void writeX(/'
    printf '}\n'
  } > "$W/BMyNetwork.java"
  compile "$W/BMyNetwork.java"
  [ "$status" -ne 0 ]
  [[ "$output" == *"does not override abstract method write(SpyWriter)"* ]]
}

@test "SPY-D1: the guide no longer carries the wrong access rule or the dead hogs address" {
  run grep -n -F '?hogs' "$KIT"/types/*.md
  [ "$status" -eq 1 ]
  run grep -n 'admin users' "$DOC"
  [ "$status" -eq 1 ]
}
