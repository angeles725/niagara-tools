#!/usr/bin/env bats
# RED-FIRST pins for lint-delays.sh (campaign 8, from a PRODUCTION bug the kit did not catch).
# ModuleA BDefrostController.armTrigger() schedules Clock.schedule(this, BRelTime.make(d), …) where
# d = Math.max(delayMs, 0L) — floored at 0L, not 1L. When the interval is overdue delayMs=0 -> d=0 ->
# EngineManager throws IllegalArgumentException "time <= 0", logError swallows it, the defrost interval
# dies silently (5x on the client A station since 2026-09-02). lint-timers can't see it (it checks
# cancel-in-stopped + discarded tickets only).
#
# SURFACE (provisional): lint-delays.sh <src-dir>
#   FAIL when a Clock.schedule*( delay argument is a variable/expression with NO visible >0 floor.
#   PASS: Math.max(x, 1L) (or any literal >= 1), a positive literal, BRelTime.makeSeconds(<literal>).
#   FAIL: Math.max(x, 0L) (floor is 0, not >0) and a literal BRelTime.make(0).
#   exit 1 on any FAIL, 0 clean. Row: FAIL|PASS  delay  <file>: <detail>.
#
# Red-first pins: lint-delays.sh landed after these pins were written (each failed while the tool was absent).
#
# NAMED MUTATION (post-green): accept Math.max(x, 0L) as a valid floor (>=0 instead of >0) -> LD1 and
# LD3 stop failing — the exact real-bug shape would pass, which is the whole point of the check.

load lib/client-root   # C11 T2: one blessed client read root; env override wins [ev: design.md D3b]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LD="$KIT/toolbelt/lint-delays.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-delays"
  ONE="$BATS_TEST_TMPDIR/one"; mkdir -p "$ONE"
}
only() { rm -f "$ONE"/*.java; cp "$FX/$1" "$ONE/"; }   # isolate one fixture

@test "LD1: Math.max(delayMs, 0L) floor -> FAIL, names the class (the real BDefrostController shape)" {
  only Overdue.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"Overdue"* ]]
}
@test "LD2: Math.max(delayMs, 1L) floor -> no FAIL (a >0 floor is safe)" {
  only Floored.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}
@test "LD3: a literal BRelTime.make(0) -> FAIL" {
  only LiteralZero.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
}
@test "LD4: a positive literal BRelTime.makeSeconds(5) -> no FAIL" {
  only LiteralPos.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}
@test "LD5: real smoke — ModuleA-rt at main-ff1b659 is CLEAN (exit 0, no FAIL; defrost bug fixed post-C9)" {
  # C11 T2 retarget (D3d): on 4f5f1c7 this asserted exit 1 + FAIL BDefrostController (the defrost
  # time<=0 bug). On main-ff1b659 (ff1b659) the bug is fixed: exit 0, no FAIL rows, BDefrostController absent.
  # The delay-floor rule is pinned by synthetic fixtures LD1 (:28), LD3 (:40), LD6 (:64) and LD11-misguard (:117)
  # which must stay green in the same run; LD5 is a tree-state smoke that asserts the tree's current correct verdict.
  # [ev: design.md D3d; spec R-T2.6; R-T2.7]
  CRP="$C9_CLIENT_ROOT/$CLIENT_DIR_A/src"   # via client-root.bash [ev: design.md D3c site 9]
  [ -d "$CRP" ] || skip "ModuleA-rt src not on this machine (set C9_CLIENT_ROOT)"
  run "$LD" "$CRP"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}

# B801 [CERT]: Niagara rejects delay/period <= 0 (strictly positive) in Clock.schedule AND
# schedulePeriodically; the throw is runtime, so the lint must flag statically. Rows FAIL|WARN
# <file>:<line> <reason>; exit 1 any FAIL / 0 otherwise / 3 usage. [ev: corpus B801]

@test "LD6: schedulePeriodically period with no >0 floor (Math.max(p,0L)) -> FAIL" {
  only Periodic.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
}
@test "LD7: a slot getter delay whose property BFacets.MIN is 0 -> FAIL (the real interval case)" {
  only SlotGetterMinZero.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
}
@test "LD8: a slot getter delay whose property BFacets.MIN >= 1 -> WARN, not FAIL (floor is in facets)" {
  only SlotGetterMinPos.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]] && [[ "$output" != *"FAIL"* ]]
}
@test "LD9: no src-dir argument -> exit 3 (usage)" {
  run "$LD"
  [ "$status" -eq 3 ]
}
@test "LD10: fixed-tree PASS — c66e412 ModuleA-rt/src has no BDefrostController FAILs (SKIP if C8_CRP_FIXED not set)" {
  [ -n "${C8_CRP_FIXED:-}" ] || skip "C8_CRP_FIXED not set (set to fixed-tree ModuleA-rt/src dir to run)"
  [ -d "$C8_CRP_FIXED" ] || skip "C8_CRP_FIXED path not found: $C8_CRP_FIXED"
  run "$LD" "$C8_CRP_FIXED"
  # BDefrostController must have zero FAIL rows (D2b helper resolution)
  [[ "$output" != *"BDefrostController"* ]]
}

# ---------------------------------------------------------------------------
# LD11 (campaign 8, design D2c) — GUARD RECOGNITION. On the FIXED client tree c66e412 the first
# lint-delays cut emitted 4 false positives: BEvaporatorUnit schedules that ARE protected by a
# same-method positivity guard on the same delay expression. A schedule guarded by `> 0L`,
# `.getMillis() > 0L`, `>= 1`, or an `== 0L` check whose zero-branch does not reach the schedule
# must PASS "guarded at :N", NOT FAIL. The guard must be on the SAME expression as the delay —
# a guard on a different expression does not count (else a genuinely unfloored delay false-PASSes).
#
# Red-first history: lint-delays.sh was absent on the branch these were written on (whole-branch RED), as for
# LD1-LD9. When cherry-picked onto the impl branch pre-D2c, LD11 stays RED (the 4 guarded shapes
# FAIL) and drives the guard-recognition implementation.
#
# NAMED MUTATION (post-green): delete the `> 0L` guard from a Guarded site -> that schedule is no
# longer protected -> it FAILs zero-floor / facet-min-zero (proves guard recognition carries the bite).

@test "LD11: four same-expression-guarded schedules PASS (guarded at), no FAIL, exit 0" {
  only Guarded.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
  [[ "$output" == *"guarded"* ]]
}

@test "LD11-misguard: a positivity guard on a DIFFERENT expression does not count -> still FAIL facet-min-zero" {
  only MisGuarded.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"facet-min-zero"* ]]
}

# ---------------------------------------------------------------------------
# LD13-LD17 — parser gaps from a real build [ev: retro panccadia-restart-seq-comp-lockout-hours Δ1]:
# a `BRelTime.makeMinutes(N)` MIN facet was misread as "MIN present but unreadable" (false
# facet-min-zero FAIL — the author rewrote it as makeSeconds(60) to satisfy the parser), and a
# multi-line `Clock.schedule(` call had to be collapsed onto one line to be seen at all.

@test "LD13: a slot getter whose MIN facet is BRelTime.makeMinutes(1) -> WARN facet-floor, not FAIL" {
  only SlotGetterMinMinutes.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"facet-floor"* ]] && [[ "$output" != *"FAIL"* ]]
}
@test "LD14: positive makeMinutes/makeHours literal and constant delays -> no FAIL" {
  only LiteralHours.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}
@test "LD15: a literal BRelTime.makeMinutes(0) -> FAIL literal-zero" {
  only LiteralMinutesZero.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"literal-zero"* ]]
}
@test "LD16: a multi-line Clock.schedule( call with a positive literal delay -> no FAIL" {
  only MultiLinePos.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}
@test "LD17: a multi-line Clock.schedule( call with Math.max(x, 0L) -> FAIL zero-floor at the call line" {
  only MultiLineZeroFloor.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"zero-floor"* ]] && [[ "$output" == *"MultiLineZeroFloor.java:6"* ]]
}

# ---------------------------------------------------------------------------
# LD18-LD23 — polish-2026-10-02 P2a (#199 WU6a advisories).
#   LD18  facet_min unit: a make(500) MIN is 500 ms, not "500s". The verdict was already right (any
#         positive integer clears the >=1 floor in either unit) but the detail overstated the floor
#         1000x; the facet floor is now carried and printed in ms for every factory.
#   LD19  makeHours(0) MIN -> FAIL facet-min-zero; LD20 makeDays(0) MIN -> FAIL facet-min-zero.
#   LD21  makeHours(2) MIN -> WARN facet-floor naming 7200000 ms.
#   LD22  a Clock.schedule( call still open after the 12-line window is reported as such, not as a
#         blank "cannot verify floor:" row.
#   LD23  a "//" inside a string literal is not a comment: the guard after it on the same line counts.
# NAMED MUTATIONS (observed): LD21 (facet_min back to seconds for make<Unit>) -> LD21 flips (LD18
#   pins the ms label of make(N), RED before the change);
#   LD22 (drop the unclosed-call report) -> LD22 flips; LD23 (back to the naive // strip) ->
#   LD23 flips.
# ---------------------------------------------------------------------------
@test "LD18: a make(500) MIN facet is reported as 500 ms, not 500 s (WARN facet-floor)" {
  only SlotGetterMinMs.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"facet-floor  slot interval facet MIN=500ms"* ]]
}
@test "LD19: a makeHours(0) MIN facet -> FAIL facet-min-zero" {
  only SlotGetterMinHoursZero.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"facet-min-zero  slot interval"* ]]
}
@test "LD20: a makeDays(0) MIN facet -> FAIL facet-min-zero" {
  only SlotGetterMinDaysZero.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"facet-min-zero  slot interval"* ]]
}
@test "LD21: a makeHours(2) MIN facet -> WARN facet-floor MIN=7200000ms" {
  only SlotGetterMinHoursPos.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"facet-floor  slot interval facet MIN=7200000ms"* ]]
}
@test "LD22: a Clock.schedule( call not closed within 12 lines -> FAIL naming the window, not a blank reason" {
  only MultiLineTooLong.java
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [[ "$output" == *"MultiLineTooLong.java:6  unclosed-call"*"12 lines"* ]]
}
@test "LD23: a // inside a string literal is not a comment -> the guard after it counts (no FAIL)" {
  only StringSlashGuard.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
}

# polish-2026-10-02 P2b (P2a review advisory R3-strip-apostrophe-in-block-comment): an apostrophe inside
# an inline /* */ block comment does not open a char literal, so the trailing // comment is still
# stripped and its text is not read as a guard. Named mutation LD24 (no block-comment skip in
# strip_comment) -> LD24 flips.
@test "LD24: an apostrophe in /* don't */ does not keep the trailing // comment as a guard -> WARN unfloored" {
  only BlockCommentApostrophe.java
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  lint-delays     $ONE/BlockCommentApostrophe.java:7  unfloored"* ]]
}

@test "LD25: an unfloored re-binding in a second method WARNs, never borrowing the first method's floor" {
  # Mutation: LD25 -- walking 50 lines back past the method start lets second() borrow first()'s Math.max(p, 1L)
  # Go golden: go/internal/lint/rules/delays/testdata/truth-binding-scope-1.txt
  printf '%s\n' 'package com.x;' 'public class BT extends BComponent {' '  void first(long p) {' '    long ms = Math.max(p, 1L);' \
    '    Clock.schedule(this, BRelTime.make(ms), a, null);' '  }' '  void second(long p) {' '    long ms = p;' \
    '    Clock.schedule(this, BRelTime.make(ms), a, null);' '  }' '}' > "$ONE/BT.java"
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-delays     $ONE/BT.java:9  unfloored  cannot verify floor of variable: ms" ]
}

@test "LD26: a positivity guard in another method does not guard the call" {
  # Mutation: LD26 -- walking 80 lines back past the method start lets first()'s ms == 0 guard second()'s call
  # Go golden: go/internal/lint/rules/delays/testdata/truth-guard-scope-1.txt
  printf '%s\n' 'package com.x;' 'public class BG extends BComponent {' '  void first(long ms) {' '    if (ms == 0) return;' \
    '    Clock.schedule(this, BRelTime.make(ms), a, null);' '  }' '  void second(long ms) {' \
    '    Clock.schedule(this, BRelTime.make(ms), a, null);' '  }' '}' > "$ONE/BG.java"
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS  lint-delays     $ONE/BG.java:5  guarded at :4"* ]]
  [[ "$output" == *"WARN  lint-delays     $ONE/BG.java:8  unfloored  cannot verify floor of variable: ms"* ]]
}

@test "LD27: a brace in a helper's string does not stretch its body over the next method's floor" {
  # Mutation: LD27 -- counting braces in raw text lets open() borrow later()'s Math.max(y, 1L) and pass
  # Go golden: go/internal/lint/rules/delays/testdata/truth-helper-body-1.txt
  printf '%s\n' 'package com.x;' 'public class H extends BComponent {' '  static long open(long x) {' '    String s = "{";' \
    '    return x;' '  }' '  static long later(long y) {' '    return Math.max(y, 1L);' '  }' '  void go(long p) {' \
    '    Clock.schedule(this, BRelTime.make(open(p)), a, null);' '    Clock.schedule(this, BRelTime.make(later(p)), a, null);' \
    '  }' '}' > "$ONE/H.java"
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-delays     $ONE/H.java:11  zero-floor  helper open has no visible strictly-positive floor" ]
}

@test "LD28: Math.max(1L, delayMs), the floor in the FIRST argument, is a floor (no row, exit 0)" {
  # Mutation: LD28 -- reading the floor only in the second argument FAILs this call zero-floor
  # Go golden: go/internal/lint/rules/delays/testdata/truth-max-floor-first-arg-1.txt
  printf '%s\n' 'package com.x;' 'public class F extends BComponent {' '  private Clock.Ticket t;' '  void arm(long delayMs) {' \
    '    t = Clock.schedule(this, BRelTime.make(Math.max(1L, delayMs)), a, null);' '  }' '}' > "$ONE/F.java"
  run "$LD" "$ONE"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "LD29: Math.max(0L, delayMs) and Math.max(delayMs, 0L) both FAIL zero-floor, whichever argument holds the 0" {
  # Mutation: LD29 -- accepting any literal first argument as a floor passes Math.max(0L, delayMs)
  printf '%s\n' 'package com.x;' 'public class Z extends BComponent {' '  private Clock.Ticket t, u;' '  void arm(long delayMs) {' \
    '    t = Clock.schedule(this, BRelTime.make(Math.max(0L, delayMs)), a, null);' \
    '    u = Clock.schedule(this, BRelTime.make(Math.max(delayMs, 0L)), a, null);' '  }' '}' > "$ONE/Z.java"
  run "$LD" "$ONE"
  [ "$status" -eq 1 ]
  [ "${lines[0]}" = "FAIL  lint-delays     $ONE/Z.java:5  zero-floor  Math.max floor=0 (<=0) — use Math.max(x,1L)" ]
  [ "${lines[1]}" = "FAIL  lint-delays     $ONE/Z.java:6  zero-floor  Math.max floor=0 (<=0) — use Math.max(x,1L)" ]
}

@test "LD-locked: an unreadable sub-directory is an env error (exit 3), never a clean pass" {
  # Mutation: LD-locked -- a raw find walk skips the locked directory and passes clean.
  printf "class A {}\n" > "$ONE/A.java"
  mkdir -p "$ONE/locked"
  chmod 000 "$ONE/locked"
  if [ -r "$ONE/locked" ]; then chmod 755 "$ONE/locked"; skip "running as root"; fi
  run "$LD" "$ONE"
  chmod 755 "$ONE/locked"
  [ "$status" -eq 3 ]
  [[ "$output" == *"lint-delays: cannot list every file under $ONE: "* ]]
}

@test "LD-empty: a root with no *.java is an env error with the K20 row (exit 3), never a clean pass" {
  # Mutation: LD-empty -- dropping Spec.EmptyError's K20 text prints the engine default row instead.
  printf "x\n" > "$ONE/README.txt"
  run "$LD" "$ONE"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-delays  $ONE  no files to scan (K20: wrong path or empty scaffold)" ]
}
