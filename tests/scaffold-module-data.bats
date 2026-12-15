#!/usr/bin/env bats
# scaffold-module --type rpc-endpoint | servlet-data | bajascript-data (issue #1547): the emitted trees, their pure
# tests, and the lints the issue names (lint-niagara-rpc, lint-bajascript-calls, lint-subscribe-js, the whole
# report-module --lint-only). A missing tool (node, javac) is a failure here, never a skip.
# Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

DATA_TYPES="rpc-endpoint servlet-data bajascript-data"
JS_TYPES="rpc-endpoint bajascript-data"   # the types whose roots hold *.js: the script lints exit 3 on a root with none

# data_scaffold <type>: scaffold ColdBox (vendor Acme) of <type>; M is the module root, RT its -rt part.
data_scaffold() {
  run "$SC" ColdBox "$OUT/$1" --type "$1" --vendor Acme
  [ "$status" -eq 0 ]
  M="$OUT/$1/ColdBox/ColdBox"
  RT="$M/ColdBox-rt"
  P="$RT/src/com/acme/ColdBox"
}

need_tool() { command -v "$1" >/dev/null 2>&1 || { echo "$1 is required: this test never skips"; false; }; }

@test "TC-DAT1: every data type emits registered types with sources, no library header and no template token left" {
  # Named mutation: drop the overlay in typeoverlay.go -> the library plumbing stays (type: library, no types).
  for t in $DATA_TYPES; do
    data_scaffold "$t"
    n=0
    while IFS= read -r cls; do
      n=$((n+1))
      [ -f "$RT/src/${cls//.//}.java" ] || { echo "$t: no source for $cls"; false; }
    done < <(grep -o 'class="[^"]*"' "$RT/module-include.xml" | sed 's/class="//; s/"$//')
    [ "$n" -ge 1 ] || { echo "$t: no registered type"; false; }
    run grep -c '^type:' "$M/MODULE-MAP.md"
    [ "$output" -eq 0 ]
    run grep -rIlE 'ModuleA|modulea|com\.example|@[A-Z_]+@|Angeles|MinimalLibrary' "$OUT/$t/ColdBox"
    [ "$status" -eq 1 ] || { echo "$t: $output"; false; }
  done
}

@test "TC-DAT2: the module map and the structure lint are clean on every data type" {
  for t in $DATA_TYPES; do
    data_scaffold "$t"
    run "$KIT/toolbelt/lint-module-map.sh" "$M"
    [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$t: $output"; false; }
    run "$KIT/toolbelt/lint-structure.sh" "$M"
    [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$t: $output"; false; }
  done
}

@test "TC-DAT3: report-module --lint-only is CLEAN with zero FAIL and zero WARN on every data type" {
  # Named mutation: BOrd.make(ord) in BModuleAEndpoint without its reviewed marker -> lint-arbitrary-ord WARNs.
  for t in $DATA_TYPES; do
    data_scaffold "$t"
    run "$KIT/toolbelt/report-module.sh" --lint-only "$M"
    [ "$status" -eq 0 ] || { echo "$t: exit $status"; echo "$output"; false; }
    [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$t:"; echo "$output"; false; }
  done
}

@test "TC-DAT4: lint-bajascript-calls and lint-subscribe-js are clean under --strict on every data type with scripts" {
  for t in $JS_TYPES; do
    data_scaffold "$t"
    for lint in lint-bajascript-calls lint-subscribe-js; do
      run "$KIT/toolbelt/$lint.sh" --strict "$M"
      [ "$status" -eq 0 ] || { echo "$t $lint: exit $status"; echo "$output"; false; }
      [ -z "$output" ] || { echo "$t $lint: $output"; false; }
    done
  done
}

@test "TC-DAT5: the pure tests of every data type pass (a missing javac is a failure)" {
  need_tool javac
  for t in $DATA_TYPES; do
    data_scaffold "$t"
    run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
    [ "$status" -eq 0 ] || { echo "$t:"; echo "$output"; false; }
    [[ "$output" == *" classes, "*" tests, 0 failures"* ]] || { echo "$t: $output"; false; }
  done
}

@test "TC-DAT6: the node tests of every data type pass (a missing node is a failure)" {
  need_tool node
  for t in $DATA_TYPES; do
    data_scaffold "$t"
    for part in "$RT" "$M/ColdBox-ux"; do
      files="$(find "$part/srcTest/rc" -name '*.test.js' 2>/dev/null | sort)"
      [ -n "$files" ] || continue
      # shellcheck disable=SC2086  # one argument per file; the paths hold no space
      run node --test $files
      [ "$status" -eq 0 ] || { echo "$t $part:"; echo "$output"; false; }
    done
  done
}

@test "TC-DAT7: --with-doc names the help page after the registered type of every data type" {
  for t in $DATA_TYPES; do
    run "$SC" ColdBox "$OUT/$t" --type "$t" --vendor Acme --with-doc
    [ "$status" -eq 0 ]
    type="$(grep -o 'name="ColdBox[A-Za-z]*"' "$OUT/$t/ColdBox/ColdBox/ColdBox-rt/module-include.xml" | head -1 | sed 's/name="//; s/"$//')"
    [ -f "$OUT/$t/ColdBox/ColdBox/ColdBox-doc/src/doc/ColdBox-$type.html" ] || { echo "$t: no page for $type"; false; }
  done
}

# ---------------------------------------------------------------------------------------------------------
# --type rpc-endpoint: an @NiagaraRpc component, its pure decisions and a BajaScript caller (types/security.md § 2.7)
# ---------------------------------------------------------------------------------------------------------

@test "TC-RPC1: the endpoint's read method asks for r, its write method for w, and neither is unrestricted" {
  # Named mutation: permissions = "unrestricted" on readPoints -> lint-niagara-rpc FAILs.
  data_scaffold rpc-endpoint
  E="$P/BColdBoxEndpoint.java"
  grep -q 'permissions = "r"' "$E"
  grep -q 'permissions = "w"' "$E"
  run grep -ci 'permissions = "unrestricted"\|permissions = ""' "$E"
  [ "$output" -eq 0 ] || { echo "the endpoint declares an unrestricted method"; false; }
  grep -q 'public Map<String, Object> readPoints(List<?> paths, Context cx)' "$E"
  grep -q 'public Map<String, Object> writePoint(Map<?, ?> request, Context cx)' "$E"
  run "$KIT/toolbelt/lint-niagara-rpc.sh" --strict "$M"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  sed -i '0,/permissions = "r"/s//permissions = "unrestricted"/' "$E"
  run "$KIT/toolbelt/lint-niagara-rpc.sh" --strict "$M"
  [ "$status" -eq 1 ]
  [[ "$output" == *"unrestricted: readPoints()"* ]]
}

@test "TC-RPC2: both methods serve box, the wire baja.rpc rides, and the lint warns when box is dropped" {
  # Named mutation: transports without TransportType.box -> lint-niagara-rpc WARNs no-box-transport (the caller is JS).
  data_scaffold rpc-endpoint
  E="$P/BColdBoxEndpoint.java"
  run grep -c 'TransportType.box' "$E"
  [ "$output" -eq 2 ]
  grep -q 'baja.rpc(endpointOrd' "$RT/src/rc/js/rpcClient.js"
  sed -i 's/@Transport(type = TransportType.box), //' "$E"
  run "$KIT/toolbelt/lint-niagara-rpc.sh" --strict "$M"
  [ "$status" -eq 1 ]
  [[ "$output" == *"no-box-transport"* ]]
}

@test "TC-RPC3: the write method checks the target's permission before it writes, as the caller, and the payload before both" {
  # Named mutation: move target.set(...) above the RpcAccess.write(...) decision -> the order check fails.
  data_scaffold rpc-endpoint
  E="$P/BColdBoxEndpoint.java"
  payload="$(grep -n 'RpcPayload.write(request)' "$E" | head -1 | cut -d: -f1)"
  perm="$(grep -n 'hasOperatorWrite()' "$E" | head -1 | cut -d: -f1)"
  verdict="$(grep -n 'RpcAccess.isPermissionRefusal(verdict)' "$E" | head -1 | cut -d: -f1)"
  write="$(grep -n 'target.set(slot, BDouble.make(w.value), cx);' "$E" | head -1 | cut -d: -f1)"
  [ -n "$payload" ]
  [ -n "$perm" ]
  [ -n "$verdict" ]
  [ -n "$write" ]
  [ "$payload" -lt "$perm" ]
  [ "$perm" -lt "$verdict" ]
  [ "$verdict" -lt "$write" ]
  run grep -c 'cx)' "$E"
  [ "$output" -ge 4 ]   # the caller's Context goes to every permission read, the resolve and the write
  run grep -n 'set(.*, null)' "$E"
  [ "$status" -eq 1 ]   # never a null-Context write
}

@test "TC-RPC4: the payload bounds are pure, tested at their edges, and the browser chunk size equals the Java bound" {
  # Named mutation: MAX_PATHS 50 -> 500 in rpcShape.js only -> the node test fails; in RpcPayload.java only -> the pure test fails.
  need_tool javac
  need_tool node
  data_scaffold rpc-endpoint
  java_max="$(grep -o 'MAX_PATHS = [0-9]*' "$P/model/RpcPayload.java" | grep -o '[0-9]*$')"
  js_max="$(grep -o 'var MAX_PATHS = [0-9]*' "$RT/src/rc/js/rpcShape.js" | grep -o '[0-9]*$')"
  [ "$java_max" = "$js_max" ] || { echo "java $java_max js $js_max"; false; }
  sed -i 's/var MAX_PATHS = 50/var MAX_PATHS = 500/' "$RT/src/rc/js/rpcShape.js"
  run node --test "$RT"/srcTest/rc/rpcShape.test.js
  [ "$status" -ne 0 ]
  sed -i 's/var MAX_PATHS = 500/var MAX_PATHS = 50/' "$RT/src/rc/js/rpcShape.js"
  sed -i 's/MAX_PATHS = 50;/MAX_PATHS = 500;/' "$P/model/RpcPayload.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 1 ]
}

@test "TC-RPC5: a refusal never reveals which paths exist: an unreadable target answers as a missing one" {
  # Named mutation: a FORBIDDEN verdict for an unreadable target in RpcAccess.read -> the pure test fails.
  need_tool javac
  data_scaffold rpc-endpoint
  sed -i 's/if (!found || !operatorRead) return Verdict.NOT_FOUND;/if (!found) return Verdict.NOT_FOUND;\n    if (!operatorRead) return Verdict.FORBIDDEN;/' "$P/model/RpcAccess.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"aTargetTheCallerCannotReadLooksLikeOneThatIsNotThere"* ]]
}

@test "TC-RPC6: the browser caller makes one call per MAX_PATHS points and never leaves a bad write on the page" {
  # Named mutation: one baja.rpc per path in rpcClient.js -> the node test sees 120 calls.
  need_tool node
  data_scaffold rpc-endpoint
  grep -q 'shape.chunks(paths)' "$RT/src/rc/js/rpcClient.js"
  sed -i 's/shape.chunks(paths).map(function (chunk) {/paths.map(function (chunk) {/' "$RT/src/rc/js/rpcClient.js"
  run node --test "$RT"/srcTest/rc/rpcClient.test.js
  [ "$status" -ne 0 ]
}

@test "TC-RPC7: the -rt jar carries the scripts as rc/ and the map lists them with their tests" {
  data_scaffold rpc-endpoint
  grep -q 'from("src/rc")' "$RT/ColdBox-rt.gradle.kts"
  grep -q 'into("rc")' "$RT/ColdBox-rt.gradle.kts"
  for f in rpcClient.js rpcShape.js rpcClient.test.js rpcShape.test.js; do
    grep -q "$f" "$M/MODULE-MAP.md" || { echo "map does not list $f"; false; }
  done
}

# ---------------------------------------------------------------------------------------------------------
# --type servlet-data: a BWebServlet JSON endpoint (types/dashboard.md § BWebServlet override contract)
# ---------------------------------------------------------------------------------------------------------

@test "TC-SRV1: the servlet is mounted by BWebServlet in started() and unmounted in stopped(); its override calls super first" {
  # Named mutation: started() without super.started() -> the servlet is never registered; the check below fails.
  data_scaffold servlet-data
  S="$P/BColdBoxDataServlet.java"
  grep -q 'extends BWebServlet' "$S"
  grep -q 'public String getServletName() { return DataRoute.mount(getType().getModule().getModuleName()); }' "$S"
  start="$(grep -n 'public void started()' "$S" | cut -d: -f1)"
  sup="$(grep -n 'super.started();' "$S" | cut -d: -f1)"
  [ -n "$start" ]
  [ -n "$sup" ]
  [ "$sup" -gt "$start" ]
  [ "$sup" -le $((start + 3)) ]
  # the servlet never registers itself: that is the framework's job
  run grep -cE '\.register\(|\.unregister\(' "$S"
  [ "$output" -eq 0 ]
  # an override of stopped() would have to call super as well
  if grep -q 'public void stopped()' "$S"; then grep -q 'super.stopped();' "$S"; fi
}

@test "TC-SRV2: the caller is the WebOp's user, a lost session is 401 with a JSON body, and the session check comes first" {
  # Named mutation: op.getRequest().getRemoteUser() for the user -> lint-servlet WARNs identity-from-request.
  data_scaffold servlet-data
  S="$P/BColdBoxDataServlet.java"
  grep -q 'BUser user = op.getUser();' "$S"
  code="$(grep -vE '^[[:space:]]*(\*|/\*)' "$S" | sed 's#//.*##')"   # comments and Javadoc may name it
  [[ "$code" != *getRemoteUser* ]]
  user="$(grep -n 'user == null' "$S" | head -1 | cut -d: -f1)"
  route="$(grep -n 'DataRoute.route(' "$S" | head -1 | cut -d: -f1)"
  [ -n "$user" ]
  [ -n "$route" ]
  [ "$user" -lt "$route" ]
  grep -q 'send(op, DataAccess.status(Verdict.NO_USER), DataReply.error(DataAccess.code(Verdict.NO_USER)));' "$S"
  # every answer is a JSON body: no sendError (container HTML), no redirect
  run grep -cE 'sendError\(|sendRedirect\(' "$S"
  [ "$output" -eq 0 ]
  run "$KIT/toolbelt/lint-servlet.sh" "$RT/src" --strict
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  sed -i 's/BUser user = op.getUser();/String user = op.getRequest().getRemoteUser();/' "$S"
  run "$KIT/toolbelt/lint-servlet.sh" "$RT/src" --strict
  [ "$status" -eq 1 ]
  [[ "$output" == *"identity-from-request"* ]]
}

@test "TC-SRV3: every answer has the JSON content type, Cache-Control no-store and the size cap, and a reply over the cap is 413" {
  # Named mutation: MAX_BYTES 65536 -> 100000000 in JsonOut.java -> the pure test sees a reply that is not refused.
  need_tool javac
  data_scaffold servlet-data
  S="$P/BColdBoxDataServlet.java"
  grep -q 'rsp.setContentType(JsonOut.CONTENT_TYPE);' "$S"
  grep -q 'rsp.setHeader("Cache-Control", "no-store");' "$S"
  grep -q 'catch (JsonOut.TooLarge e)' "$S"
  grep -q 'DataReply.TOO_LARGE_STATUS' "$S"
  grep -q 'CONTENT_TYPE = "application/json;charset=UTF-8"' "$P/model/JsonOut.java"
  sed -i 's/MAX_BYTES = 65536/MAX_BYTES = 100000000/' "$P/model/JsonOut.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"aReplyThatOutgrowsTheCapIsRefusedNotTruncated"* ]]
}

@test "TC-SRV4: the query is bounded, a refusal is 400, and a point the caller cannot read answers as a missing one" {
  # Named mutation: a different verdict for an unreadable target in DataAccess.read -> the pure test fails.
  need_tool javac
  data_scaffold servlet-data
  S="$P/BColdBoxDataServlet.java"
  grep -q 'DataQuery.paths(op.getRequest().getParameterValues("path"))' "$S"
  grep -q 'HttpServletResponse.SC_BAD_REQUEST' "$S"
  grep -q '((BComponent) found).getPermissions(op).hasOperatorRead()' "$S"   # the permission on the TARGET, as the caller
  sed -i 's/if (!found || !operatorRead) return Verdict.NOT_FOUND;/if (!found) return Verdict.NOT_FOUND;\n    if (!operatorRead) return Verdict.NO_USER;/' "$P/model/DataAccess.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 1 ]
  [[ "$output" == *"aTargetTheCallerCannotReadLooksLikeOneThatIsNotThere"* ]]
}

@test "TC-SRV5: the -rt build file brings web-rt and the servlet API as compileOnly, and the write-guard lint is clean" {
  data_scaffold servlet-data
  grep -q 'api(":web-rt")' "$RT/ColdBox-rt.gradle.kts"
  grep -q 'compileOnly("javax.servlet:javax.servlet-api:3.1.0")' "$RT/ColdBox-rt.gradle.kts"
  run "$KIT/toolbelt/lint-servlet-write-guards.sh" "$M"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
}

# ---------------------------------------------------------------------------------------------------------
# --type bajascript-data: a bajaux watch widget on BajaScript: a server-side call, one batch resolve, one
# Subscriber released on destroy (docDeveloper examples/bajaScript: serverSideCall, batchResolve, subscription)
# ---------------------------------------------------------------------------------------------------------

# watch_scaffold: scaffold ColdBox as bajascript-data; UX is its -ux part, W the widget, J its scripts directory.
watch_scaffold() {
  data_scaffold bajascript-data
  UX="$M/ColdBox-ux"
  J="$UX/src/rc/js"
  W="$J/ColdBoxWatch.js"
}

@test "TC-BSD1: the view is an agent on the panel type: the source, the include line and the script name agree" {
  # Named mutation: drop the <agent> block from the -ux module-include.xml -> lint-agent-on-include-sync FAILs.
  watch_scaffold
  V="$UX/src/com/acme/ColdBox/ux/BColdBoxDataView.java"
  grep -q '@AgentOn(types = "ColdBox:ColdBoxDataPanel"' "$V"
  grep -q 'JsInfo.make(BOrd.make("module://ColdBox/rc/js/ColdBoxWatch.js"))' "$V"
  [ -f "$W" ]
  grep -q '<on type="ColdBox:ColdBoxDataPanel"/>' "$UX/module-include.xml"
  run "$KIT/toolbelt/lint-agent-on-include-sync.sh" "$M"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  sed -i '/<agent /d; /<\/agent>/d' "$UX/module-include.xml"
  run "$KIT/toolbelt/lint-agent-on-include-sync.sh" "$M"
  [ "$status" -eq 1 ]
}

@test "TC-BSD2: the widget makes one server-side call and one batch resolve, never one resolve per point" {
  # Named mutation: Ord.make(o).get() per ORD in doLoad -> the call count below fails and the node test sees N resolves.
  need_tool node
  watch_scaffold
  grep -q "panel.rpc('pointList')" "$W"
  run grep -c 'new baja.BatchResolve(' "$W"
  [ "$output" -eq 1 ]
  run grep -cE 'Ord\.make\(.*\)\.get\(|\.get\(\{ *subscriber' "$W"
  [ "$output" -eq 0 ]
  # shellcheck disable=SC2016  # the literal text of the script, not a shell variable
  grep -q 'resolve({ subscriber: this.$sub })' "$W"
  # the node spec pins the same: 3 ORDs are 1 BatchResolve of 3
  # shellcheck disable=SC2016  # the literal text of the script, not a shell variable
  sed -i 's/return new baja.BatchResolve(ords).resolve({ subscriber: this.$sub }).then((batch) => {/return Promise.all(ords.map((o) => new baja.BatchResolve([o]).resolve({ subscriber: this.$sub }))).then((batches) => { const batch = { getTargetObjects: () => batches.map((b) => b.getTargetObjects()[0]) };/' "$W"
  run node --test "$UX"/srcTest/rc/spec/ColdBoxWatch.test.js
  [ "$status" -ne 0 ]
}

@test "TC-BSD3: destroying the widget unsubscribes before it detaches, and the lint finds the teardown" {
  # Named mutation: doDestroy detaches only -> the node spec fails; no unsubscribeAll anywhere -> lint-subscribe-js WARNs new-no-teardown.
  need_tool node
  watch_scaffold
  grep -q 'return sub.unsubscribeAll().finally(() => sub.detach());' "$W"
  grep -q 'new baja.Subscriber()' "$W"
  run "$KIT/toolbelt/lint-subscribe-js.sh" --strict "$M"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  sed -i 's/return sub.unsubscribeAll().finally(() => sub.detach());/sub.detach(); return Promise.resolve();/' "$W"
  run node --test "$UX"/srcTest/rc/spec/ColdBoxWatch.test.js
  [ "$status" -ne 0 ]
  sed -i 's/unsubscribeAll/detachAll/g' "$W"
  run "$KIT/toolbelt/lint-subscribe-js.sh" --strict "$M"
  [ "$status" -eq 1 ]
  [[ "$output" == *"new-no-teardown"* ]]
}

@test "TC-BSD4: the point list is the server's call: read only, box, last parameter Context, and the rule is pure and bounded" {
  # Named mutation: drop the BASE test in PanelPoints.valid -> the pure test accepts a query ORD.
  need_tool javac
  watch_scaffold
  D="$P/BColdBoxDataPanel.java"
  grep -q 'permissions = "r"' "$D"
  grep -q 'transports = { @Transport(type = TransportType.box) }' "$D"
  grep -q 'public Map<String, Object> pointList(Context cx)' "$D"
  run "$KIT/toolbelt/lint-niagara-rpc.sh" --strict "$M"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  java_max="$(grep -o 'MAX_POINTS = [0-9]*' "$P/model/PanelPoints.java" | grep -o '[0-9]*$')"
  js_max="$(grep -o 'var MAX_ORDS = [0-9]*' "$J/watchShape.js" | grep -o '[0-9]*$')"
  [ "$java_max" = "$js_max" ] || { echo "java $java_max js $js_max"; false; }
  sed -i 's/ || !ord.startsWith(BASE)//' "$P/model/PanelPoints.java"
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$RT"
  [ "$status" -eq 1 ]
}

@test "TC-BSD5: the -ux part packages src/rc with no grunt, and the node specs sit where lint-jasmine-ux and the js-tests row look" {
  watch_scaffold
  grep -q 'from("src/rc")' "$UX/ColdBox-ux.gradle.kts"
  grep -q 'into("rc")' "$UX/ColdBox-ux.gradle.kts"
  run grep -c 'niagara-grunt\|GruntBuildTask\|gruntBuild' "$UX/ColdBox-ux.gradle.kts"
  [ "$output" -eq 0 ]
  for f in ColdBoxWatch.test.js watchShape.test.js; do
    [ -f "$UX/srcTest/rc/spec/$f" ] || { echo "no $f"; false; }
  done
  run "$KIT/toolbelt/lint-jasmine-ux.sh" "$UX"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
}
