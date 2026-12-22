#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/lint-changed-hot-write.sh
# A hot changed() (N>=6 `p ==` branches -> execute()) with no rate guard that writes a
# non-transient slot is the RUN8 callback-flood shape. [ev: retro live-diagnosis-hardening-deltas Δ1]

setup() {
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  CHW="$KIT/toolbelt/lint-changed-hot-write.sh"
  mkdir -p "$TMPDIR_T/Mod/src/com/x"
}
teardown() { rm -rf "$TMPDIR_T"; }

@test "CHW-usage: no arg exits 3" { run "$CHW"; [ "$status" -eq 3 ]; }

@test "CHW-nondir: a non-directory arg exits 3" { run "$CHW" "$TMPDIR_T/nope"; [ "$status" -eq 3 ]; }

_write_hot() {
  # 7 branches, execute(), no rate guard, one non-transient property + setter.
  printf 'class A {\n' > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) {\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '    if (p == a || p == b || p == c || p == d || p == e || p == f || p == g)\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '      execute();\n  }\n  void execute() {\n    setXHours(getXHours() + 1.0);\n  }\n}\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
}

@test "CHW1: hot changed() (7 branches) -> execute(), no rate guard, non-transient write -> WARN" {
  _write_hot
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-changed-hot-write"* ]]
  [[ "$output" == *"xHours"* ]]
}

@test "CHW1-equals: a branch written p.equals(a) or a.equals(p) counts like p == a; another name does not (#1800)" {
  _write_hot
  local f="$TMPDIR_T/Mod/src/com/x/A.java"
  sed -i 's/p == a || p == b || p == c || p == d/p.equals(a) || b.equals(p) || p .equals(c) || d == p/' "$f"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"changed(p) has 7 branches on 'p' guarding execute()"* ]]
  sed -i 's/p\.equals(a) || b\.equals(p)/xp.equals(a) || b.equals(px)/' "$f"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CHW1-strict: --strict promotes the WARN to exit 1" {
  _write_hot
  run "$CHW" --strict "$TMPDIR_T/Mod"
  [ "$status" -eq 1 ]
}

@test "CHW2: fewer than 6 'p ==' branches is clean (no WARN)" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) {\n    if (p == a || p == b) execute();\n  }\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() { setXHours(getXHours() + 1.0); }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
  # Named mutation: drop the branch-count threshold (N>=6) -> CHW2 false-WARNs on this fixture.
}

@test "CHW3: a Clock.millis() rate guard in changed() suppresses the WARN" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.SUMMARY | Flags.READONLY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) {\n    if (Clock.millis() - lastRun < 200) return;\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '    if (p == a || p == b || p == c || p == d || p == e || p == f || p == g) execute();\n  }\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() { setXHours(getXHours() + 1.0); }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "CHW4: a TRANSIENT-only property (no persisted write) is clean" {
  printf 'class A {\n  public static final Property xHours = newProperty(Flags.TRANSIENT | Flags.SUMMARY, 0d, null);\n' \
    > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  public void changed(Property p, Context cx) {\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '    if (p == a || p == b || p == c || p == d || p == e || p == f || p == g) execute();\n  }\n' \
    >> "$TMPDIR_T/Mod/src/com/x/A.java"
  printf '  void execute() { setXHours(getXHours() + 1.0); }\n}\n' >> "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "CHW5: no changed(Property...) override at all is clean" {
  printf 'class A {\n  void execute() { setXHours(getXHours() + 1.0); }\n}\n' > "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "CHW6: a commented-out changed() is not the callback, and a setter in a string is not a write" {
  # Mutation: CHW6 -- reading comments as code takes /* changed(Property q ...) */ as the callback and misses the real one
  # Go golden: go/internal/lint/rules/changedhotwrite/testdata/truth-code-view-1.txt
  { printf 'class T {\n  static final Property xHours = newProperty(0, 0.0, null);\n'
    printf '  /* public void changed(Property q, Context cx) { */\n  public void changed(Property p, Context cx) {\n'
    for c in a b c d e f g; do printf '    if (p == %s) execute();\n' "$c"; done
    printf '  }\n  void execute() { setXHours(getXHours() + 1.0); }\n}\n'; } > "$TMPDIR_T/Mod/src/com/x/T.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-changed-hot-write  $TMPDIR_T/Mod/src/com/x/T.java:4  changed(p) has 7 branches on 'p'"* ]]
}

@test "CHW7: if (execute()) before the declaration does not hide execute()'s write" {
  # Mutation: CHW7 -- taking the first execute() not followed by ";" as the declaration reads if (execute()) instead of the body
  # Go golden: go/internal/lint/rules/changedhotwrite/testdata/truth-method-bodies-1.txt
  { printf 'class W {\n  static final Property xHours = newProperty(0, 0.0, null);\n  public void changed(Property p, Context cx) {\n'
    for c in a b c d e f g; do printf '    if (p == %s) execute();\n' "$c"; done
    printf '  }\n  boolean ok() { if (execute()) return true; return false; }\n  void execute() { setXHours(getXHours() + 1.0); }\n}\n'; } > "$TMPDIR_T/Mod/src/com/x/W.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-changed-hot-write  $TMPDIR_T/Mod/src/com/x/W.java:3  changed(p) has 7"* ]]
}

@test "CHW8: two declarations on one line are read with their own flags" {
  # Mutation: CHW8 -- reading one declaration per line, flags after the last newProperty(, misses bHours and misreads its flags
  # Go golden: go/internal/lint/rules/changedhotwrite/testdata/truth-property-flags-1.txt
  { printf 'class Y {\n  Property bHours = newProperty(Flags.TRANSIENT, 0.0, null); Property cHours = newProperty(0, 1, null);\n'
    printf '  public void changed(Property p, Context cx) {\n'
    for c in a b c d e f g; do printf '    if (p == %s) execute();\n' "$c"; done
    printf '  }\n  void execute() { setCHours(getCHours() + 1); }\n}\n'; } > "$TMPDIR_T/Mod/src/com/x/Y.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"writes non-transient slot 'cHours'"* ]]
}

@test "CHW9: a hot changed() whose only persisted write mirrors an edge-flipped field is not reported" {
  # Mutation: CHW9 -- ignoring Baja's equal-value skip counts setXLocked(m.locked[0]) as a per-cycle persisted write
  # Go golden: go/internal/lint/rules/changedhotwrite/testdata/truth-equal-value-skip-1.txt
  printf '%s\n' 'class M {' '  boolean[] locked;' '  void step() { if (trip) locked[0] = true; }' '}' > "$TMPDIR_T/Mod/src/com/x/M.java"
  { printf 'class Edge {\n  static final Property xLocked = newProperty(0, false, null);\n  public void changed(Property p, Context cx) {\n'
    for c in a b c d e f g; do printf '    if (p == %s) execute();\n' "$c"; done
    printf '  }\n  void execute() { setXLocked(m.locked[0]); }\n}\n'; } > "$TMPDIR_T/Mod/src/com/x/Edge.java"
  run "$CHW" --strict "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CHW-awkfail: an unreadable source file is an env error (exit 3, named on stderr), never a clean pass" {
  # Mutation: CHW-awkfail -- ignoring the awk exit status reports the unreadable file as clean (exit 0).
  mkdir -p "$(dirname "$TMPDIR_T/Mod/src/com/x/U.java")"
  printf 'x\n' > "$TMPDIR_T/Mod/src/com/x/U.java"
  chmod 000 "$TMPDIR_T/Mod/src/com/x/U.java"
  if [ -r "$TMPDIR_T/Mod/src/com/x/U.java" ]; then chmod 644 "$TMPDIR_T/Mod/src/com/x/U.java"; skip "running as root: chmod 000 does not block reads"; fi
  run "$CHW" "$TMPDIR_T/Mod"
  chmod 644 "$TMPDIR_T/Mod/src/com/x/U.java"
  [ "$status" -eq 3 ]
  [[ "$output" == *"Mod/src/com/x/U.java"* ]]
}

@test "CHW-finderr: an unreadable sub-directory is an env error (exit 3, named on stderr), never a clean pass" {
  # Mutation: CHW-finderr -- ignoring the find exit status skips the unreadable directory's files and exits 0.
  # [ev: issue #226 R3-find-error-still-fail-open]
  mkdir -p "$TMPDIR_T/Mod/src/com/x/locked"
  printf 'class A {}\n' > "$TMPDIR_T/Mod/src/com/x/A.java"
  printf 'class B {}\n' > "$TMPDIR_T/Mod/src/com/x/locked/B.java"
  chmod 000 "$TMPDIR_T/Mod/src/com/x/locked"
  if [ -r "$TMPDIR_T/Mod/src/com/x/locked" ]; then chmod 755 "$TMPDIR_T/Mod/src/com/x/locked"; skip "running as root: chmod 000 does not block reads"; fi
  run "$CHW" "$TMPDIR_T/Mod"
  chmod 755 "$TMPDIR_T/Mod/src/com/x/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"Mod/src/com/x/locked"* ]]
}

@test "CHW-reset: resetXHours() is not the setter setXHours( -- no WARN on a reset-only write (#151)" {
  # Mutation: CHW-reset -- a bare substring `setXHours(` also matches inside `resetXHours(` and false-WARNs.
  _write_hot
  sed -i 's/    setXHours(getXHours() + 1.0);/    resetXHours();/' "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" != *"WARN"* ]]
}

@test "CHW-qualified: a qualified this.setXHours( still counts as the setter (#151)" {
  _write_hot
  sed -i 's/    setXHours(getXHours() + 1.0);/    this.setXHours(getXHours() + 1.0);/' "$TMPDIR_T/Mod/src/com/x/A.java"
  run "$CHW" "$TMPDIR_T/Mod"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
}
