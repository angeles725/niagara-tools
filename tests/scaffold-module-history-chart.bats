#!/usr/bin/env bats
# scaffold-module --type history-chart: a runtime endpoint that answers a history query for an id and a range, and its
# JS client (issue #1546; types/queries.md § History chart template). Every case scaffolds a fresh module.
# A missing tool (javac, the junit jar, node) fails the case: nothing here skips.
# Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# hc_scaffold: scaffold ColdBox (vendor Acme) as a history chart; M, RT, UX and P name its paths.
hc_scaffold() {
  run "$SC" ColdBox "$OUT/hc" --type history-chart --vendor Acme
  [ "$status" -eq 0 ]
  M="$OUT/hc/ColdBox/ColdBox"
  RT="$M/ColdBox-rt"
  UX="$M/ColdBox-ux"
  P="$RT/src/com/acme/ColdBox/history"
}

# hc_tools: javac, the junit jar and node are all required, never skipped.
hc_tools() {
  command -v javac >/dev/null 2>&1 || { echo "no javac on PATH (the CI bats job installs Java 8)"; false; }
  [ -n "$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | head -1)" ] \
    || { echo "junit-4.13.2.jar not in ~/.gradle (the CI bats job fetches it)"; false; }
  command -v node >/dev/null 2>&1 || { echo "no node on PATH (the CI bats job installs node)"; false; }
}

@test "TC-HC1: --type history-chart emits the reader, the pure decisions, the servlet and the client, with no fixture name left" {
  # Named mutation: drop BModuleAHistoryServlet from templates/history-chart/ModuleA-ux/module-include.xml -> no type.
  hc_scaffold
  for f in "$P/HistoryReader.java" "$P/model/HistoryRequest.java" "$P/model/RollupPlan.java" \
           "$P/model/PointBudget.java" "$P/model/SeriesBuilder.java" "$P/model/HistoryJson.java" \
           "$UX/src/com/acme/ColdBox/ux/route/BColdBoxHistoryServlet.java" \
           "$UX/src/rc/index.html" "$UX/src/rc/js/chart-store.js" "$UX/src/rc/js/services/api.js" \
           "$UX/srcTest/rc/spec/ColdBoxChartSpec.js" "$UX/module.palette" "$UX/module.lexicon" "$M/MODULE-MAP.md"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  grep -q 'com.acme.ColdBox.ux.route.BColdBoxHistoryServlet' "$UX/module-include.xml"
  grep -q 'api(":history-rt")' "$RT/ColdBox-rt.gradle.kts"
  grep -q 'api(project(":ColdBox-rt"))' "$UX/ColdBox-ux.gradle.kts"
  grep -q '^type: library$' "$M/MODULE-MAP.md"
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles -e ModuleA -e 'com\.example' "$OUT/hc"
  [ "$status" -eq 1 ]
  [ ! -e "$RT/moduleTest-include.xml" ]
}

@test "TC-HC2: the emitted tree passes report-module --lint-only with no FAIL and no WARN, rc-scan and the history lints included" {
  # Named mutation: a setInterval(poll) in chart-store.js WARNs rc-scan setinterval-async; getConnection(null) in the
  # reader WARNs lint-history-null-context.
  hc_scaffold
  run "$KIT/toolbelt/report-module.sh" --lint-only "$M"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$output"; false; }
  [[ "$output" == *"ColdBox-ux  PASS  rc-scan  clean"* ]] || { echo "$output"; false; }
  run "$KIT/toolbelt/lint-history-null-context.sh" "$M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$KIT/toolbelt/lint-bql-unbounded.sh" "$M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TC-HC3: the reader reads the window from the database with the caller's Context and closes what it opens" {
  # Named mutation: getConnection(cx) -> getConnection(null) (or a scan() filtered in Java) fails a check below.
  hc_scaffold
  R="$P/HistoryReader.java"
  grep -q 'db.getConnection(cx)' "$R"
  grep -q 'conn.timeQuery(history, from, to, true)' "$R"
  grep -q 'getPermissions(cx).hasOperatorRead()' "$R"
  grep -q 'try (HistorySpaceConnection conn' "$R"
  grep -q 'try (TableCursor<BHistoryRecord> cursor' "$R"
  grep -q 'history.close();' "$R"
  # no null Context, no read of the whole history, no time filter in Java
  run bash -c "grep -v -E '^ *(\*|/\*|//)' '$R' | grep -n -E 'getConnection\(null\)|getDbConnection\(null\)|\.scan\(|\(Context\) *null'"
  [ "$status" -eq 1 ]
  # the servlet hands the reader its own request Context
  grep -q 'HistoryReader.read(parsed.request, op)' "$UX/src/com/acme/ColdBox/ux/route/BColdBoxHistoryServlet.java"
}

@test "TC-HC4: the pure Java tests pass in -rt and in -ux (range, rollup, point budget, record cap, answers, route, contract)" {
  hc_tools
  hc_scaffold
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"6 classes, 31 tests, 0 failures"* ]] || { echo "$output"; false; }
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$UX"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"2 classes, 6 tests, 0 failures"* ]] || { echo "$output"; false; }
}

@test "TC-HC5: the Java tests bite: an allowed range, the rollup decision and the record cap each fail a test when broken" {
  # Named mutations: add "1y" to RANGES; make choose() always raw; drop the record cap check in add().
  hc_tools
  hc_scaffold
  M1="$P/model/HistoryRequest.java"
  sed -i 's/"1h", "6h", "24h", "7d", "30d" }/"1h", "6h", "24h", "7d", "30d", "1y" }/; s/2_592_000_000L }/2_592_000_000L, 1L }/' "$M1"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -ne 0 ]
  sed -i 's/"1h", "6h", "24h", "7d", "30d", "1y" }/"1h", "6h", "24h", "7d", "30d" }/; s/2_592_000_000L, 1L }/2_592_000_000L }/' "$M1"
  sed -i 's/if (estimated <= b) return new RollupPlan(0L);/return new RollupPlan(0L);/' "$P/model/RollupPlan.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -ne 0 ]
  sed -i 's/return new RollupPlan(0L);/if (estimated <= b) return new RollupPlan(0L);/' "$P/model/RollupPlan.java"
  sed -i 's/if (records >= recordCap) {/if (records > recordCap * 1000) {/' "$P/model/SeriesBuilder.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -ne 0 ]
}

@test "TC-HC6: the chart spec passes: one read in flight, abort on a range change, a point budget, a self-scheduled poll, a lost session" {
  hc_tools
  hc_scaffold
  run node "$UX/srcTest/rc/spec/ColdBoxChartSpec.js"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == "chart: 10 case(s) OK" ]]
}

@test "TC-HC7: the chart spec fails when a rule is broken (named mutations: no in-flight guard, no abort, no budget, setInterval, no session end)" {
  hc_tools
  hc_scaffold
  S="$UX/src/rc/js/chart-store.js"
  SPEC="$UX/srcTest/rc/spec/ColdBoxChartSpec.js"
  cp "$S" "$BATS_TEST_TMPDIR/store.orig"
  sed -i 's/if (c.current !== null) { return c.current.promise; }//' "$S"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"two loads sent 2 requests"* ]]
  cp "$BATS_TEST_TMPDIR/store.orig" "$S"
  sed -i 's/if (c.current) { c.current.ctl.abort(); c.current = null; }\(.*\)$/c.current = null;\1/' "$S"
  sed -i '/generation += 1;/{n;s/.*/    c.current = null;/}' "$S"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"the request in flight was not aborted"* ]]
  cp "$BATS_TEST_TMPDIR/store.orig" "$S"
  sed -i 's/thin(d.t, d.v, cfg.budget)/thin(d.t, d.v, 1e9)/' "$S"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"points reached the chart"* ]]
  cp "$BATS_TEST_TMPDIR/store.orig" "$S"
  sed -i 's/c.timer = setTimeout(function () { tick(c); }/c.timer = setInterval(function () { tick(c); }/' "$S"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"setInterval"* ]]
  cp "$BATS_TEST_TMPDIR/store.orig" "$S"
  sed -i 's/if (e \&\& e.sessionEnded) { endSession(c); return; }//' "$S"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"expected one go-to-login"* ]]
}

@test "TC-HC8: --with-doc and --with-offload are refused for history-chart, and nothing is written" {
  run "$SC" ColdBox "$OUT/x" --type history-chart --with-doc --vendor Acme
  [ "$status" -eq 2 ]
  [[ "$output" == *"--with-doc needs a type that registers a component type; history-chart has none"* ]]
  run "$SC" ColdBox "$OUT/x" --type history-chart --with-offload --vendor Acme
  [ "$status" -eq 2 ]
  [[ "$output" == *"--with-offload needs --type logic; history-chart has no async-offload component"* ]]
  [ ! -e "$OUT/x/ColdBox" ]
}
