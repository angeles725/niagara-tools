#!/usr/bin/env bats
# lint-platform-call.bats — a host call or a daemon session with no permission check before it, and a daemon connect in a
# callback, WARN (issue #1554). The rule's golden cases live in go/internal/lint/rules/platformcall; the sources here are
# written into the test's own temp directory.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-platform-call.sh"
  SRC="$BATS_TEST_TMPDIR/src"
  mkdir -p "$SRC"
}

@test "PC-tool: the wrapper exists and is executable (a missing tool fails, never skips)" {
  [ -x "$L" ]
}

@test "PC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-platform-call.sh [--strict] <src-root>" ]
}

@test "PC-fixture: the MinimalPan -rt sources and the templates are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$KIT/templates"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PC2: a restart in an action handler with no permission check WARNs (exit 0; exit 1 under --strict); a check before it is clean" {
  # Mutation: PC2 -- not reading the check before the call WARNs a guarded handler
  printf 'class A {\n  public void doGo(Context cx) {\n    BSystemPlatformService s = null;\n    s.restartStation();\n  }\n}\n' > "$SRC/A.java"
  run "$L" "$SRC"
  [ "$status" -eq 0 ]
  [ "$(grep -c '^WARN  lint-platform-call' <<<"$output")" -eq 1 ]
  [[ "$output" == "WARN  lint-platform-call  $SRC/A.java:4  restartStation() in doGo() acts on the host with no permission check"* ]]
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
  printf 'class A {\n  public void doGo(Context cx) {\n    BSystemPlatformService s = null;\n    cx.getUser().checkInvoke(this, go);\n    s.restartStation();\n  }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PC1, PC3: a file that names no platform type, and a method with no caller, are not judged" {
  # Mutation: PC1 -- judging a file that names no platform type WARNs a device's own reboot()
  printf 'class A {\n  public void doGo(Context cx) { device.reboot(); }\n}\n' > "$SRC/A.java"
  # Mutation: PC3 -- judging a method with no caller WARNs a timer or a lifecycle callback that restarts the station
  printf 'class B {\n  BSystemPlatformService s;\n  public void started() { s.restartStation(); }\n  void tick() { s.reboot(); }\n}\n' > "$SRC/B.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PC4: PlatformDaemon.make in started() WARNs; in a lambda it is the hand-off to a worker and is clean" {
  # Mutation: PC4 -- reading a lambda or anonymous class in a callback WARNs the hand-off to a worker
  printf 'import javax.baja.platform.PlatformDaemon;\nclass A {\n  public void started() throws Exception {\n    PlatformDaemon.make(h, 5011, u, p);\n  }\n}\n' > "$SRC/A.java"
  printf 'import javax.baja.platform.PlatformDaemon;\nclass B {\n  public void started() throws Exception {\n    pool.submit(() -> PlatformDaemon.make(h, 5011, u, p));\n  }\n}\n' > "$SRC/B.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
  [ "$(grep -c '^WARN  lint-platform-call' <<<"$output")" -eq 1 ]
  [[ "$output" == "WARN  lint-platform-call  $SRC/A.java:4  PlatformDaemon.make() in started() connects to the platform daemon"* ]]
}

@test "PC5: a marker with a reason waives the row; a marker with no reason does not" {
  # Mutation: PC5 -- accepting a marker with no reason silences the row
  printf 'class A {\n  public void doGo(Context cx) {\n    BSystemPlatformService s = null;\n    // platform-call-ok: only an admin sees this action\n    s.reboot();\n  }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  printf 'class A {\n  public void doGo(Context cx) {\n    BSystemPlatformService s = null;\n    // platform-call-ok:\n    s.reboot();\n  }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
  [[ "$output" == "WARN  lint-platform-call  $SRC/A.java:5  reboot() in doGo()"* ]]
}

@test "PC-K20: a root with no *.java is the ERROR row, exit 3" {
  run "$L" "$SRC"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-platform-call  $SRC  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
