#!/usr/bin/env bats
# lint-schedule-write.bats — a time range built with no effectiveValue, and a special event written with no station save,
# WARN (issue #1554). The rule's golden cases live in go/internal/lint/rules/schedulewrite; the sources here are written
# into the test's own temp directory.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-schedule-write.sh"
  SRC="$BATS_TEST_TMPDIR/src"
  mkdir -p "$SRC"
}

@test "SW-tool: the wrapper exists and is executable (a missing tool fails, never skips)" {
  [ -x "$L" ]
}

@test "SW-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-schedule-write.sh [--strict] <src-root>" ]
}

@test "SW-fixture: the MinimalPan -rt sources and the templates are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$KIT/templates"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SW1: a two-argument BTimeSchedule WARNs (exit 0; exit 1 under --strict); a three-argument one is clean" {
  # Mutation: SW1 -- counting a three-argument BTimeSchedule as valueless WARNs a range that carries its value
  printf 'class A {\n  void go() {\n    Object a = new BTimeSchedule(s, f);\n    Object b = new BTimeSchedule(s, f, v);\n  }\n}\n' > "$SRC/A.java"
  run "$L" "$SRC"
  [ "$status" -eq 0 ]
  [ "$(grep -c '^WARN  lint-schedule-write' <<<"$output")" -eq 1 ]
  [[ "$output" == "WARN  lint-schedule-write  $SRC/A.java:3  new BTimeSchedule(start, finish) has no effectiveValue"* ]]
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
}

@test "SW2: a range whose file sets effectiveValue, a trigger schedule's time and a string value are clean" {
  # Mutation: SW2 -- not reading effectiveValue or BTriggerSchedule in the file WARNs a valued range and a trigger time
  printf 'class A {\n  void go() { t = new BTimeSchedule(s, f); t.setEffectiveValue(v); }\n}\n' > "$SRC/A.java"
  printf 'class B {\n  void go(BTriggerSchedule x) { x.add(new BTimeSchedule(s, f)); }\n}\n' > "$SRC/B.java"
  printf 'class C {\n  void go() { t = new BTimeSchedule(s, f); t.add("effectiveValue", v); }\n}\n' > "$SRC/C.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SW3: a special event WARNs unless the file saves the station; a -ux part is left to lint-dashboard-write-save" {
  # Mutation: SW3 -- not reading a save call WARNs a special event of a file that saves the station
  printf 'class A {\n  void go(BWeeklySchedule w, BDailySchedule e) {\n    w.addSpecialEvent("a", e);\n    w.getSpecialEvents().remove("b");\n  }\n}\n' > "$SRC/A.java"
  printf 'class B {\n  void go(BWeeklySchedule w, BDailySchedule e, BStation s) {\n    w.addSpecialEvent("a", e);\n    s.saveAsync(null);\n  }\n}\n' > "$SRC/B.java"
  mkdir -p "$SRC/M-ux/src"
  printf 'class U { void go(BWeeklySchedule w, BDailySchedule e) { w.addSpecialEvent("a", e); } }\n' > "$SRC/M-ux/src/U.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
  [ "$(grep -c '^WARN  lint-schedule-write' <<<"$output")" -eq 2 ]
  [[ "$output" == *"A.java:3  addSpecialEvent() changes the live schedule and nothing in this file saves the station"* ]]
  [[ "$output" == *"A.java:4  getSpecialEvents().remove() changes the live schedule"* ]]
  [[ "$output" != *"B.java"* ]]
  [[ "$output" != *"U.java"* ]]
}

@test "SW4: a method named addSpecialEvent is a declaration, not a call" {
  # Mutation: SW4 -- reading a method declaration named addSpecialEvent as a call WARNs the declaration
  printf 'class A {\n  void addSpecialEvent(String n, BDailySchedule e) { }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SW5: a marker with a reason waives the row; a marker with no reason does not" {
  # Mutation: SW5 -- accepting a marker with no reason silences the row
  printf 'class A {\n  void go(BWeeklySchedule w, BDailySchedule e) {\n    // schedule-write-ok: the caller saves the station\n    w.addSpecialEvent("a", e);\n  }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  printf 'class A {\n  void go(BWeeklySchedule w, BDailySchedule e) {\n    // schedule-write-ok:\n    w.addSpecialEvent("a", e);\n  }\n}\n' > "$SRC/A.java"
  run "$L" --strict "$SRC"
  [ "$status" -eq 1 ]
  [[ "$output" == "WARN  lint-schedule-write  $SRC/A.java:4  addSpecialEvent()"* ]]
}

@test "SW-K20: a root with no *.java is the ERROR row, exit 3" {
  run "$L" "$SRC"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-schedule-write  $SRC  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
