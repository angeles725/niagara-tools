#!/usr/bin/env bats
# scaffold-module (logic): the periodic component measures its own tick and shows it in three READONLY | TRANSIENT
# slots (lastCycleMs, maxCycleMs, cycleCount), the pure max helper behind them, and the doc rows that make a module's
# own cost visible: the BUILD-LOOP health-delta step, the feature-document table, the skill UNCHECKED row, and the
# observability pointer. Issue #1206. Shared setup (SC, KIT, OUT): tests/lib/scaffold-setup.bash.
# [ev: issue #1206] [ev: corpus B1474 §1474.7]

load lib/scaffold-setup

cycle_scaffold() {
  run "$SC" ColdBox "$OUT" --vendor Acme
  [ "$status" -eq 0 ]
  RT="$OUT/ColdBox/ColdBox/ColdBox-rt"
  SRC="$RT/src/com/acme/ColdBox/BColdBox.java"
}

@test "CYC1: the logic scaffold declares lastCycleMs, maxCycleMs and cycleCount, each flagged READONLY and TRANSIENT" {
  # Mutation: CYC1 -- dropping Flags.TRANSIENT from one slot saves the counter in config.bog on every station save;
  # dropping READONLY lets an operator overwrite it.
  cycle_scaffold
  for slot in lastCycleMs maxCycleMs cycleCount; do
    block="$(awk -v s="name = \"$slot\"" 'index($0, s) { f = 1 } f { print } f && /^\)/ { exit }' "$SRC")"
    [ -n "$block" ] || { echo "no @NiagaraProperty $slot"; false; }
    [[ "$block" == *'type = "long"'* ]] || { echo "$slot is not a long"; false; }
    [[ "$block" == *'Flags.READONLY'* ]] || { echo "$slot lacks READONLY"; false; }
    [[ "$block" == *'Flags.TRANSIENT'* ]] || { echo "$slot lacks TRANSIENT"; false; }
  done
  # the two existing slots are untouched
  grep -q 'name = "setpoint"' "$SRC"
  grep -q 'name = "interval"' "$SRC"
}

@test "CYC2: the tick times itself and records through the pure maxCycle helper" {
  # Mutation: CYC2 -- a doTickExpired that never calls recordCycle leaves the slots at 0 forever.
  cycle_scaffold
  body="$(awk '/public void doTickExpired\(\)/,/^  }/' "$SRC")"
  [[ "$body" == *'System.nanoTime()'* ]]
  [[ "$body" == *'recordCycle('* ]]
  rec="$(awk '/void recordCycle\(/,/^  }/' "$SRC")"
  [[ "$rec" == *'setLastCycleMs('* ]]
  [[ "$rec" == *'MinimalPanLogic.maxCycle('* || "$rec" == *'ColdBoxLogic.maxCycle('* ]]
  [[ "$rec" == *'setCycleCount('* ]]
}

@test "CYC3: the pure helper maxCycle and its test are emitted renamed with the logic class" {
  cycle_scaffold
  LOGIC="$RT/src/com/acme/ColdBox/model/ColdBoxLogic.java"
  grep -q 'public static long maxCycle(long previousMax, long cycleMs)' "$LOGIC"
  grep -q 'ColdBoxLogic.maxCycle(0L, 7L)' "$RT/srcTest/test/com/acme/ColdBox/model/ColdBoxLogicTest.java"
}

@test "CYC4: the slots are lexicon-named and the tick writes stay clear of both hot-write lints" {
  cycle_scaffold
  for slot in lastCycleMs maxCycleMs cycleCount; do
    grep -q "^$slot=" "$RT/module.lexicon" || { echo "lexicon lacks $slot"; false; }
  done
  run "$KIT/toolbelt/lint-persist-hot-write.sh" --strict "$RT/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  run "$KIT/toolbelt/lint-changed-hot-write.sh" --strict "$RT/src"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}

@test "CYC5: the module map names the slots in the control row" {
  cycle_scaffold
  grep -q 'cycle slots' "$OUT/ColdBox/ColdBox/MODULE-MAP.md"
}

@test "CYC6: BUILD-LOOP has the health-delta step with the readings, where each is read, and the stop rule" {
  # Mutation: CYC6 -- removing a reading or its source tool from the step text fails here.
  f="$KIT/BUILD-LOOP.md"
  step="$(awk '/^## 6\.d Health delta/{f=1;next} f && /^##/{exit} f' "$f")"
  [ -n "$step" ] || { echo "no ## 6.d Health delta"; false; }
  for w in 'engine scan average' 'engine scan peak' 'interscan peak' 'action-queue peak' 'heap low point' 'thread count' \
           'n4_station_health' 'engine=true' 'platform=true' 'n4_behavior_snapshot' 'n4_behavior_diff' \
           'spy:/util/gc' 'regression the author cannot explain' 'UNCHECKED' 'feature document'; do
    [[ "$step" == *"$w"* ]] || { echo "step lacks: $w"; false; }
  done
}

@test "CYC7: the feature-document template has the two-row health table (before, after)" {
  t="$KIT/templates/feature-doc/feature-doc.md"
  sec="$(awk '/^## Health delta/{f=1;next} f && /^## /{exit} f' "$t")"
  [ -n "$sec" ] || { echo "no ## Health delta"; false; }
  [[ "$sec" == *'| engine scan avg'* ]]
  [ "$(printf '%s\n' "$sec" | grep -c '^| before ')" -eq 1 ]
  [ "$(printf '%s\n' "$sec" | grep -c '^| after ')" -eq 1 ]
}

@test "CYC8: the skill table lists the health delta as UNCHECKED, in the wording of the other rows" {
  row="$(grep '^| Health delta' "$KIT/skill/SKILL.md")"
  [ -n "$row" ] || { echo "no Health delta row"; false; }
  [[ "$row" == *"\`BUILD-LOOP.md\` § 6.d"* ]]
  [[ "$row" == *'| UNCHECKED: '* ]]
}

@test "CYC9: types/observability.md points at the scaffold slots as the example of its own recommendation" {
  grep -q 'lastCycleMs' "$KIT/types/observability.md"
  grep -q 'scaffold' "$KIT/types/observability.md"
}
