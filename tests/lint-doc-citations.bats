#!/usr/bin/env bats
# Pins the Doc column of the lint index (issue #1178): a lint whose rule Tridium documents is cited to the official
# documentation ([CERT-doc] or a niagara-help/ path within 6 lines of the guide line that names the lint), and a
# lint whose rule the documentation does not state says so ("Not documented by Tridium"). The count may only grow:
# its floor is build-n4-module-kit/doc-citations-baseline.txt (a devguide page cite counts too, issue #1568).

# The index is built once: it reads every lint script and guide, and no test writes it.
setup_file() {
  bash "$BATS_TEST_DIRNAME/../build-n4-module-kit/toolbelt/kit-state.sh" lint-index | doc_rows > "$BATS_FILE_TMPDIR/docs"
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  BASELINE="$KIT/doc-citations-baseline.txt"
  DOCS="$BATS_FILE_TMPDIR/docs"
}

# name|Doc cell of every lint row of the generated index
doc_rows() {
  # Doc is last, before the closing pipe. Earlier cells can contain escaped pipes.
  awk -F'|' '/^\| `toolbelt\/lint-/ {
    n=$2; d=$(NF-1)
    gsub(/[ `]/, "", n); sub(/^toolbelt\//, "", n)
    gsub(/^ +| +$/, "", d)
    print n "|" d
  }'
}

# floor <key>: the number the baseline file holds for key (lints, cited); the test fails if it is missing.
floor() {
  local v
  v=$(awk -v k="$1" '$1 == k && $2 ~ /^[0-9]+$/ { print $2 }' "$BASELINE")
  [ -n "$v" ] || { echo "no '$1' number in $BASELINE"; return 1; }
  echo "$v"
}

@test "LDC-count: no fewer lints are cited to the official documentation than the baseline file holds" {
  lints=$(floor lints)
  want=$(floor cited)
  [ "$(wc -l < "$DOCS")" -ge "$lints" ]   # the sentinel: the index was read
  cited=$(grep -vc '|—$' "$DOCS" || true)
  [ "$cited" -ge "$want" ] || { echo "lints with a Doc citation: $cited, baseline $want"; false; }
}

@test "LDC-baseline: the baseline file holds numbers and says it only goes up" {
  head -n 1 "$BASELINE" | grep -q 'only go up'
  floor lints > /dev/null
  floor cited > /dev/null
  if floor missing > /dev/null 2>&1; then echo "an absent key was read"; false; fi
}

@test "LDC-named: each lint cited by #1178 keeps its citation" {
  for l in lint-async-blocking lint-timers lint-lifecycle-guard lint-slotomatic-markers \
           lint-subscribe-without-unsubscribe lint-servlet-write-guards lint-servlet lint-niagara-rpc \
           lint-lexicon-ascii; do
    row=$(grep "^$l.sh|" "$DOCS")
    [ -n "$row" ] || { echo "no row for $l"; false; }
    [ "${row#*|}" != "—" ] || { echo "$l has no Doc citation"; false; }
  done
}

@test "LDC-named-2: each lint cited by the second #1178 pass keeps its citation" {
  for l in lint-action-handler lint-agent-on-include-sync lint-agent-on-shape lint-alarm-recipient-swallow \
           lint-async-audit lint-bacnet-status-flags lint-bformat-call lint-cert-expiry-alarm \
           lint-history-id-from-name lint-history-literal-name lint-job-result-cap lint-job-submit-in-callback \
           lint-license-isoperational-gate lint-no-audit-visible lint-permissions-xml lint-poll-no-ping \
           lint-post-permission lint-property-accessors lint-recoverable-recipient lint-setter-action \
           lint-slot-default-type lint-structure lint-write-path; do
    row=$(grep "^$l.sh|" "$DOCS")
    [ -n "$row" ] || { echo "no row for $l"; false; }
    [ "${row#*|}" != "—" ] || { echo "$l has no Doc citation"; false; }
  done
}

@test "LDC-observability: each diagnostic rule keeps its own Doc entry" {
  for lint in lint-logger-name lint-log-flood lint-spy-page; do
    row=$(grep "^${lint}\.sh|" "$DOCS")
    [ -n "${row#*|}" ]
    [ "${row#*|}" != "—" ] || { echo "$lint has no Doc citation"; false; }
  done
}

@test "LDC-bql-literal: the concatenation check cites the query guide" {
  grep -Eq '^lint-bql-string-concat\.sh\|types/queries\.md:[0-9]+$' "$DOCS"
}

@test "LDC-bql-scope: the unbounded query check cites the query guide" {
  grep -Eq '^lint-bql-unbounded\.sh\|types/queries\.md:[0-9]+$' "$DOCS"
}

# Follow the generated link: a numeric line in the right guide can still point at the wrong contract.
check_contract() {
  local row line
  row=$(awk -F'|' -v name="$1.sh" '$1 == name { print }' "$DOCS") || return 1
  line=${row##*:}
  [[ "$line" =~ ^[1-9][0-9]*$ ]] || return 1
  [ "$row" = "$1.sh|$2:$line" ] || return 1
  # Match the full line number, not a prefix. The closing Markdown backtick is optional.
  awk -v n="$line" -v ref="$3" '
    NR == n && index($0, "[CERT-doc]") {
      p = index($0, ref)
      found = p && substr($0, p + length(ref), 1) !~ /[[:alnum:]_-]/
    }
    END { exit !found }
  ' "$KIT/$2"
}

@test "LDC-boundary: a range ending at line 12 must not match line 120" {
  echo 'lint-example.sh|example.md:1' > "$BATS_TEST_TMPDIR/docs"
  echo '[CERT-doc] guide.txt:10-120' > "$BATS_TEST_TMPDIR/example.md"
  KIT=$BATS_TEST_TMPDIR DOCS=$BATS_TEST_TMPDIR/docs run check_contract lint-example example.md 'guide.txt:10-12'
  [ "$status" -eq 1 ]
  [ -z "$output" ]
  echo '[CERT-doc] guide.txt:10-12' > "$BATS_TEST_TMPDIR/example.md"
  KIT=$BATS_TEST_TMPDIR DOCS=$BATS_TEST_TMPDIR/docs check_contract lint-example example.md 'guide.txt:10-12'
}

@test "LDC-changed-write: the callback warning cites graph persistence" {
  check_contract lint-changed-hot-write types/issues-and-gotchas.md 'bajadoc-clean/javax/baja/sys/Flags.txt:10-12'
}

@test "LDC-persist-write: the timer warning cites recovery recording" {
  check_contract lint-persist-hot-write types/logic.md 'bajadoc-clean/javax/baja/sys/Flags.txt:47-52'
}

@test "LDC-wb-registration: the external ORD warning cites Workbench view subscriptions" {
  check_contract lint-wb-external-ord-value types/wb-widgets.md 'devguide-clean/workbench.txt:97'
}

@test "LDC-subscription-scope: the loop warning cites the cost of keeping proxies subscribed" {
  check_contract lint-subscribe-in-loop types/logic-authoring.md 'devguide-clean/remoteProgramming.txt:72'
}

@test "LDC-link-activation: the code-built link warning cites the activation lifecycle" {
  check_contract lint-code-link-check types/logic.md 'devguide-clean/links.txt:80-84'
}

@test "LDC-clock: the zero-floor warning links to the timer API" {
  check_contract lint-clock-zero-floor types/issues-and-gotchas.md 'devguide-clean/execution.txt:36-38'
}

@test "LDC-async-queue: the argument check cites the engine scheduling contract" {
  check_contract lint-async-arg-queue types/actions.md 'devguide-clean/execution.txt:44-48'
}

@test "LDC-context-unused: the unused caller context check cites the audit requirement" {
  check_contract lint-context-unused types/security.md 'devguide-clean/security/security.txt:215'
}

@test "LDC-ord-context: the target check cites the user context contract" {
  check_contract lint-ord-target-context types/security.md 'devguide-clean/security/security.txt:159-173'
}

@test "LDC-runtime: service lookup and failed reads cite their own guides" {
  grep -Eq '^lint-service-types\.sh\|types/service\.md:[0-9]+$' "$DOCS"
  grep -Eq '^lint-failed-read-default\.sh\|types/logic\.md:[0-9]+$' "$DOCS"
}

@test "LDC-confirm: the web editor flag check stays linked from the browser widget guide" {
  grep -Eq '^lint-confirm-required\.sh\|types/bajaux-widgets\.md:[0-9]+$' "$DOCS"
}

@test "LDC-silent: a rule the documentation does not state carries a 'Not documented by Tridium' note" {
  n=$(cat "$KIT"/types/*.md | grep -c 'Not documented by Tridium')
  [ "$n" -ge 24 ] || { echo "notes: $n"; false; }
}

@test "LDC-pipes: escaped pipes must not turn Guide or Evidence into a Doc citation" {
  run doc_rows <<'INDEX'
| `toolbelt/lint-one.sh` | test | a\|b | 0 | yes | evidence | types/a.md:1 | — |
| `toolbelt/lint-two.sh` | a\|b | test | 0\|1 | no | evidence | types/b.md:2 | types/b.md:3 |
INDEX
  [ "$status" -eq 0 ]
  [ "$output" = $'lint-one.sh|—\nlint-two.sh|types/b.md:3' ]
}

@test "LDC-se-display: the headless check cites the SE runtime profile" {
  check_contract lint-se-display types/structure.md 'devguide-clean/modules.txt:44-50'
}

@test "LDC-uberjar: the duplicate dependency warning cites the Gradle configurations" {
  check_contract lint-uberjar-api-conflict types/module-wiring.md 'devguide-clean/build.txt:195-203'
}

@test "LDC-java-profiles: the bundled JAR check cites the runtime profile table" {
  check_contract lint-bundled-jar-class-version types/third-party-libraries.md 'devguide-clean/modules.txt:44-50'
}

@test "LDC-tag-lookup: the hot path warning cites direct and implied tag semantics" {
  check_contract lint-tags-hot-path types/logic.md 'devguide-clean/entityModel.txt:114-124'
}

@test "LDC-null-ord: the mapping warning cites the null ORD sentinel" {
  check_contract lint-set-null-ord types/issues-and-gotchas.md 'bajadoc-clean/javax/baja/naming/BOrd.txt:33-34'
}

@test "LDC-singleton: the field order check cites the singleton instance contract" {
  check_contract lint-instance-type-order types/issues-and-gotchas.md 'bajadoc-clean/javax/baja/sys/BSingleton.txt:9-12'
}

@test "LDC-jasmine: the browser spec warning cites the framework configuration" {
  check_contract lint-jasmine-ux types/dashboard.md 'devguide-clean/js/buildingJS.txt:177-183'
}

@test "LDC-link-flags: the dashboard distinguishes transient link inputs from persisted settings" {
  check_contract lint-link-target-flags types/dashboard.md 'bajadoc-clean/javax/baja/sys/Flags.txt:9-13'
}

@test "LDC-part-dependency: reflective class loading cites allowed runtime profile dependencies" {
  check_contract lint-cross-part-class types/structure.md 'devguide-clean/modules.txt:147-151'
}

@test "LDC-boundary-structural-tests: source scans do not replace Niagara test classes" {
  check_contract lint-structural-tests types/moduleTest.md 'devguide-clean/test.txt:26-30'
}

@test "LDC-boundary-vacuous-tests: distinguish assertion examples from kit requirements" {
  check_contract lint-vacuous-tests types/moduleTest.md 'devguide-clean/test.txt:60-68'
}

@test "LDC-boundary-no-system-out: cite configurable station log levels" {
  check_contract lint-no-system-out types/observability.md 'guides-clean/Platform/workbench-LoggerConfiguration.txt:7-13'
}

@test "LDC-boundary-lexicon-apostrophe: distinguish the argument overload from escaping rules" {
  check_contract lint-lexicon-apostrophe types/lexicon.md 'bajadoc-clean/javax/baja/util/LexiconModule.txt:26-27'
}

@test "LDC-scope-arbitrary-ord: distinguish ORD resolution from local allowlists" {
  check_contract lint-arbitrary-ord types/security.md 'bajadoc-clean/javax/baja/naming/BOrd.txt:7-14'
}

@test "LDC-scope-trust-all-tls: separate approved exceptions from blanket trust" {
  check_contract lint-trust-all-tls types/security.md 'guides-clean/OpcUa/concept-6445.txt:17-23'
}

@test "LDC-scope-ntpl-manifest-deps: cite major and minor template dependencies" {
  check_contract lint-ntpl-manifest-deps types/logic-authoring.md 'guides-clean/Templates/TemplateOptions-49093F67.txt:9-11'
}

@test "LDC-scope-ext-writable-shape: distinguish operator access from a write action" {
  check_contract lint-ext-writable-shape types/logic-authoring.md 'bajadoc-clean/javax/baja/sys/Flags.txt:30-34'
}
