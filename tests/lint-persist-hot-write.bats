#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/lint-persist-hot-write.sh
# A non-transient property setter called every cycle from changed()/execute() with no
# cadence guard is the PER8 persisted-accumulator shape. [ev: retro live-diagnosis-hardening-deltas Δ3]

setup() {
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  PHW="$KIT/toolbelt/lint-persist-hot-write.sh"
  mkdir -p "$TMPDIR_T/Mod/src/com/x"
}
teardown() { rm -rf "$TMPDIR_T"; }

@test "PHW-usage: no arg exits 3" { run "$PHW"; [ "$status" -eq 3 ]; }

@test "PHW-nondir: a non-directory arg exits 3" { run "$PHW" "$TMPDIR_T/nope"; [ "$status" -eq 3 ]; }

@test "PHW1: non-transient setter called every cycle from changed()->execute(), no guard -> WARN" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) { execute(); }\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() {\n    setXHours(getXHours() + 1.0);\n  }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-persist-hot-write"* ]]
  [[ "$output" == *"xHours"* ]]
}

@test "PHW1-strict: --strict promotes the WARN to exit 1" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) { execute(); }\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() {\n    setXHours(getXHours() + 1.0);\n  }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" --strict "$TMPDIR_T/Mod"
  [ "$status" -eq 1 ]
}

@test "PHW2: a Clock.millis() cadence guard within 5 lines above the setter suppresses the WARN" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) { execute(); }\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() {\n    if (Clock.millis() - lastCheckpoint < 60000) return;\n    setXHours(getXHours() + 1.0);\n  }\n}\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
  # Named mutation: drop the cadence-guard lookback -> PHW2 false-WARNs on this fixture.
}

@test "PHW3: a TRANSIENT property setter is clean (not the leak shape)" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.TRANSIENT | Flags.SUMMARY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) { execute(); }\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() {\n    setXHours(getXHours() + 1.0);\n  }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "PHW4: no changed(Property...) override at all is clean" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() { setXHours(getXHours() + 1.0); }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "PHW5: the setter DECLARATION line itself (not a call) is not mistaken for a hot write" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) { execute(); }\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() {\n    public void setXHours(double v) { setDouble(xHours, v, null); }\n  }\n}\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "PHW7: a write after an http:// string counts, and commented or quoted writes do not" {
  # Mutation: PHW7 -- cutting each line at its first "//" hides a setter written after a URL string
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-code-view-1.txt
  printf '%s\n' 'class T {' '  static final Property xHours = newProperty(0, 0.0, null);' '  public void changed(Property p, Context cx) {' \
    '    String u = "http://x"; setXHours(getXHours() + 1.0);' '    /* setXHours(2.0); */' '    log("setXHours(3.0)");' '  }' '}' > "$TMPDIR_T/Mod/src/com/x/T.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-persist-hot-write  $TMPDIR_T/Mod/src/com/x/T.java:4  setXHours(...) writes non-transient slot 'xHours' reached from changed(), no cadence guard (Clock.millis()/counter) within 5 lines -- integrate in memory, checkpoint on a periodic tick + in stopped(), seed once on start; flag a rebuildable slot Flags.NON_CRITICAL and a computed one Flags.TRANSIENT, never a setpoint (types/logic.md, the Non-Critical slot rule)" ]
}

@test "PHW8: a callee mentioned inside another call before its declaration keeps its own body" {
  # Mutation: PHW8 -- taking the first tick() not followed by ";" as the declaration reads pending(tick()) instead of tick()'s body
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-method-bodies-1.txt
  printf '%s\n' 'class V {' '  static final Property xHours = newProperty(0, 0.0, null);' '  public void changed(Property p, Context cx) { tick(); }' \
    '  boolean busy() { return pending(tick()); }' '  void tick() { setXHours(getXHours() + 1.0); }' '}' > "$TMPDIR_T/Mod/src/com/x/V.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-persist-hot-write  $TMPDIR_T/Mod/src/com/x/V.java:5  setXHours(...)"* ]]
}

@test "PHW9: resetXHours( is not the setter setXHours(, and setXHours (x) with a blank is" {
  # Mutation: PHW9 -- matching "setXHours(" as a substring FAILs resetXHours(1.0) as a write of xHours
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-setter-name-1.txt
  printf '%s\n' 'class X {' '  static final Property xHours = newProperty(0, 0.0, null);' '  public void changed(Property p, Context cx) {' \
    '    resetXHours(getXHours() + 1.0);' '  }' '}' > "$TMPDIR_T/Mod/src/com/x/X.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PHW10: TRANSIENT on the line after newProperty( still makes the slot transient" {
  # Mutation: PHW10 -- reading the flags on the declaration line only takes a wrapped Flags.TRANSIENT slot as persisted
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-property-flags-1.txt
  printf '%s\n' 'class Y {' '  public static final Property aHours = newProperty(' '      Flags.TRANSIENT, 0.0, null);' \
    '  public void changed(Property p, Context cx) {' '    setAHours(getAHours() + 1);' '  }' '}' > "$TMPDIR_T/Mod/src/com/x/Y.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PHW11: a simple-typed slot mirrored from an edge-flipped model field is not hot; an accumulator is" {
  # Mutation: PHW11 -- ignoring Baja's equal-value skip WARNs setXAutoLocked(ctl.autoLocked[0]) every cycle
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-equal-value-skip-1.txt
  printf '%s\n' 'class M {' '  double[] hours; boolean[] locked;' '  void step(double dtH) { hours[0] += dtH; if (trip) locked[0] = true; }' '}' \
    > "$TMPDIR_T/Mod/src/com/x/M.java"
  printf '%s\n' 'class A {' '  static final Property xHours = newProperty(0, 0d, null);' '  static final Property xLocked = newProperty(0, false, null);' \
    '  public void changed(Property p, Context cx) { execute(); }' '  void execute() {' '    setXHours(m.hours[0]);' '    setXLocked(m.locked[0]);' '  }' '}' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-persist-hot-write  $TMPDIR_T/Mod/src/com/x/A.java:6  setXHours(...) writes non-transient slot 'xHours' reached from changed() through execute(), no cadence guard (Clock.millis()/counter) within 5 lines -- integrate in memory, checkpoint on a periodic tick + in stopped(), seed once on start; flag a rebuildable slot Flags.NON_CRITICAL and a computed one Flags.TRANSIENT, never a setpoint (types/logic.md, the Non-Critical slot rule)" ]
}

@test "PHW12: a Clock.millis() read in the written value is not a cadence guard; one in a gating comparison is" {
  # Mutation: PHW12 -- counting any Clock.millis( within 5 lines suppresses setLastRunMs((double) Clock.millis())
  # Go golden: go/internal/lint/rules/persisthotwrite/testdata/truth-clock-guard-1.txt
  printf '%s\n' 'class C {' '  static final Property lastRunMs = newProperty(0, 0d, null);' '  static final Property idleHours = newProperty(0, 0d, null);' \
    '  public void changed(Property p, Context cx) { execute(); }' '  void execute() {' '    setLastRunMs((double) Clock.millis());' \
    '    if (Clock.millis() - lastIdle < 60000) return;' '    setIdleHours(getIdleHours() + dt);' '  }' '}' > "$TMPDIR_T/Mod/src/com/x/C.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-persist-hot-write  $TMPDIR_T/Mod/src/com/x/C.java:6  setLastRunMs(...) writes non-transient slot 'lastRunMs' reached from changed() through execute(), no cadence guard (Clock.millis()/counter) within 5 lines -- integrate in memory, checkpoint on a periodic tick + in stopped(), seed once on start; flag a rebuildable slot Flags.NON_CRITICAL and a computed one Flags.TRANSIENT, never a setpoint (types/logic.md, the Non-Critical slot rule)" ]
}

@test "PHW-awkfail: an unreadable source file is an env error (exit 3, named on stderr), never a clean pass" {
  # Mutation: PHW-awkfail -- ignoring the awk exit status reports the unreadable file as clean (exit 0).
  mkdir -p "$(dirname "$TMPDIR_T/Mod/src/com/x/U.java")"
  printf 'x\n' > "$TMPDIR_T/Mod/src/com/x/U.java"
  chmod 000 "$TMPDIR_T/Mod/src/com/x/U.java"
  if [ -r "$TMPDIR_T/Mod/src/com/x/U.java" ]; then chmod 644 "$TMPDIR_T/Mod/src/com/x/U.java"; skip "running as root: chmod 000 does not block reads"; fi
  run "$PHW" "$TMPDIR_T/Mod"
  chmod 644 "$TMPDIR_T/Mod/src/com/x/U.java"
  [ "$status" -eq 3 ]
  [[ "$output" == *"Mod/src/com/x/U.java"* ]]
}

@test "PHW-finderr: an unreadable sub-directory is an env error (exit 3, named on stderr), never a clean pass" {
  # Mutation: PHW-finderr -- ignoring the find exit status skips the unreadable directory's files and exits 0.
  # [ev: issue #226 R3-find-error-still-fail-open]
  mkdir -p "$TMPDIR_T/Mod/src/com/x/locked"
  printf 'class A {}\n' > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf 'class B {}\n' > "$TMPDIR_T/Mod/src/com/x/locked/B.java"
  chmod 000 "$TMPDIR_T/Mod/src/com/x/locked"
  if [ -r "$TMPDIR_T/Mod/src/com/x/locked" ]; then chmod 755 "$TMPDIR_T/Mod/src/com/x/locked"; skip "running as root: chmod 000 does not block reads"; fi
  run "$PHW" "$TMPDIR_T/Mod"
  chmod 755 "$TMPDIR_T/Mod/src/com/x/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"Mod/src/com/x/locked"* ]]
}

@test "PHW6: every zero-arg callee of changed() is scanned, not only the last one" {
  # Mutation: PHW6 -- keeping only the last callee drops the hot write in the first one (no WARN).
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) {\n    accumulate();\n    repaint();\n  }\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void accumulate() {\n    setXHours(getXHours() + 1.0);\n  }\n  void repaint() {\n    int a = 1;\n  }\n}\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$PHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"A.java:8"* ]]
  [[ "$output" == *"xHours"* ]]
}

@test "PHW13: a persisted slot written from a timer callback under a minute WARNs; Non-Critical, transient, a minute or more, a named interval and a waiver are clean (#1323)" {
  # Mutation: PHW13 -- dropping the timer row passes a persisted counter rewritten from a 5-second callback
  mkdir -p "$TMPDIR_T/Mod/src/com/x"
  f="$TMPDIR_T/Mod/src/com/x/A.java"
  printf 'class A {\n  public static final Property xHours = newProperty(0, 0d, null);\n  public static final Action tick = newAction(0, null);\n  void started() {\n    Clock.schedulePeriodically(this, BRelTime.makeSeconds(5), tick, null);\n  }\n  public void doTick() {\n    setXHours(getXHours() + 1.0);\n  }\n}\n' > "$f"
  run "$PHW" "$TMPDIR_T/Mod/src"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-persist-hot-write  $f:8  setXHours(...) writes persisted slot 'xHours' (neither Flags.NON_CRITICAL nor Flags.TRANSIENT) in doTick(), a timer callback scheduled every 5 s by Clock.schedulePeriodically: "* ]]
  run "$PHW" --strict "$TMPDIR_T/Mod/src"
  [ "$status" -eq 1 ]
  sed -i 's/newProperty(0, 0d, null)/newProperty(Flags.NON_CRITICAL, 0d, null)/' "$f"
  run "$PHW" --strict "$TMPDIR_T/Mod/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  sed -i 's/newProperty(Flags.NON_CRITICAL, 0d, null)/newProperty(0, 0d, null)/; s/makeSeconds(5)/makeMinutes(1)/' "$f"
  run "$PHW" --strict "$TMPDIR_T/Mod/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
