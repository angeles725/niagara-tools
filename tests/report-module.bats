#!/usr/bin/env bats
# RED-FIRST pins for report-module.sh (campaign 7 PR8 stretch, issue #49, B798 baseline · companero).
# One aggregated read-only conformance report composing the campaign-6 toolbelt (verify-module --src,
# slot-coverage parse + dup-keys, lint-timers, --plano when a ux index.html exists) over every profile
# artifact under <module-root>. Invents no new check.
# Contract: openspec/changes/build-n4-module-campaign7/report-module-contract.md.
#
# SURFACE: report-module.sh <module-root> [--target-version 4.14]
#   rows: `<artifact>  PASS|FAIL|WARN|SKIP  <check>  <detail>`; severity: verify/lint/plano FAIL→FAIL,
#   dup-keys>0→FAIL, slot-coverage<100%→WARN; a `report-module: N artifacts · … -> CLEAN|ISSUES` summary.
#   exit 0 clean (zero FAIL) / 1 any FAIL / 3 env.
#
# Red-first pins: report-module.sh landed after these three pins were written (each failed while the tool was absent).
# The exact ModuleA-rt B798 report is LOCAL bless evidence, not a CI pin (per the lead) — I run it at
# apply time on the real tree.
#
# NAMED MUTATIONS (post-green):
#   - aggregation drops sub-tool FAILs -> RM2 exits 0 (the BLeak lint FAIL no longer surfaces).
#   - --plano always-run (not gated on index.html) -> RM3 sees a plano row on an rt-only tree.

load helpers/stub-toolbelt   # stub_toolbelt <dir> <member> <body> (polish P1c)

load helpers/symroot   # assert_symroot_same <dir> <cmd...> (issue #329)

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  RM="$KIT/toolbelt/report-module.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/report-module"
}

@test "RM1: a clean rt-only tree -> exit 0 with a CLEAN summary (no FAIL)" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"report-module:"* ]] && [[ "$output" == *"CLEAN"* ]]
}

@test "RM2: a discarded ticket surfaces the lint-timers FAIL row and exits 1" {
  run "$RM" --lint-only "$FX/leak"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"FAIL  discarded-ticket"* ]]
  [[ "$output" == *"WARN  timer-ticket"* ]]
  [[ "$output" == *"BLeak"* ]]
  # the relayed row keeps the line lint-timers points at: "discarded-ticket  BLeak.java:<n>  <msg>"
  [[ "$output" =~ discarded-ticket\ \ BLeak\.java:[0-9]+\ \ [A-Za-z] ]]
}

@test "RM3: no --plano row on an rt-only tree (the check is gated on a ux src/rc/index.html)" {
  run "$RM" --lint-only "$FX/clean"
  # Anchor on the tool actually running (exit 0 + summary) so a NEGATIVE-only assert can't pass
  # for the wrong reason (tool absent -> empty output -> trivially "no plano"). RED now, and the
  # --plano-always-run mutation makes a plano row appear -> this flips.
  [ "$status" -eq 0 ]
  [[ "$output" == *"report-module:"* ]]
  [[ "$output" != *"plano"* ]]
}

# ===========================================================================
# CAMPAIGN 8 PR8 — three new member integrations. RM1-3 (B798 jar-mode + --src) stay intact.
# Row grammar unchanged: `<artifact>  PASS|FAIL|WARN|SKIP  <check>  <detail>`.
#   lint-delays     FAIL/WARN passthrough (a delay with no >0 floor) — new per-artifact member.
#   triage-console  runs on --console-dir <dir>; a SKIP row when the flag is absent.
#   schema-risk     one explicit row `<artifact>  PASS|WARN|FAIL  schema-risk  verdict=<V>` using
#                   <artifact>/.deploy-baseline as before-dir and the current artifact as after-dir
#                   (design D9/D9a, design.md:209-211). Exit map: 0->PASS(SAFE), 1->WARN(LOSSY),
#                   2->FAIL(OUTAGE), 3/4->ERROR env row. Absent .deploy-baseline -> SKIP.
#
# RED today: report-module.sh integrates none of these -> each pin fails for the right reason
# (member absent; --console-dir is an unknown flag today -> usage exit 2). NAMED MUTATIONS
# (post-green): drop each aggregation -> its row vanishes and the exit flips.
#
# NOTE: --console-dir is the lead's given surface. schema-risk uses NO flag (design D9/D9a).
# QA FLAG for the impl: .deploy-baseline lives INSIDE the artifact, so schema-risk's recursive
# `find <after-dir> -name '*.java'` (and every member scanning the artifact) would also pick up the
# baseline's .java — the impl MUST exclude the .deploy-baseline dot-dir, else the after snapshot
# carries two 'level' slots. This fixture is built expecting that exclusion.

@test "RM4: a delay with no >0 floor surfaces the lint-delays FAIL row and exits 1 (isolated from lint-timers)" {
  # BDefrost cancels in stopped() -> timer-ticket PASSES, so only the lint-delays 'delay' check FAILs.
  run "$RM" --lint-only "$FX/delays"
  [ "$status" -eq 1 ]
  [[ "$output" == *"delay"* ]] && [[ "$output" == *"BDefrost"* ]]
}

@test "RM5a: without --console-dir, report-module emits a triage-console SKIP row (exit stays 0 on a clean tree)" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"SKIP"* ]] && [[ "$output" == *"triage-console"* ]]
}

@test "RM5b: with --console-dir, report-module runs triage-console and surfaces the own-frame trace" {
  run "$RM" --lint-only "$FX/clean" --console-dir "$FX/console-dir"
  [[ "$output" == *"triage-console"* ]]
  [[ "$output" == *"time <= 0"* ]] || [[ "$output" == *"BDefrost"* ]]
}

@test "RM6a: an artifact with no .deploy-baseline -> a schema-risk SKIP row (exit stays 0 on a clean tree)" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"SKIP"* ]] && [[ "$output" == *"schema-risk"* ]]
}

@test "RM6b: a .deploy-baseline retype (OUTAGE) maps to a FAIL schema-risk row (exit 1), NEVER ERROR" {
  # schema-outage/DemoPan-rt carries a .deploy-baseline where 'level' was a double; the current src
  # retypes it to baja:String -> schema-risk exit 2 (OUTAGE). No flag: the baseline is discovered.
  run "$RM" --lint-only "$FX/schema-outage"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"schema-risk"* ]]
  [[ "$output" == *"verdict=OUTAGE"* ]] || [[ "$output" == *"OUTAGE"* ]]
  [[ "$output" != *"ERROR"* ]]     # exit 2 (OUTAGE) is a finding, not an env fault
}

# ===========================================================================
# CAMPAIGN 10 — 9 new lints (2026-09-19). RM1-6 stay intact.
#   Per-artifact src scanners: lint-no-system-out (FAIL), lint-clock-zero-floor (WARN),
#     lint-null-context-write (WARN), lint-bql-string-concat (WARN), lint-arbitrary-ord (WARN).
#   Profile-conditional: lint-se-display (FAIL, -se only), lint-jasmine-ux (WARN, -ux only).
#   Module-root once-per-run: lint-agent-on-shape (FAIL), lint-uberjar-api-conflict (WARN);
#     lint-agent-on-include-sync (FAIL, RM9b, quality round 10).
# Fixtures: system-out, se-display, agent-on, bql-warn, ux-no-specs (see tests/fixtures/report-module/).
# Named mutations (post-green):
#   - drop System.out check → RM7 no longer exits 1.
#   - drop JFrame check → RM8 no longer exits 1.
#   - drop agent-on validation → RM9 no longer exits 1.
#   - drop BQL concat passthrough → RM10 loses WARN row.
#   - drop jasmine-ux passthrough → RM11 loses WARN row.

@test "RM7: System.out call surfaces lint-no-system-out FAIL row and exits 1" {
  # system-out/DemoPan-rt/src/com/x/BOut.java has System.out.println
  run "$RM" --lint-only "$FX/system-out"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"lint-no-system-out"* ]] && [[ "$output" == *"BOut.java"* ]]
}

@test "RM7b: an empty Slot-o-Matic region surfaces a lint-slotomatic-markers FAIL row and exits 1" {
  # Mutation: RM7b -- dropping step 5.7b loses the FAIL row and the report reads this module clean of it
  local t="$BATS_TEST_TMPDIR/rm7b"
  mkdir -p "$t/DemoPan-rt/src/com/x"
  printf '<types>\n</types>\n' > "$t/DemoPan-rt/module-include.xml"
  printf 'class BHmi\n{\n%s\n%s\n}\n' \
    '//region /*+ ------------ BEGIN BAJA AUTO GENERATED CODE ------------ +*/' \
    '//endregion /*+ ------------ END BAJA AUTO GENERATED CODE -------------- +*/' > "$t/DemoPan-rt/src/com/x/BHmi.java"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-rt  FAIL  lint-slotomatic-markers  BHmi.java:3  generated region holds 0 "* ]]
  printf 'class BHmi {}\n' > "$t/DemoPan-rt/src/com/x/BHmi.java"
  run "$RM" --lint-only "$t"
  [[ "$output" == *"DemoPan-rt  PASS  lint-slotomatic-markers  clean"* ]]
}

@test "RM7c: a hand-written TYPE beside a Slot-o-Matic region surfaces a type-outside-region FAIL row and exits 1" {
  # Mutation: RM7c -- dropping the type-outside-region sub-check reads this module clean
  local t="$BATS_TEST_TMPDIR/rm7c"
  mkdir -p "$t/DemoPan-wb/src/com/x"
  printf '<types>\n</types>\n' > "$t/DemoPan-wb/module-include.xml"
  # shellcheck disable=SC2016  # the literal Slot-o-Matic stamp text
  printf '@NiagaraType\nclass BView\n{\n%s\n%s\n%s\n%s\n  static final Type TYPE = null;\n}\n' \
    '//region /*+ ------------ BEGIN BAJA AUTO GENERATED CODE ------------ +*/' \
    '  /*@ $com.x.BView(1)1.0$ @*/' '  public static final Type TYPE = Sys.loadType(BView.class);' \
    '//endregion /*+ ------------ END BAJA AUTO GENERATED CODE -------------- +*/' > "$t/DemoPan-wb/src/com/x/BView.java"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-wb  FAIL  type-outside-region  BView.java:8  hand-written TYPE outside the generated region of BView: "* ]]
}

@test "RM7d: a srcTest/ type in the production module-include.xml surfaces a test-type-in-prod FAIL row and exits 1" {
  # Mutation: RM7d -- dropping the test-type-in-prod sub-check of lint-agent-on-include-sync reads this module clean
  local t="$BATS_TEST_TMPDIR/rm7d"
  mkdir -p "$t/ModuleA-rt/src/com/x" "$t/ModuleA-rt/srcTest/com/x/test"
  printf 'package com.x;\npublic class BPan {}\n' > "$t/ModuleA-rt/src/com/x/BPan.java"
  printf 'package com.x.test;\n@NiagaraType\npublic class BModuleATest extends BTestNg {}\n' > "$t/ModuleA-rt/srcTest/com/x/test/BModuleATest.java"
  printf '<types>\n<type name="Pan" class="com.x.BPan"/>\n<type name="ModuleATest" class="com.x.test.BModuleATest"/>\n</types>\n' > "$t/ModuleA-rt/module-include.xml"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  test-type-in-prod  "*"module-include.xml:3  com.x.test.BModuleATest: test type in the production module-include.xml (source "* ]]
}

@test "RM8: display class import in a -se artifact surfaces lint-se-display FAIL row and exits 1" {
  # se-display/DemoPan-se/src/com/x/BPanel.java imports javax.swing.JFrame
  run "$RM" --lint-only "$FX/se-display"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"lint-se-display"* ]] && [[ "$output" == *"BPanel.java"* ]]
}

@test "RM9: malformed agent-on type in module-include.xml surfaces lint-agent-on-shape FAIL row and exits 1" {
  # agent-on/DemoPan-rt/module-include.xml has <on type="FooService"/> — missing module: prefix
  run "$RM" --lint-only "$FX/agent-on"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]] && [[ "$output" == *"lint-agent-on-shape"* ]] && [[ "$output" == *"module-include.xml"* ]]
}

@test "RM9b: an @AgentOn type missing from its module-include.xml line surfaces lint-agent-on-include-sync FAIL" {
  # Mutation: RM9b -- dropping step 8b loses the FAIL row and the report reads the stale line clean
  local t="$BATS_TEST_TMPDIR/rm9b"
  mkdir -p "$t/DemoPan-wb/src/com/x"
  printf '<types>\n  <type class="com.x.BMgr" name="Mgr"/>\n</types>\n' > "$t/DemoPan-wb/module-include.xml"
  printf 'package com.x;\n@NiagaraType(agent = @AgentOn(types = "demoPan:Ext"))\npublic class BMgr {}\n' > "$t/DemoPan-wb/src/com/x/BMgr.java"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"(module)  FAIL  lint-agent-on-include-sync  "*"BMgr.java:3  com.x.BMgr: module-include.xml <type> line lacks <on type> for: demoPan:Ext"* ]]
  printf '<types><type class="com.x.BMgr" name="Mgr"><agent><on type="demoPan:Ext"/></agent></type></types>\n' > "$t/DemoPan-wb/module-include.xml"
  run "$RM" --lint-only "$t"
  [[ "$output" == *"(module)  PASS  lint-agent-on-include-sync  clean"* ]]
}

@test "RM10: BQL string-concat produces lint-bql-string-concat WARN row but exit stays 0 (WARN does not block)" {
  # bql-warn/DemoPan-rt/src/com/x/BQuery.java concatenates into a bql: string
  run "$RM" --lint-only "$FX/bql-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-bql-string-concat"* ]]
  [[ "$output" == *"BQuery.java"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM11: -ux artifact with src/rc/ but no JS specs surfaces lint-jasmine-ux WARN row, exit stays 0" {
  # ux-no-specs/DemoPan-ux/src/rc/index.html exists but srcTest/rc/spec/ is absent
  run "$RM" --lint-only "$FX/ux-no-specs"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-jasmine-ux"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

# ===========================================================================
# NEW LINTS (static-source) — RM12-RM20 (2026-09-20).
#   Per-artifact *-rt: lint-subscribe-without-unsubscribe (WARN, RM12),
#     lint-recovery-path (FAIL, RM13), lint-config-sanity (FAIL, RM14),
#     lint-status-parity (WARN, RM15).
#   Per-artifact *-ux: lint-servlet (FAIL, RM16; INFO-only = PASS, RM16b), rc-scan (FAIL, RM17).
#   Per-artifact *-wb: lint-wb-threading (WARN, RM18).
#   Module-once: lint-structure (FAIL, RM19), lint-write-path (FAIL, RM20).
# Named mutations (post-green):
#   - drop subscribe guard -> RM12 loses WARN row.
#   - drop recovery-path guard -> RM13 exits 0.
#   - drop config-sanity CS1 check -> RM14 exits 0.
#   - drop status-parity check -> RM15 loses WARN row.
#   - drop servlet auth check -> RM16 exits 0.
#   - drop the INFO* case in report-module.sh -> RM16b reports "no BWebServlet".
#   - drop rc-scan ord-literal check -> RM17 exits 0.
#   - drop wb-threading traversal check -> RM18 loses WARN row.
#   - drop structure L7 check -> RM19 exits 0.
#   - drop write-path OPERATOR scan -> RM20 exits 0.

@test "RM12: subscribe-without-unsubscribe surfaces WARN row in *-rt artifact, exit stays 0" {
  # subscribe-warn/DemoPan-rt/src/com/x/BSub.java calls .subscribe( with no unsubscribe
  run "$RM" --lint-only "$FX/subscribe-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-subscribe-without-unsubscribe"* ]]
  [[ "$output" == *"BSub.java"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM13: recovery-path guarded-only safe-off surfaces FAIL row and exits 1" {
  # recovery-fail/DemoPan-rt/src/com/x/BHeat.java writes ResistanceOut only inside execute()
  run "$RM" --lint-only "$FX/recovery-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"lint-recovery-path"* ]]
  [[ "$output" == *"BHeat.java"* ]]
}

@test "RM14: config-sanity CS1 (interval<=duration) surfaces FAIL row and exits 1" {
  # config-sanity-fail/DemoPan-rt/src/com/x/BConfig.java has cycleInterval(300s) <= defrostDuration(600s)
  run "$RM" --lint-only "$FX/config-sanity-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"lint-config-sanity"* ]]
  [[ "$output" == *"BConfig.java"* ]]
}

@test "RM15: status-parity asymmetric facade surfaces WARN row in *-rt artifact, exit stays 0" {
  # status-parity-warn/DemoPan-rt/src/com/x/BFacade.java has 2 Interval slots, 0 status slots
  run "$RM" --lint-only "$FX/status-parity-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-status-parity"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM16: servlet auth violation surfaces FAIL row in *-ux artifact and exits 1" {
  # servlet-fail/DemoPan-ux/src/com/x/BMyServlet.java extends BWebServlet and writes without auth gate
  run "$RM" --lint-only "$FX/servlet-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"BMyServlet.java"* ]]
}

@test "RM16b: a servlet with only the api-response-headers INFO row reports lint-servlet PASS, exit 0" {
  # servlet-info/DemoPan-ux/src/com/x/BInfoServlet.java writes a body and sets no headers (register C13)
  run "$RM" --lint-only "$FX/servlet-info"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS"*"lint-servlet"*"clean"* ]]
  [[ "$output" != *"no BWebServlet"* ]]
}

@test "RM17: hardcoded ORD in rc/ surfaces rc-scan FAIL row in *-ux artifact and exits 1" {
  # rc-scan-fail/DemoPan-ux/src/rc/index.html has station:|slot:/ hardcoded ORD
  run "$RM" --lint-only "$FX/rc-scan-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"rc-scan"* ]]
}

@test "RM17b: a lint-spa-poll-no-recovery FAIL row is shown and counted, exit 1 (issue #966)" {
  # lint-spa-poll-report/DemoPan-ux/src/rc/poll.js: a catch that swallows the failure, then stamps lastOkAt
  # Mutation: RM17b -- running the member with a WARN-only filter drops the FAIL row and exits 0
  run "$RM" --lint-only "$BATS_TEST_DIRNAME/fixtures/lint-spa-poll-report"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-ux  FAIL  lint-spa-poll-no-recovery  poll.js:11  "*"swallows a failure"* ]]
  [[ "$output" == *"· 1 FAIL ·"*"ISSUES"* ]]
}

@test "RM18: doInvoke getNavChildren without invokeLater surfaces WARN row in *-wb artifact, exit stays 0" {
  # wb-threading-warn/DemoPan-wb/src/com/x/BPanel.java calls getNavChildren in doInvoke
  run "$RM" --lint-only "$FX/wb-threading-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"ui-thread-traversal"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM19: 2-part dependency version surfaces lint-structure FAIL row and exits 1" {
  # structure-fail/DemoPan-rt/DemoPan-rt.gradle.kts has api(\":baja:4.14\") — L7 violation
  run "$RM" --lint-only "$FX/structure-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"lint-structure"* ]]
}

@test "RM19-line: a lint-structure L10 row relays its gradle.properties line (path:line, truth audit T7)" {
  # lint-structure prints L10/L14 as <path>:<line>; the site-mode relay keeps the line (it printed "gradle.properties:"
  # with an empty line while the lint put the rule ID where the line belongs).
  # user_home: a host path that stays the L10 FAIL (R10-D8 made the four build-location keys a WARN).
  ROOT="$BATS_TEST_TMPDIR/l10"
  mkdir -p "$ROOT/.git" "$ROOT/M/A-rt"
  printf 'x=1\nuser_home=C:\\N\n' > "$ROOT/M/gradle.properties"
  printf '<types/>\n' > "$ROOT/M/A-rt/module-include.xml"
  printf '<p n="A"/>\n' > "$ROOT/M/A-rt/module.palette"
  run "$RM" --lint-only "$ROOT/M"
  [ "$status" -eq 1 ]
  [[ "$output" == *"(module)  FAIL  lint-structure  gradle.properties:2  L10: absolute host path"* ]]
}

@test "RM20: uncovered OPERATOR slot surfaces lint-write-path FAIL row and exits 1" {
  # write-path-fail/DemoPan-rt/src/com/x/BControl.java has OPERATOR property \"setpoint\" not in matrix
  run "$RM" --lint-only "$FX/write-path-fail"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"lint-write-path"* ]]
}

@test "RM21: MD5+credential surfaces lint-no-md5-credential-digest WARN row but exit stays 0 (WARN does not block)" {
  # md5-cred-warn/DemoPan-rt/src/com/x/BAuth.java uses MessageDigest.getInstance("MD5") + BPassword
  run "$RM" --lint-only "$FX/md5-cred-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-no-md5-credential-digest"* ]]
  [[ "$output" == *"BAuth.java"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM22: -wb artifact with dialog(...BOrd.NULL) and no chooser surfaces lint-wb-file-chooser WARN row, exit stays 0" {
  # wb-file-chooser-warn/DemoPan-wb/src/com/x/BChooser.java calls dialog(BOrd.NULL) with no BComponentChooser/targetType
  run "$RM" --lint-only "$FX/wb-file-chooser-warn"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"lint-wb-file-chooser"* ]]
  [[ "$output" == *"BChooser.java"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM23: bundled jar containing a major-53 class surfaces lint-bundled-jar-class-version FAIL row and exits 1" {
  if ! command -v zip >/dev/null 2>&1; then skip "zip not available"; fi
  # Build a temporary module with a bundled ext-jar that contains a Java 9 class (major = 53)
  local tmpmod
  tmpmod="$(mktemp -d)"
  mkdir -p "$tmpmod/DemoPan-rt/libs"
  printf '\xca\xfe\xba\xbe\x00\x00\x00\x35\x00\x00' > "$tmpmod/Foo9.class"
  (cd "$tmpmod" && zip -q DemoPan-rt/libs/java9.jar Foo9.class)
  rm "$tmpmod/Foo9.class"
  # A module root with no module-include.xml is a wrong root: lint-agent-on-shape exits 3 (lint-empty-root.bats).
  printf '<types>\n</types>\n' > "$tmpmod/DemoPan-rt/module-include.xml"
  run "$RM" --lint-only "$tmpmod"
  rm -rf "$tmpmod"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL"* ]]
  [[ "$output" == *"lint-bundled-jar-class-version"* ]]
  # Named mutation: drop the major > 52 check -> RM23 exits 0 (no FAIL row).
}

@test "RM23b: a non-Java member's empty-root exit 3 is one ERROR row and exit 3; the other members still report" {
  # Mutation: RM23b-env -- relaying the member's exit 3 without HAD_ENV=1 lets the report exit 1 (FAIL rows only)
  # No module-include.xml under the root: lint-agent-on-shape (scans only module-include.xml) exits 3
  # (lint-empty-root.bats); report-module relays it as an env fault, never a PASS and never an early abort.
  local t="$BATS_TEST_TMPDIR/rm23b"
  mkdir -p "$t/DemoPan-rt/src/com/x"
  printf 'package com.x;\nclass A {}\n' > "$t/DemoPan-rt/src/com/x/A.java"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 3 ]
  [ "$(printf '%s\n' "$output" | grep -c 'lint-agent-on-shape')" -eq 1 ]
  [[ "$output" == *$'\n''(module)  ERROR  lint-agent-on-shape  env fault (exit 3)'$'\n'* ]]
  [[ "$output" == *"(module)  PASS  lint-bundled-jar-class-version  clean"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-no-system-out  clean"* ]]
}

# ===========================================================================
# WU4 (fold-2026-10-02-pending-retros) — frontend tooling in the aggregated report.
#   --profile <hmi|lan|both|unknown> and --legacy pass through to rc-scan.sh (RM24-RM26);
#   ESLint (toolbelt/eslint.config.mjs) rows relayed for *-ux src/rc js (RM27-RM29);
#   lint-vendor-floor.sh relayed for *-ux src/rc/vendor (RM30-RM31).
#   A missing tool (eslint / node / acorn) is a visible SKIP row naming it, never a silent pass
#   and never an env fault for the whole report.
# [ev: retro dashboard-frontend-standard Δ10] [ev: retro dashboard-frontend-standard Δ16]
# Named mutations (post-green):
#   - drop the --profile pass-through -> RM24 exits 0 (browser-floor stays WARN).
#   - drop the --legacy pass-through -> RM25 exits 1 (datauri-budget stays FAIL).
#   - relay no eslint rows -> RM27 exits 0.

# _ux_tree <dir> — a copy of the clean ux-no-specs artifact; the caller replaces/adds files under src/rc.
_ux_tree() { mkdir -p "$1"; cp -R "$FX/ux-no-specs/DemoPan-ux" "$1/"; }

@test "RM24: --profile hmi is passed to rc-scan -> a browser-floor row becomes FAIL (exit 1); default stays WARN (exit 0)" {
  local t="$BATS_TEST_TMPDIR/rm24"; _ux_tree "$t"
  printf '<!DOCTYPE html><html><head><style>\n.bg { inset: 0; }\n</style></head><body></body></html>\n' \
    > "$t/DemoPan-ux/src/rc/index.html"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  rc-scan  index.html:2  browser-floor"* ]]
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t" --profile hmi
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  rc-scan  index.html:2  browser-floor"* ]]
}

@test "RM25: --legacy is passed to rc-scan -> an over-budget data URI is WARN (exit 0); default FAIL (exit 1)" {
  local t="$BATS_TEST_TMPDIR/rm25"; _ux_tree "$t"
  local big; big=$(head -c 21000 /dev/zero | tr '\0' 'A')
  printf '<!DOCTYPE html><html><body><img src="data:image/png;base64,%s"></body></html>\n' "$big" \
    > "$t/DemoPan-ux/src/rc/index.html"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"datauri-budget"* ]]
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t" --legacy
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]] && [[ "$output" == *"datauri-budget"* ]]
}

@test "RM26: an unknown --profile value -> usage exit 2" {
  run "$RM" --lint-only "$FX/clean" --profile kiosk
  [ "$status" -eq 2 ]
}

@test "RM27: eslint rows are relayed for *-ux rc js (stub eslint): FAIL row -> exit 1" {
  local t="$BATS_TEST_TMPDIR/rm27"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js"
  printf 'var a = 1;\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  local stub="$BATS_TEST_TMPDIR/eslint-stub"
  printf '#!/usr/bin/env bash\nprintf "FAIL  eslint  js/app.js:3  eqeqeq: Expected ===\\n"\nprintf "WARN  eslint  js/app.js:9  max-lines-per-function: too long\\n"\nexit 1\n' > "$stub"
  chmod +x "$stub"
  KIT_ESLINT="$stub" run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-ux  FAIL  eslint  app.js:3  eqeqeq"* ]]
  [[ "$output" == *"DemoPan-ux  WARN  eslint  app.js:9  max-lines-per-function"* ]]
}

@test "RM28: eslint unavailable -> one SKIP eslint row naming it; the report is not an env fault" {
  local t="$BATS_TEST_TMPDIR/rm28"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js"
  printf 'var a = 1;\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  KIT_ESLINT=/nonexistent/eslint run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-ux  SKIP  eslint  unavailable"* ]]
}

@test "RM29: a *-ux rc with no own js (vendor only) -> SKIP eslint 'no rc js'" {
  local t="$BATS_TEST_TMPDIR/rm29"; _ux_tree "$t"
  printf '<!DOCTYPE html><html><body></body></html>\n' > "$t/DemoPan-ux/src/rc/index.html"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [[ "$output" == *"DemoPan-ux  SKIP  eslint  no rc js"* ]]
}

@test "RM30: vendor-floor tool unavailable (acorn forced missing) -> SKIP vendor-floor row, exit 0" {
  command -v node >/dev/null 2>&1 || skip "node not installed"
  local t="$BATS_TEST_TMPDIR/rm30"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/vendor"
  printf 'var lib = 1;\n' > "$t/DemoPan-ux/src/rc/vendor/lib-1.0.0.min.js"
  KIT_ESLINT=/nonexistent KIT_ACORN=/nonexistent/acorn run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-ux  SKIP  vendor-floor"* ]] && [[ "$output" == *"acorn"* ]]
}

@test "RM31: a vendored lib above the ES2020 floor -> vendor-floor FAIL row relayed, exit 1" {
  command -v node >/dev/null 2>&1 || skip "node not installed"
  if [ -z "${KIT_ACORN:-}" ] && [ ! -d "$KIT/toolbelt/eslint/node_modules/acorn" ]; then
    node -e 'require.resolve("acorn")' >/dev/null 2>&1 || skip "acorn not installed"
  fi
  local t="$BATS_TEST_TMPDIR/rm31"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/vendor"
  printf 'var c = {};\nc.t ??= 1;\n' > "$t/DemoPan-ux/src/rc/vendor/bad-1.0.0.min.js"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-ux  FAIL  vendor-floor  bad-1.0.0.min.js:2"* ]]
}

@test "RM32: the kit ESLint config loads and pins the Chromium 83 floor + the Δ10 rule set (node import)" {
  command -v node >/dev/null 2>&1 || skip "node not installed"
  run node --input-type=module -e '
    const c = (await import(process.argv[1])).default;
    const m = c.find((o) => o.rules);
    console.log([m.languageOptions.ecmaVersion, m.languageOptions.sourceType,
      m.rules["max-lines-per-function"][1].max, m.rules["no-console"][1].allow.join(),
      m.rules.eqeqeq[0], m.rules["no-unused-vars"][0], c[0].ignores.join()].join("|"));
  ' "$KIT/toolbelt/eslint.config.mjs"
  [ "$status" -eq 0 ]
  [ "$output" = "2020|script|60|error|error|warn|**/vendor/**,**/ext/**,**/*.min.js,**/*-[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]*([0-9a-f]).js" ]
}

@test "RM33: real ESLint end-to-end (when installed): == and ES2021 syntax in rc js -> FAIL rows, vendor ignored" {
  local bin="${KIT_ESLINT:-}"
  [ -n "$bin" ] || { [ -x "$KIT/toolbelt/eslint/node_modules/.bin/eslint" ] && bin="$KIT/toolbelt/eslint/node_modules/.bin/eslint"; }
  [ -n "$bin" ] || bin="$(command -v eslint 2>/dev/null || true)"
  [ -n "$bin" ] && [ -x "$bin" ] || skip "eslint not installed (npm install --prefix build-n4-module-kit/toolbelt/eslint)"
  local t="$BATS_TEST_TMPDIR/rm33"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js" "$t/DemoPan-ux/src/rc/vendor"
  printf 'function f(x) {\n  return x == 1;\n}\nf(1);\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  printf 'var c = {};\nc.t ??= 1;\n' > "$t/DemoPan-ux/src/rc/js/floor.js"
  printf 'var v = 1 == 1;\n' > "$t/DemoPan-ux/src/rc/vendor/lib.js"
  KIT_ESLINT="$bin" KIT_ACORN=/nonexistent/acorn run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-ux  FAIL  eslint  app.js:2  eqeqeq"* ]]
  [[ "$output" == *"DemoPan-ux  FAIL  eslint  floor.js:2  parse"* ]]
  [[ "$output" != *"lib.js"* ]]
}

@test "RM33b: real ESLint (when installed): an ES-module file is linted as a module, a hashed chunk is not linted, ??= still FAILs (#1157)" {
  local bin="${KIT_ESLINT:-}"
  [ -n "$bin" ] || { [ -x "$KIT/toolbelt/eslint/node_modules/.bin/eslint" ] && bin="$KIT/toolbelt/eslint/node_modules/.bin/eslint"; }
  [ -n "$bin" ] || bin="$(command -v eslint 2>/dev/null || true)"
  [ -n "$bin" ] && [ -x "$bin" ] || skip "eslint not installed (npm install --prefix build-n4-module-kit/toolbelt/eslint)"
  local t="$BATS_TEST_TMPDIR/rm33b"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js" "$t/DemoPan-ux/src/rc/dist"
  printf 'import { a } from "./lib.js";\nexport function f(x) {\n  return x == a;\n}\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  printf 'export const a = 1;\n' > "$t/DemoPan-ux/src/rc/js/lib.js"
  printf 'var c = {};\nc.t ??= 1;\n' > "$t/DemoPan-ux/src/rc/js/floor.js"
  printf 'export const z=1==1;\n' > "$t/DemoPan-ux/src/rc/dist/index-0123abcd.js"
  KIT_ESLINT="$bin" KIT_ACORN=/nonexistent/acorn run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" != *"sourceType: module"* ]]
  [[ "$output" == *"DemoPan-ux  FAIL  eslint  app.js:3  eqeqeq"* ]]
  [[ "$output" == *"DemoPan-ux  FAIL  eslint  floor.js:2  parse"* ]]
  [[ "$output" != *"lib.js"* ]]
  [[ "$output" != *"index-0123abcd.js"* ]]
}

@test "RM33c: real ESLint (when installed): only ES-module files and no finding -> eslint PASS, exit 0 (#1157)" {
  local bin="${KIT_ESLINT:-}"
  [ -n "$bin" ] || { [ -x "$KIT/toolbelt/eslint/node_modules/.bin/eslint" ] && bin="$KIT/toolbelt/eslint/node_modules/.bin/eslint"; }
  [ -n "$bin" ] || bin="$(command -v eslint 2>/dev/null || true)"
  [ -n "$bin" ] && [ -x "$bin" ] || skip "eslint not installed (npm install --prefix build-n4-module-kit/toolbelt/eslint)"
  local t="$BATS_TEST_TMPDIR/rm33c"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js"
  printf 'import { a } from "./lib.js";\nexport function f(x) {\n  return x === a;\n}\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  printf 'export const a = 1;\n' > "$t/DemoPan-ux/src/rc/js/lib.js"
  KIT_ESLINT="$bin" KIT_ACORN=/nonexistent/acorn run "$RM" --lint-only "$t"
  [[ "$output" != *"FAIL  eslint"* ]]
  [[ "$output" == *"DemoPan-ux  PASS  eslint"* ]]
}

# ===========================================================================
# polish-2026-10-02 P1 — report-module wiring owed since fold WU6b (#199 "WU4 tools").
#   RM34  lint-link-target-flags is a per-artifact member: a READONLY link-in target (comment-block
#         convention) -> FAIL row relayed, exit 1. [ev: retro panccadia-commissioning-lessons Δ1]
#   RM35  the module wiring map is passed as --wiring-map: auto-discovered at <module-root>/../docs/
#         wiring-map.md (the build.sh layout: <repo>/docs + <repo>/<MOD>) -> Table 2 READONLY FAILs.
#   RM36  --wiring-map <file> explicit; a missing file -> exit 3 (env), like the other file inputs.
#   RM37  a clean artifact gets one PASS lint-link-target-flags "clean" row.
#   RM38  slot-coverage's facade FAIL (a *Panel type with no lexicon key) is a FAIL row, exit 1 — it
#         was mapped to WARN by percentage. [ev: retro panccadia-commissioning-lessons Δ9]
#   RM39  lint-silent-protection ADVISORY console-only rows are relayed with their own ADVISORY
#         severity: counted in the summary apart from PASS/WARN/FAIL, verdict stays CLEAN, exit 0.
#         [ev: retro alarm-console-design Δ3]
# NAMED MUTATIONS (observed): RM-ltf (the lint-link-target-flags member output dropped) -> RM34 flips;
#   RM-map (drop the --wiring-map pass-through) -> RM35 flips; RM-facade (drop the slot-coverage FAIL
#   relay) -> RM38 flips; RM-advisory (drop the ADVISORY relay) -> RM39 flips.
# ===========================================================================
LTF_FX="$BATS_TEST_DIRNAME/fixtures/lint-link-target-flags"

# _rt_tree <dir> — a copy of the clean rt-only module tree (one DemoPan-rt artifact)
_rt_tree() { mkdir -p "$1"; cp -R "$FX/clean/DemoPan-rt" "$1/"; }

@test "RM34: a READONLY link-in target (link comment) -> FAIL lint-link-target-flags row, exit 1" {
  local t="$BATS_TEST_TMPDIR/rm34"; _rt_tree "$t"
  cp "$LTF_FX/comment/src/com/x/BRoomPanel.java" "$t/DemoPan-rt/src/com/x/"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-rt  FAIL  lint-link-target-flags  BRoomPanel.java:"*"LTF1"* ]]
}

@test "RM35: the wiring map beside the module (<root>/../docs/wiring-map.md) is passed -> Table 2 READONLY FAILs" {
  local repo="$BATS_TEST_TMPDIR/rm35" t="$BATS_TEST_TMPDIR/rm35/DemoPan"; _rt_tree "$t"
  cp "$LTF_FX/map/src/com/x/BRoomPanel.java" "$t/DemoPan-rt/src/com/x/"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]                                   # no map yet: the mirror is not a known target
  [[ "$output" != *"LTF1"* ]]
  mkdir -p "$repo/docs"; cp "$LTF_FX/map/docs/wiring-map.md" "$repo/docs/"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  lint-link-target-flags  BRoomPanel.java:"*"wiring-map Table 2"* ]]
}

@test "RM36: --wiring-map <file> is forwarded; a missing --wiring-map file -> exit 3" {
  local t="$BATS_TEST_TMPDIR/rm36"; _rt_tree "$t"
  cp "$LTF_FX/map/src/com/x/BRoomPanel.java" "$t/DemoPan-rt/src/com/x/"
  run "$RM" --lint-only "$t" --wiring-map "$LTF_FX/map/docs/wiring-map.md"
  [ "$status" -eq 1 ]
  [[ "$output" == *"wiring-map Table 2"* ]]
  run "$RM" --lint-only "$t" --wiring-map "$BATS_TEST_TMPDIR/nope.md"
  [ "$status" -eq 3 ]
}

@test "RM37: a clean artifact -> one PASS lint-link-target-flags clean row" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  PASS  lint-link-target-flags  clean"* ]]
}

@test "RM38: a *Panel type with no lexicon key -> FAIL slot-coverage facade row, exit 1" {
  local t="$BATS_TEST_TMPDIR/rm38"; _rt_tree "$t"
  printf '<types>\n  <type class="com.x.BFoo" name="Foo"/>\n  <type class="com.x.BRoomPanel" name="RoomPanel"/>\n</types>\n' \
    > "$t/DemoPan-rt/module-include.xml"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-rt  FAIL  slot-coverage  facade type without lexicon: RoomPanel"* ]]
}

@test "RM39: a console-only ADVISORY row is relayed as ADVISORY, counted apart, verdict CLEAN, exit 0" {
  local t="$BATS_TEST_TMPDIR/rm39"; _rt_tree "$t"
  cat > "$t/DemoPan-rt/src/com/x/CompressorControl.java" <<'JAVA'
package com.x;
public class CompressorControl {
  int step(int target, int onCount, double suction, double suctionLowLimit, boolean suctionValid) {
    if (suctionValid && suction < suctionLowLimit) target = Math.min(target, onCount - 1); // LP floor shed (trip)
    return target;
  }
}
JAVA
  cat > "$t/DemoPan-rt/src/com/x/BCompressorControl.java" <<'JAVA'
package com.x;
public class BCompressorControl extends BComponent implements BIAlarmSource {
  void raise() { alarmSupport.newOffnormalAlarm(mkData()); }
}
JAVA
  run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  ADVISORY  lint-silent-protection  CompressorControl.java:"*"console-only:"* ]]
  [[ "$output" != *"WARN  lint-silent-protection"* ]]
  [[ "$output" == *"· 1 ADVISORY  ->  CLEAN"* ]]
}

# ===========================================================================
# polish-2026-10-02 P1b — P1 review advisories (#199, lineage review-6d90aed0e4c74ba3).
#   RM40  fail-closed: a link-target-flags member that exits non-zero (not 3) with no FAIL row (127 =
#         lint missing, a crash) is a FAIL row naming the exit, never PASS clean. (R3-ltf-fail-open-exit)
#   RM41  the same for exit 1 with an unexpected row format (no parsable FAIL row).
#   RM42  member exit 3 (env) -> ERROR row + report exit 3. (R3-untested-env-branches)
#   RM43  the chosen wiring map is named in the row detail (PASS row and the Table 2 FAIL reason), so a
#         false FAIL from the parent-dir fallback can be traced. (R4-parent-map-discovery)
#   RM44  the full summary string of a zero-ADVISORY run is pinned. (R3-summary-format-change)
#   (RM45, a grep of the bash script's set -u safe array expansion, was retired with the Go port: the report
#   is go/internal/reportmodule, which has no shell array; the no-map invocation is pinned by its goldens.)
# The member is replaced through a symlinked copy of the toolbelt (TOOLBELT resolves to the dir of the
# invoked path), so no env override is added to the production script.
# NAMED MUTATIONS (observed): RM-failopen (drop the non-zero-without-FAIL branch) -> RM40, RM41 flip;
#   RM-mapname (drop the map name from the detail) -> RM43 flips.
# ===========================================================================

@test "RM40: member exit 127 with no FAIL row -> FAIL lint-link-target-flags row, never PASS clean, exit 1" {
  local tb="$BATS_TEST_TMPDIR/rm40tb"; stub_toolbelt "$tb" lint-link-target-flags.sh 'echo "lint: command not found" >&2; exit 127'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-rt  FAIL  lint-link-target-flags  exited 127"* ]]
  [[ "$output" != *"PASS  lint-link-target-flags"* ]]
}

@test "RM41: member exit 1 with an unparsable row -> FAIL row naming the exit, exit 1" {
  local tb="$BATS_TEST_TMPDIR/rm41tb"; stub_toolbelt "$tb" lint-link-target-flags.sh 'echo "Traceback: boom"; exit 1'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 1 ]
  [[ "$output" == *"DemoPan-rt  FAIL  lint-link-target-flags  exited 1"* ]]
}

@test "RM42: member exit 3 -> ERROR lint-link-target-flags row and report exit 3" {
  local tb="$BATS_TEST_TMPDIR/rm42tb"; stub_toolbelt "$tb" lint-link-target-flags.sh 'exit 3'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"DemoPan-rt  ERROR  lint-link-target-flags  env fault (exit 3)"* ]]
}

@test "RM43: the chosen wiring map is named in the PASS detail and in the Table 2 FAIL reason" {
  local repo="$BATS_TEST_TMPDIR/rm43" t="$BATS_TEST_TMPDIR/rm43/DemoPan"; _rt_tree "$t"
  run "$RM" --lint-only "$t"
  [[ "$output" == *"DemoPan-rt  PASS  lint-link-target-flags  clean (no wiring map)"* ]]
  mkdir -p "$repo/docs"; cp "$LTF_FX/map/docs/wiring-map.md" "$repo/docs/"
  run "$RM" --lint-only "$t"
  [[ "$output" == *"PASS  lint-link-target-flags  clean (wiring map: $t/../docs/wiring-map.md)"* ]]
  cp "$LTF_FX/map/src/com/x/BRoomPanel.java" "$t/DemoPan-rt/src/com/x/"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"(wiring-map Table 2: $t/../docs/wiring-map.md)"* ]]
}

@test "RM44: the full summary string of a zero-ADVISORY clean run" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  local last; last="$(printf '%s\n' "$output" | tail -1)"
  [[ "$last" =~ ^report-module:\ 1\ artifact\ ·\ [0-9]+\ PASS\ ·\ 0\ FAIL\ ·\ [0-9]+\ WARN\ ·\ [0-9]+\ SKIP\ ·\ 0\ ADVISORY\ \ -\>\ \ CLEAN$ ]]
}

# polish-2026-10-02 P1c (#199, P1b review advisories): the map path is a literal in the substituted
# reason. Under bash 5.2 patsub_replacement an unquoted `&` in the replacement expands to the matched
# text. Named mutation RM-amp (unquote the replacement) -> RM46 flips.
@test "RM46: a wiring-map path holding & is named verbatim in the Table 2 FAIL reason" {
  local repo="$BATS_TEST_TMPDIR/a&b" t="$BATS_TEST_TMPDIR/a&b/DemoPan"; _rt_tree "$t"
  cp "$LTF_FX/map/src/com/x/BRoomPanel.java" "$t/DemoPan-rt/src/com/x/"
  mkdir -p "$repo/docs"; cp "$LTF_FX/map/docs/wiring-map.md" "$repo/docs/"
  run "$RM" --lint-only "$t"
  [ "$status" -eq 1 ]
  [[ "$output" == *"(wiring-map Table 2: $t/../docs/wiring-map.md)"* ]]
}

# polish-2026-10-02 P5 (#199 WU4): a frontend member with WARN rows and no FAIL is not "clean" —
# the PASS detail counts the relayed rows; an eslint found only on PATH must be the flat-config
# major (>= 9) the kit config needs, else a SKIP row naming its version.
@test "RM47: rc-scan / eslint WARN-only -> PASS detail 'no failing row (N WARN …)', never 'clean'" {
  local t="$BATS_TEST_TMPDIR/rm47"; _ux_tree "$t"
  printf '<!DOCTYPE html><html><head><style>\n.bg { inset: 0; }\n</style></head><body></body></html>\n' \
    > "$t/DemoPan-ux/src/rc/index.html"
  mkdir -p "$t/DemoPan-ux/src/rc/js"
  printf 'var a = 1;\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  local stub="$BATS_TEST_TMPDIR/eslint-warn"
  printf '#!/usr/bin/env bash\nprintf "WARN  eslint  js/app.js:9  max-lines-per-function: too long\\n"\nexit 0\n' > "$stub"
  chmod +x "$stub"
  KIT_ESLINT="$stub" run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-ux  WARN  rc-scan  index.html:2  browser-floor"* ]]
  [[ "$output" == *"DemoPan-ux  PASS  rc-scan  no failing row (1 WARN row above)"* ]]
  [[ "$output" == *"DemoPan-ux  PASS  eslint  no failing row (1 WARN row above)"* ]]
  if [[ "$output" == *"PASS  rc-scan  clean"* ]]; then return 1; fi
  if [[ "$output" == *"PASS  eslint  clean"* ]]; then return 1; fi
}

@test "RM48: an eslint found only on PATH below major 9 -> SKIP eslint row naming its version" {
  if [ -x "$KIT/toolbelt/eslint/node_modules/.bin/eslint" ]; then
    skip "the pinned eslint is installed under toolbelt/eslint; the PATH fallback is not reached"
  fi
  local t="$BATS_TEST_TMPDIR/rm48"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js" "$BATS_TEST_TMPDIR/bin48"
  printf 'var a = 1;\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  # shellcheck disable=SC2016  # literal stub script text, expanded by the stub, not here
  printf '#!/usr/bin/env bash\n[ "${1:-}" = --version ] && { echo v8.57.0; exit 0; }\nprintf "FAIL  eslint  js/app.js:1  ran-with-old-eslint\\n"; exit 1\n' \
    > "$BATS_TEST_TMPDIR/bin48/eslint"
  chmod +x "$BATS_TEST_TMPDIR/bin48/eslint"
  PATH="$BATS_TEST_TMPDIR/bin48:$PATH" KIT_ESLINT='' run "$RM" --lint-only "$t"
  [[ "$output" == *"DemoPan-ux  SKIP  eslint  unavailable: eslint on PATH is v8.57.0"* ]]
  if [[ "$output" == *"ran-with-old-eslint"* ]]; then return 1; fi
}

# ===========================================================================
# deferred-lints-2026-10-03 D2: advisory member lint-size (WARN-only) — relayed rows, PASS verdict row,
# any non-zero member exit is an ERROR row (never a silent PASS).

@test "RM49: a pure method over 80 lines -> lint-size WARN row relayed, PASS 'no failing row (1 WARN row above)', exit 0" {
  cp -r "$FX/clean" "$BATS_TEST_TMPDIR/rm49"
  { printf 'package com.x;\npublic class Core {\n  int step() {\n'
    for i in $(seq 1 85); do printf '    a%d();\n' "$i"; done; printf '  }\n}\n'; } > "$BATS_TEST_TMPDIR/rm49/DemoPan-rt/src/com/x/Core.java"
  run "$RM" --lint-only "$BATS_TEST_TMPDIR/rm49"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  WARN  lint-size  Core.java:3  method step() in pure class Core spans 87 lines"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-size  no failing row (1 WARN row above)"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM50: a clean artifact -> one PASS lint-size clean row" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  PASS  lint-size  clean"* ]]
}

@test "RM51: advisory member exit 3 or an unexpected exit -> ERROR row and report exit 3, never PASS" {
  # Mutation: RM51 -- relaying any member exit as rows + PASS hides a crashed advisory lint behind PASS clean.
  local tb="$BATS_TEST_TMPDIR/rm51tb"; stub_toolbelt "$tb" lint-size.sh 'echo "boom" >&2; exit 2'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"DemoPan-rt  ERROR  lint-size  env fault (exit 2)"* ]]
  [[ "$output" != *"PASS  lint-size"* ]]
}

@test "RM52: an ungated licensed callback -> lint-license-isoperational-gate WARN row relayed, exit 0" {
  cp -r "$FX/clean" "$BATS_TEST_TMPDIR/rm52"
  { printf 'package com.x;\npublic class BSvc extends BAbstractService {\n'
    printf '  public final Feature getLicenseFeature() {\n    return Sys.getLicenseManager().getFeature("v", "f");\n  }\n'
    printf '  public void changed(Property p, Context cx) {\n    recompute();\n  }\n}\n'; } > "$BATS_TEST_TMPDIR/rm52/DemoPan-rt/src/com/x/BSvc.java"
  run "$RM" --lint-only "$BATS_TEST_TMPDIR/rm52"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  WARN  lint-license-isoperational-gate  BSvc.java:6  licensed class: changed()"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-license-isoperational-gate  no failing row (1 WARN row above)"* ]]
}

@test "RM53: an advisory member ERROR row carries the member's own reason line (D2 review R4/R2)" {
  # Mutation: RM53 -- dropping the member reason leaves 'env fault (exit 3)' with no path to act on.
  local tb="$BATS_TEST_TMPDIR/rm53tb"; stub_toolbelt "$tb" lint-size.sh 'echo "lint-size: cannot scan /x/U.java: Permission denied" >&2; exit 3'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"DemoPan-rt  ERROR  lint-size  env fault (exit 3): lint-size: cannot scan /x/U.java: Permission denied"* ]]
}

@test "RM53b: a lint env fault names the missing tool, the report reads INCOMPLETE and the other members still report (Δ31)" {
  # Mutation: RM53b -- a bare 'env fault (exit 3)' leaves the punch-list without the tool to install; a CLEAN or
  # ISSUES-free PASS verdict would hide that the lint did not run.
  local tb="$BATS_TEST_TMPDIR/rm53btb"; stub_toolbelt "$tb" lint-vacuous-tests.sh 'echo "lint-vacuous-tests: go not found on PATH" >&2; exit 3'
  run "$tb/report-module.sh" --lint-only "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"(module)  ERROR  lint-vacuous-tests  env fault (exit 3): lint-vacuous-tests: go not found on PATH"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-link-target-flags"* ]]
  [[ "$output" == *"0 FAIL"*"->  INCOMPLETE"* ]]
  [[ "$output" != *"->  CLEAN"* ]]
}

@test "RM54: an unguarded getSlotPathOrd() set -> lint-set-null-ord WARN row relayed, exit 0" {
  cp -r "$FX/clean" "$BATS_TEST_TMPDIR/rm54"
  { printf 'package com.x;\npublic class BMgr {\n  void add(BComponent p, BImportMap m) {\n'
    printf '    m.setTargetOrd(p.getSlotPathOrd());\n  }\n}\n'; } > "$BATS_TEST_TMPDIR/rm54/DemoPan-rt/src/com/x/BMgr.java"
  run "$RM" --lint-only "$BATS_TEST_TMPDIR/rm54"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  WARN  lint-set-null-ord  BMgr.java:4  getSlotPathOrd() passed straight to setTargetOrd(...)"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-set-null-ord  no failing row (1 WARN row above)"* ]]
}

@test "RM55: the advisory ERROR reason skips the member's WARN rows and names the failure (D3b, R4/R2/R3)" {
  # Mutation: RM55 -- taking the first output line names an unrelated WARN row instead of the cause.
  local tb="$BATS_TEST_TMPDIR/rm55tb"
  stub_toolbelt "$tb" lint-size.sh 'echo "WARN  lint-size  /x/A.java:1  class A has 900 hand-written lines"; echo "lint-size: cannot scan /x/U.java: Permission denied" >&2; exit 3'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"DemoPan-rt  ERROR  lint-size  env fault (exit 3): lint-size: cannot scan /x/U.java: Permission denied"* ]]
}

# ws-placement W3: advisory member lint-ws-placement (WARN-only) — a created component added with no wsAnnotation.
# [ev: retro ws-placement]

@test "RM56: a created component added with no wsAnnotation -> lint-ws-placement WARN row relayed, PASS verdict, exit 0" {
  cp -r "$FX/clean" "$BATS_TEST_TMPDIR/rm56"
  { printf 'package com.x;\npublic class BSync extends BComponent {\n  public void doSync() {\n'
    printf '    add("n1", new BFolder());\n  }\n}\n'; } > "$BATS_TEST_TMPDIR/rm56/DemoPan-rt/src/com/x/BSync.java"
  run "$RM" --lint-only "$BATS_TEST_TMPDIR/rm56"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  WARN  lint-ws-placement  BSync.java:4  add(\"n1\", new BFolder()) in doSync() never sets a wsAnnotation"* ]]
  [[ "$output" == *"DemoPan-rt  PASS  lint-ws-placement  no failing row (1 WARN row above)"* ]]
  [[ "$output" == *"CLEAN"* ]]
}

@test "RM57: a clean artifact -> one PASS lint-ws-placement clean row; a member exit 3 -> ERROR, report exit 3" {
  run "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-rt  PASS  lint-ws-placement  clean"* ]]
  local tb="$BATS_TEST_TMPDIR/rm57tb"; stub_toolbelt "$tb" lint-ws-placement.sh 'echo "lint-ws-placement: cannot scan /x/U.java: Permission denied" >&2; exit 3'
  run "$tb/report-module.sh" "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"DemoPan-rt  ERROR  lint-ws-placement  env fault (exit 3): lint-ws-placement: cannot scan /x/U.java: Permission denied"* ]]
}

# ===========================================================================
# audit-2026-10-03 A2 — the non-skippable floor (BUILD-LOOP §5: verify-module, schema-risk) can no longer read
# CLEAN while one of its checks SKIPped. Without --lint-only, a floor SKIP is verdict INCOMPLETE, exit 4.
# --first-deploy declares a never-deployed module (no baseline to diff); --lint-only declares a punch-list run
# that is not the floor. A lint-write-path exit 3 other than "no matrix" is an ERROR, not a SKIP.
# ===========================================================================

@test "RM-floor: no built jar and no deployed baseline -> INCOMPLETE, exit 4, never CLEAN (A2)" {
  # Mutation: RM-floor -- dropping the floor-SKIP verdict reads a run that checked neither floor member as CLEAN.
  run "$RM" "$FX/clean"
  [ "$status" -eq 4 ]
  [[ "$output" == *"->  INCOMPLETE"* ]]
  if [[ "$output" == *"->  CLEAN"* ]]; then return 1; fi
}

@test "RM-floor-schema: a built jar but no .deploy-baseline is INCOMPLETE unless --first-deploy (A2)" {
  # Mutation: RM-floor-schema -- --first-deploy ignored keeps a never-deployed module INCOMPLETE forever.
  W="$BATS_TEST_TMPDIR/mod"; cp -r "$FX/clean" "$W"
  stub_toolbelt "$BATS_TEST_TMPDIR/tb" verify-module.sh 'printf "PASS  bytecode  x  ok\n"; exit 0'
  A=$(find "$W" -mindepth 1 -maxdepth 1 -type d | head -1)
  mkdir -p "$A/build/libs"; : > "$A/build/libs/x.jar"
  run "$BATS_TEST_TMPDIR/tb/report-module.sh" "$W"
  [ "$status" -eq 4 ]
  [[ "$output" == *"SKIP"*"schema-risk"* ]]
  run "$BATS_TEST_TMPDIR/tb/report-module.sh" --first-deploy "$W"
  [ "$status" -eq 0 ]
  [[ "$output" == *"->  CLEAN"* ]]
}

@test "RM-wp-env: a lint-write-path env fault other than 'no matrix' is an ERROR (exit 3), not a SKIP (A2)" {
  # Mutation: RM-wp-env -- mapping every exit 3 to SKIP "no write-path-matrix.md" hides a broken write-path scan.
  stub_toolbelt "$BATS_TEST_TMPDIR/tb" lint-write-path.sh 'printf "lint-write-path  ERROR  x  cannot list every file under y: Permission denied\n"; exit 3'
  run "$BATS_TEST_TMPDIR/tb/report-module.sh" --lint-only "$FX/clean"
  [ "$status" -eq 3 ]
  [[ "$output" == *"ERROR"*"lint-write-path"* ]]
}

@test "RM-wp-nomatrix: the no-matrix exit 3 stays a SKIP row (A2)" {
  stub_toolbelt "$BATS_TEST_TMPDIR/tb" lint-write-path.sh 'printf "lint-write-path  ERROR  x  no write-path-matrix.md found (looked in a)\n"; exit 3'
  run "$BATS_TEST_TMPDIR/tb/report-module.sh" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"SKIP"*"lint-write-path"*"no write-path-matrix.md"* ]]
}

@test "RM48b: a PATH eslint whose --version hangs is bounded -> SKIP eslint 'unknown version', never a hung report (#226)" {
  # Mutation: RM48b -- the unbounded `eslint --version` probe hangs the whole report on a wedged wrapper.
  if [ -x "$KIT/toolbelt/eslint/node_modules/.bin/eslint" ]; then
    skip "the pinned eslint is installed under toolbelt/eslint; the PATH fallback is not reached"
  fi
  command -v timeout >/dev/null 2>&1 || skip "no timeout(1) on PATH"
  local t="$BATS_TEST_TMPDIR/rm48b"; _ux_tree "$t"
  mkdir -p "$t/DemoPan-ux/src/rc/js" "$BATS_TEST_TMPDIR/bin48b"
  printf 'var a = 1;\n' > "$t/DemoPan-ux/src/rc/js/app.js"
  printf '#!/usr/bin/env bash\nexec sleep 60\n' > "$BATS_TEST_TMPDIR/bin48b/eslint"
  chmod +x "$BATS_TEST_TMPDIR/bin48b/eslint"
  start=$(date +%s)
  PATH="$BATS_TEST_TMPDIR/bin48b:$PATH" KIT_ESLINT='' KIT_ESLINT_PROBE_TIMEOUT=1 run timeout 50 "$RM" --lint-only "$t"
  [ "$(( $(date +%s) - start ))" -lt 40 ]
  [[ "$output" == *"DemoPan-ux  SKIP  eslint  unavailable: eslint on PATH is unknown version"* ]]
}

# r9 M3: every member's rows go through ONE shared parser (ROW_AWK via member_rows), one awk per member output.
@test "RM-rows-multi: a member's rows are relayed in order with the shared grammar; non-row lines are dropped (r9 M3)" {
  # Mutation: RM-rows-multi -- a whole-output parser that loses row order, keeps a non-row line or splits on a
  # single space instead of 2+ whitespace changes these exact rows.
  stub_toolbelt "$BATS_TEST_TMPDIR/tb" lint-delays.sh 'printf "%s\n" "FAIL  delay  /a/b/BOne.java:12  no floor" "scanning 3 files" "WARN  delay  /c/BTwo.java:7  short  extra note" ""; exit 1'
  run "$BATS_TEST_TMPDIR/tb/report-module.sh" --lint-only "$FX/clean"
  [ "$status" -eq 1 ]
  [[ "$output" == *$'DemoPan-rt  FAIL  delay  BOne.java:12  no floor\nDemoPan-rt  WARN  delay  BTwo.java:7  short  extra note\n'* ]]
  [[ "$output" != *"scanning 3 files"* ]]
}

# RM-row-parser and RM-exit-capture (greps of the bash script: one awk call site, `_rc=0; _o=$(...) || _rc=$?`
# on one line) were retired with the Go port: the one row parser is go/internal/reportmodule parseRows
# (rows_test.go TestParseRows, the rows-* goldens) and the exit status is the runner's return value.

@test "RM-symroot: a symlinked module root lists its artifacts like find -H, same report as the directory (issue #329)" {
  # Mutation: RM-symroot -- dropping -H from the artifact find lists no artifact under a symlinked root.
  assert_symroot_same "$FX/clean" "$RM" --lint-only "$FX/clean"
  [ "$status" -eq 0 ] && [[ "$output" == *"CLEAN"* ]]
}

# Issue #459: report-module runs every Go-ported (n4lint) lint that applies to a module. Each member is stubbed
# to print one WARN row (or FAIL for the FAIL-capable ones); the report must relay it under the member's
# check name. RM-n4lint-skip: a module-root member's own "no ... sources" exit 3 is a SKIP row, not an env fault.
@test "RM-n4lint: every wired n4lint member's row is relayed (persist-hot-write, inert-coordination, duplicate-helper, ...)" {
  # Mutation: RM-n4lint -- dropping a member's invocation from report-module.sh loses its relayed row here.
  local m fx
  for m in persist-hot-write:clean changed-hot-write:clean inert-coordination:clean session-store-lazy-evict:clean \
           bformat-call:clean service-types:clean driver-scaffold:clean duplicate-helper:clean \
           machine-default-path:clean inline-site-literal:clean private-api-import:clean \
           ndriver-static-collection:clean ndriver-tagless-correlation:clean wb-external-ord-value:wb-file-chooser-warn \
           spa-poll-no-recovery:rc-scan-fail; do
    fx="${m#*:}"; m="${m%%:*}"
    stub_toolbelt "$BATS_TEST_TMPDIR/tb-$m" "lint-$m.sh" "printf 'WARN  lint-$m  /x/A.java:7  seeded row\n'"
    run "$BATS_TEST_TMPDIR/tb-$m/report-module.sh" --lint-only "$FX/$fx"
    [[ "$output" == *"WARN  lint-$m  A.java:7  seeded row"* ]] || { echo "member $m not relayed: $output"; return 1; }
  done
}

@test "RM-driver-lints: a real NDriver module relays the driver lints' rows; a module with no -rt source SKIPs them" {
  # Mutation: RM-driver-lints -- dropping the G66/G67 invocations from report-module.sh loses these rows
  local drv="$BATS_TEST_TMPDIR/acmeDriver"
  cp -r "$BATS_TEST_DIRNAME/fixtures/driver-lints/acmeDriver" "$drv"
  run "$RM" --lint-only "$drv"
  [[ "$output" == *"(module)  WARN  lint-ndriver-static-collection  BAcmeDevice.java:16  static Set<String> subscribed is shared"* ]]
  [[ "$output" == *"(module)  WARN  lint-ndriver-tagless-correlation  AcmeReq.java:6  no getTag() override"* ]]
  [[ "$output" != *"lint-private-api-import"* ]] # the NDriver framework imports are the default allow-list
  rm -r "$drv/acmeDriver-rt"; mkdir -p "$drv/acmeDriver-ux/src"; printf 'class A {}\n' > "$drv/acmeDriver-ux/src/A.java"
  run "$RM" --lint-only "$drv"
  [[ "$output" == *"(module)  SKIP  lint-ndriver-static-collection  no *.java under a -rt part's src/"* ]]
  [[ "$output" == *"(module)  SKIP  lint-ndriver-tagless-correlation  no *.java under a -rt part's src/"* ]]
  [[ "$output" != *"ERROR  lint-private-api-import"* ]]
}

@test "RM-n4lint-skip: a module-root member with no source to read is a SKIP row, not an env fault" {
  local tb="$BATS_TEST_TMPDIR/rmskip"
  stub_toolbelt "$tb" lint-inline-site-literal.sh \
    "printf 'ERROR  lint-inline-site-literal  /x  no *.java under a -rt or -ux part'\\''s src/ and no *.js under an rc/ (wrong path: pass the module root)\n'; exit 3"
  run "$tb/report-module.sh" --lint-only "$FX/clean"
  [ "$status" -eq 0 ]
  [[ "$output" == *"(module)  SKIP  lint-inline-site-literal  no *.java under a -rt or -ux part's src/"* ]]
  [[ "$output" != *"ERROR  lint-inline-site-literal"* ]]
}

@test "RM-rc-file: a part whose src/rc is a regular file gets its rows and a summary, never a crash" {
  # Mutation: RM-rc-file -- reading the segments below <part>/src/rc without checking there are any panics on this module
  local m="$BATS_TEST_TMPDIR/Mod"
  mkdir -p "$m/Mod-ux/src"
  printf 'x\n' > "$m/Mod-ux/src/rc"
  printf 'plugins {}\n' > "$m/Mod-ux/Mod-ux.gradle.kts"
  run "$RM" --lint-only "$m"
  [[ "$output" != *"panic"* ]]
  [[ "$output" != *"goroutine"* ]]
  [[ "$output" == *"(module)  INFO  modularity  mode=none concerns=- unlisted=- largest=-"* ]]
  [[ "$output" == *"report-module: 1 artifact"* ]]
  [ "$status" -ne 2 ]
}

# _vf_module <dir> — one -ux part with an rc/ dir and its own script, so the vendor-floor step is reached
_vf_module() {
  mkdir -p "$1/A-ux/src/rc"
  printf 'plugins {}\n' > "$1/A-ux/A-ux.gradle.kts"
}

@test "RM-vf-dangling: a src/rc/vendor link that leads nowhere is an ERROR vendor-floor row, never no row" {
  # Mutation: RM-vf-dangling -- judging only a link that resolves gives a dangling vendor/ no row, so the report reads CLEAN
  local m="$BATS_TEST_TMPDIR/m"
  _vf_module "$m"
  ln -s "$BATS_TEST_TMPDIR/gone" "$m/A-ux/src/rc/vendor"
  run "$RM" --lint-only "$m"
  [ "$status" -eq 3 ]
  [[ "$output" == *"A-ux  ERROR  vendor-floor  env fault (exit 3)"* ]]
}

@test "RM-vf-unsearchable: an rc dir nobody may search is an ERROR vendor-floor row, never no row" {
  # Mutation: RM-vf-unsearchable -- reading every stat error as "no vendor/" gives the locked rc dir no vendor-floor row
  [ "$(id -u)" -ne 0 ] || skip "root may search every directory"
  local m="$BATS_TEST_TMPDIR/m"
  _vf_module "$m"
  mkdir "$m/A-ux/src/rc/vendor"
  chmod 600 "$m/A-ux/src/rc"
  run "$RM" --lint-only "$m"
  chmod 755 "$m/A-ux/src/rc"
  [ "$status" -eq 3 ]
  [[ "$output" == *"A-ux  ERROR  vendor-floor  env fault (exit 3)"* ]]
}

# retro kit-gzip-bundle-writer-briefs Δ1: a -ux part whose src/rc/dist/*.js is over 300 KB with no .gz twin WARNs (advisory, exit 0);
# a twin is PASS; a part with no dist/ has no bundle-gzip row.
@test "RM-bundle-gzip: a 400 KB dist/app.js with no .gz twin WARNs; its twin makes it PASS; no dist/ prints no row" {
  # Mutation: RM-bundle-gzip-twin -- dropping the twin test WARNs a bundle that ships its .gz
  local t="$BATS_TEST_TMPDIR/rmgz"; _ux_tree "$t"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [[ "$output" != *"bundle-gzip"* ]]
  mkdir -p "$t/DemoPan-ux/src/rc/dist"
  head -c 409600 /dev/zero | tr "\0" ";" > "$t/DemoPan-ux/src/rc/dist/app.js"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-ux  WARN  bundle-gzip  dist/app.js  400 KB over 300 KB with no app.js.gz twin"* ]]
  gzip -n -c "$t/DemoPan-ux/src/rc/dist/app.js" > "$t/DemoPan-ux/src/rc/dist/app.js.gz"
  KIT_ESLINT=/nonexistent run "$RM" --lint-only "$t"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DemoPan-ux  PASS  bundle-gzip  no dist/*.js over 300 KB without a .gz twin"* ]]
}

# issue #1127: --feature-doc prints one ADVISORY row per missing skill step; the exit code and the verdict do not move.
@test "RM-feature-doc: a document with no tier, no decisions and no checks-skipped heading gets 3 ADVISORY rows, exit unchanged" {
  # Mutation: RM-feature-doc-exit -- counting the rows as FAIL turns this exit 0 into 1
  printf '# Feature: x\n\n## Specs\n- S1. a\n' > "$BATS_TEST_TMPDIR/doc.md"
  run "$RM" --lint-only "$FX/clean"
  local base_status="$status"
  run "$RM" --lint-only "$FX/clean" --feature-doc "$BATS_TEST_TMPDIR/doc.md"
  [ "$status" -eq "$base_status" ]
  [ "$status" -eq 0 ]
  [[ "$output" == *"(module)  ADVISORY  feature-doc  $BATS_TEST_TMPDIR/doc.md: no tier line"* ]]
  [[ "$output" == *"no \`## Behavior decisions\` heading"* ]]
  [[ "$output" == *"no \`## Checks skipped\` heading"* ]]
  [[ "$output" == *" · 3 ADVISORY  ->  CLEAN"* ]]
}

@test "RM-feature-doc: a complete document adds no row; an unreadable one adds one" {
  printf '# Feature: x\nLocator: base main · tier P1\n\n## Behavior decisions\nnone\n\n## Checks skipped\nnone\n' > "$BATS_TEST_TMPDIR/doc.md"
  run "$RM" --lint-only "$FX/clean" --feature-doc "$BATS_TEST_TMPDIR/doc.md"
  [ "$status" -eq 0 ]
  [[ "$output" != *"feature-doc"* ]]
  [[ "$output" == *" · 0 ADVISORY  ->  CLEAN"* ]]
  run "$RM" --lint-only "$FX/clean" --feature-doc "$BATS_TEST_TMPDIR/absent.md"
  [ "$status" -eq 0 ]
  [[ "$output" == *"(module)  ADVISORY  feature-doc  feature doc not readable: $BATS_TEST_TMPDIR/absent.md"* ]]
  [[ "$output" == *" · 1 ADVISORY  ->  CLEAN"* ]]
}

@test "RM-stub-batch: a fresh toolbelt links everything in one call and only replaces the stub" {
  local dest="$BATS_TEST_TMPDIR/new copy" calls="$BATS_TEST_TMPDIR/calls"
  KIT="$BATS_TEST_TMPDIR/test kit"
  mkdir -p "$KIT/toolbelt/a directory"
  printf 'original\n' > "$KIT/toolbelt/member.sh"
  touch "$KIT/toolbelt/literal [1].sh"
  ln() { printf 'x' >> "$calls"; command ln "$@"; }

  stub_toolbelt "$dest" member.sh 'echo replaced'
  [ "$(<"$calls")" = x ]
  [ "$(readlink "$dest/a directory")" = "$KIT/toolbelt/a directory" ]
  [ "$(readlink "$dest/literal [1].sh")" = "$KIT/toolbelt/literal [1].sh" ]
  [ ! -L "$dest/member.sh" ]
  run "$dest/member.sh"
  [ "$status" -eq 0 ]
  [ "$output" = replaced ]
  [ "$(<"$KIT/toolbelt/member.sh")" = original ]
}

@test "RM-stub-collision: an existing copy stops at the first conflicting entry" {
  local dest="$BATS_TEST_TMPDIR/copy" kit="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$dest" "$kit/toolbelt"
  touch "$kit/toolbelt/a" "$kit/toolbelt/b" "$kit/toolbelt/c"
  printf 'keep\n' > "$dest/b"
  # Use the host's exact diagnostic: ln implementations can format the destination differently.
  run env LC_ALL=C ln -s "$kit/toolbelt/b" "$dest/"
  [ "$status" -eq 1 ]
  [ -n "$output" ]
  local conflict="$output"
  run env LC_ALL=C KIT="$kit" bash -e -s -- "$BATS_TEST_DIRNAME/helpers/stub-toolbelt.bash" "$dest" <<'SH'
source "$1"
stub_toolbelt "$2" c true
SH
  [ "$status" -eq 1 ]
  [ "$output" = "$conflict" ]
  [ "$(readlink "$dest/a")" = "$kit/toolbelt/a" ]
  [ "$(<"$dest/b")" = keep ]
  [ ! -e "$dest/c" ]
}

@test "RM-fail-gates: lint-action-handler and lint-post-permission rows are relayed; a part with no *.java is a SKIP" {
  # Mutation: RM-fail-gates -- dropping either member from the table loses its FAIL row here
  local m="$BATS_TEST_TMPDIR/gate"
  cp -r "$FX/clean" "$m"
  printf '%s\n' 'package com.x;' '@NiagaraAction(name = "ping")' 'public class BGate {' '  @NiagaraAction(name = "wink")' '  public static class Inner {}' \
    '  public void doPost(WebOp op) { point.post(go, arg); }' '  public void doPing(Context cx) {}' '  public void doPing() {}' '}' \
    > "$m/DemoPan-rt/src/com/x/BGate.java"
  run "$RM" --lint-only "$m"
  [ "$status" -eq 1 ]
  [[ "$output" == *'DemoPan-rt  FAIL  lint-action-handler  BGate.java:4  @NiagaraAction "wink" has no matching do method'* ]]
  [[ "$output" == *"DemoPan-rt  WARN  lint-action-handler  BGate.java:7  doPing(..., Context) never runs"* ]]
  [[ "$output" == *"DemoPan-rt  FAIL  lint-post-permission  BGate.java:6  post() in 'doPost'"* ]]
  mkdir -p "$m/DemoPan-ux/src/rc"; printf 'x();\n' > "$m/DemoPan-ux/src/rc/a.js"; printf 'plugins {}\n' > "$m/DemoPan-ux/DemoPan-ux.gradle.kts"
  run "$RM" --lint-only "$m"
  [[ "$output" == *"DemoPan-ux  SKIP  lint-action-handler  no *.java sources found"* ]]
  [[ "$output" == *"DemoPan-ux  SKIP  lint-post-permission  no files to scan"* ]]
  [[ "$output" != *"ERROR  lint-action-handler"* ]] && [[ "$output" != *"ERROR  lint-post-permission"* ]]
}
