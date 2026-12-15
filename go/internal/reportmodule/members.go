package reportmodule

var (
	failWarn = filter{sel: "FAIL|WARN"}
	warnOnly = filter{sel: "WARN"}
	failOnly = filter{sel: "FAIL"}
)

// perArtifact is every per-artifact step, in report order (the bash §1-§6).
var perArtifact = []member{
	{script: "verify-module", special: (*report).verifyModule, floor: true, onDoc: true},
	{script: "slot-coverage", special: (*report).slotCoverage},
	{script: "lint-timers", special: (*report).lintTimers},
	{script: "verify-module", special: (*report).plano},
	{script: "lint-lexicon-ascii", special: (*report).lexiconASCII, onDoc: true},
	// kit-backlog B11.6: the lexicon-ascii companion; a clean or lexicon-less artifact prints nothing.
	{script: "lint-lexicon-apostrophe", in: inArtifact, f: warnOnly, onDoc: true},
	{script: "lint-delays", f: failWarn},
	{script: "lint-demand-scope", f: warnOnly},
	{script: "lint-silent-protection", f: filter{sel: "FAIL|WARN|ADVISORY"}},
	{script: "lint-link-target-flags", special: (*report).linkTargetFlags},
	{script: "lint-ext-writable-shape", f: failWarn},
	{script: "lint-no-system-out", f: failOnly, v: rows},
	{script: "lint-slotomatic-markers", f: failWarn, v: rows},
	{script: "lint-instance-type-order", f: failWarn},
	{script: "lint-clock-zero-floor", f: warnOnly},
	{script: "lint-null-context-write", f: warnOnly},
	{script: "lint-bql-string-concat", f: warnOnly},
	{script: "lint-arbitrary-ord", f: warnOnly},
	{script: "lint-persist-hot-write", f: warnOnly},
	{script: "lint-changed-hot-write", f: warnOnly},
	{script: "lint-inert-coordination", f: warnOnly},
	{script: "lint-session-store-lazy-evict", f: warnOnly},
	{script: "lint-bformat-call", f: warnOnly},
	// kit-backlog B10.8: the course-coverage source lints (corpus B1417, B1419). No verdict row, as lint-service-types.
	{script: "lint-charset-default", f: warnOnly},
	{script: "lint-slot-default-type", f: failOnly},
	// issue #1159: a hand-declared slot without its public getter and setter is an unloadable type.
	{script: "lint-property-accessors", f: failOnly},
	// kit-backlog B11.6: the course-coverage run B source lints (corpus B1242 K3, K4), advisory WARN rows.
	{script: "lint-lifecycle-guard", f: warnOnly},
	{script: "lint-intrinsic-lock", f: warnOnly},
	// issue #1326: a forced full collection (System.gc()) pauses the whole JVM; advisory WARN rows, no verdict row.
	{script: "lint-no-forced-gc", f: warnOnly},
	// issue #1205: a blocking call in a callback that is no ASYNC action; a log call at INFO or above on every call of a hot one.
	{script: "lint-async-blocking", f: warnOnly},
	{script: "lint-log-flood", f: warnOnly},
	// issue #1208: a visible ASYNC action on the default post() leaves no audit record; NO_AUDIT on a visible slot is a FAIL.
	{script: "lint-async-audit", f: warnOnly},
	// issue #1251: an ASYNC action with a parameterType on the default engine queue (the first pending call wins); advisory WARN rows, no verdict row.
	{script: "lint-async-arg-queue", f: warnOnly},
	{script: "lint-no-audit-visible", f: failWarn},
	// issue #1204: an unsized Queue or CoalesceQueue beside a Worker grows in the heap while the worker is blocked; advisory WARN rows.
	{script: "lint-unbounded-queue", f: warnOnly},
	// issue #1237: module code that turns TLS checking off or carries its own key store is a FAIL (a waived row is a WARN).
	{script: "lint-trust-all-tls", f: failWarn},
	// issue #1238: a custom alarm recipient that swallows a delivery failure (FAIL), or drops the alarm with return false (WARN).
	{script: "lint-alarm-recipient-swallow", f: failOnly},
	{script: "lint-recoverable-recipient", f: warnOnly},
	// issue #1240: a handler that receives a Context and writes another component without it; a waived row is an ADVISORY row.
	{script: "lint-context-unused", f: filter{sel: "WARN|ADVISORY"}},
	// issue #1243: an edge memory field nothing seeds at start; a waived row is an ADVISORY row.
	{script: "lint-edge-seed", f: filter{sel: "WARN|ADVISORY"}},
	// issue #1246: a driver that fails points on a poll timeout and never pings the device; WARN rows (a module with no proxy extension gives none).
	{script: "lint-poll-no-ping", f: warnOnly},
	// issue #1253: a link added in code (linkTo, new BLink) in a method that never calls checkLink; advisory WARN rows, no verdict row.
	{script: "lint-code-link-check", f: warnOnly},
	// issue #1268: a job submitted from changed(), a ticket handler or a poll/ping callback starts one thread per event; advisory WARN rows.
	{script: "lint-job-submit-in-callback", f: warnOnly},
	// issue #1269: a changed() branch that writes back the property it tests with no comparison against the current value; advisory WARN rows.
	{script: "lint-changed-self-write", f: warnOnly},
	// issue #1259: isFault || isNull without down/stale/disabled, and isOk() deciding whether a value counts; advisory WARN rows (-wb, -se and -doc parts are not read).
	{script: "lint-status-validity", f: warnOnly},
	// issue #1257: a permission test on an ORD target resolved with no Context, and cx.getUser() read with no null test; WARN rows, and the ADVISORY rows of a waiver.
	{script: "lint-ord-target-context", f: filter{sel: "WARN|ADVISORY"}},
	// issue #1254: an add( whose slot name comes from data, and a saved dynamic slot added per event; advisory WARN rows, no verdict row.
	{script: "lint-dynamic-slot-store", f: warnOnly},
	// issue #1328: a job that adds one child per result to itself with no cap; advisory WARN rows, no verdict row.
	{script: "lint-job-result-cap", f: warnOnly},
	// issue #1558: BJobs. and postAsync( on a BWorker name an API Tridium does not have: FAIL rows relayed, no verdict row.
	{script: "lint-nonexistent-api", f: failOnly},
	// issue #1558: a readUnsubscribed that polls or sends and never unregisters; advisory WARN rows, no verdict row.
	{script: "lint-read-unsubscribed", f: warnOnly},
	// issue #1549: a new Thread( or an unbounded Executors factory in main sources; advisory WARN rows, no verdict row.
	{script: "lint-unbounded-thread", f: warnOnly},
	// issue #1324: a station file written in place, with no temp file, no sync or no atomic move; advisory WARN rows, no verdict row.
	{script: "lint-power-safe-write", f: warnOnly},
	// issue #1302: a literal historyName (Java, XML, bog, palette) and a BHistoryId built from a name; advisory WARN rows, no verdict row.
	{script: "lint-history-literal-name", f: warnOnly},
	{script: "lint-history-id-from-name", f: warnOnly},
	// issue #1306: a module file named or placed where the online backup leaves it out; advisory WARN rows, no verdict row.
	{script: "lint-backup-excluded-names", f: warnOnly},
	// issue #1325: a tag rule with no condition, a HasAncestor or HasRelation outside a scoped rule or an Or of many terms; and a tag read in changed(), a timer callback or a loop; advisory WARN rows, no verdict row.
	{script: "lint-tag-rule-condition", f: warnOnly},
	{script: "lint-tags-hot-path", f: warnOnly},
	// issue #1260: a zero returned for a missing, null, fault, down or stale read; advisory WARN rows, no verdict row.
	{script: "lint-failed-read-default", f: warnOnly},
	// issue #1267: an action used as a setter; a boolean command property set back to false in changed(); advisory WARN rows, no verdict row.
	{script: "lint-setter-action", f: warnOnly},
	// issue #1249: an output image initialised to a constant and sent whole from a timer or a thread with no written mark; advisory WARN rows, no verdict row.
	{script: "lint-output-image-default", f: warnOnly},
	// issue #1290: a spy page added and never removed, the 4.14 CSRF helpers, a state change inside a spy method; advisory WARN rows, no verdict row.
	{script: "lint-spy-page", f: warnOnly},
	// issue #1209: request-serving code that edits, clears or reads a history through a null-Context connection, or acks an alarm with no class check; advisory WARN rows, no verdict row.
	{script: "lint-history-null-context", f: warnOnly},
	// issue #1209: any reference to Sys.setAuditor, Nre.auditor or Nre.setSecurityAuditor in main source removes the audit trail from inside the VM: FAIL rows relayed, no verdict row.
	{script: "lint-auditor-tamper", f: failOnly},
	// issue #1255: an import or a resolved call of an API the target version deprecates (the lists are kit data); FAIL rows; it runs only with --target-version, and a version with no list is a SKIP row.
	{script: "lint-deprecated-api", f: failWarn, target: true, noSource: "no deprecated list for Niagara"},
	{script: "lint-service-types", f: failWarn},
	{script: "lint-driver-scaffold", f: failWarn},
	{script: "lint-se-display", suffix: "-se", f: failOnly, v: rows},
	{script: "lint-jasmine-ux", suffix: "-ux", in: inArtifact, f: filter{sel: "WARN", mode: nosite}},
	{script: "lint-wb-external-ord-value", suffix: "-wb", f: warnOnly},
	{script: "lint-spa-poll-no-recovery", suffix: "-ux", in: inRc, f: failWarn},
	// issue #1207: a browser poll under the floor with no pausing visibilitychange handler; advisory WARN rows, no verdict row.
	{script: "lint-spa-poll-rate", suffix: "-ux", in: inRc, f: warnOnly},
	// issue #1261: a BajaScript Complex.set call form that cannot work and the deprecated ok:/fail:, baja.lex and getValueOf forms; advisory WARN rows, no verdict row.
	{script: "lint-bajascript-calls", suffix: "-ux", in: inRc, f: warnOnly},
	{script: "lint-subscribe-without-unsubscribe", suffix: "-rt", f: warnOnly},
	// issue #1207: a subscribe( in a loop with no cap on its iterations (a servlet in a -ux part too); advisory WARN rows, no verdict row.
	{script: "lint-subscribe-in-loop", f: warnOnly},
	{script: "lint-recovery-path", suffix: "-rt", f: failOnly, v: rows},
	{script: "lint-config-sanity", suffix: "-rt", f: failWarn, v: failRows},
	{script: "lint-status-parity", suffix: "-rt", f: warnOnly},
	{script: "lint-servlet", suffix: "-ux", special: (*report).servlet},
	// retro 2026-11-10-mcpn4-history-batch-tools Δ6: the write guards of any artifact's web code (a servlet can live in -rt).
	{script: "lint-servlet-write-guards", f: failWarn},
	{script: "rc-scan", suffix: "-ux", special: (*report).rcScan},
	{suffix: "-ux", special: (*report).eslint},
	{script: "lint-vendor-floor", suffix: "-ux", special: (*report).vendorFloor},
	{script: "lint-vendored", suffix: "-ux", special: (*report).vendored}, // issue #1145: WARN rows for a vendored file at a known-defect version
	// retro kit-gzip-bundle-writer-briefs Δ1: a dist/*.js over 300 KB ships its .gz twin (native, no toolbelt script; WARN only).
	{suffix: "-ux", special: (*report).bundleGzip},
	// issue #1124: the part's srcTest/ *.test.js|cjs files run as `node --test <file>...` (native; a failing suite is FAIL).
	{suffix: "-ux", special: (*report).jsTests},
	{script: "lint-wb-threading", suffix: "-wb", f: filter{mode: swap, keep: "WARN"}},
	{script: "lint-no-md5-credential-digest", f: warnOnly, v: rows},
	{script: "lint-wb-file-chooser", suffix: "-wb", f: warnOnly},
	{script: "lint-size", advisory: true, modeAware: true},
	{script: "lint-license-isoperational-gate", advisory: true},
	{script: "lint-set-null-ord", advisory: true},
	{script: "lint-ws-placement", advisory: true},
	{script: "schema-risk", special: (*report).schemaRisk, floor: true},
}

// perModule is every once-per-module step on the module root, in report order (the bash §8-§13).
var perModule = []member{
	{script: "lint-agent-on-shape", in: inArtifact, f: failOnly, v: rows},
	{script: "lint-agent-on-include-sync", in: inArtifact, f: failOnly, v: rows},
	{script: "lint-uberjar-api-conflict", in: inArtifact, f: filter{sel: "WARN", mode: base}},
	{script: "lint-structure", in: inArtifact, f: failWarn, v: failRows},
	{script: "lint-module-map", in: inArtifact, f: filter{sel: "FAIL|WARN", mode: base}, v: failRows},
	{special: (*report).modularity},
	{script: "lint-write-path", special: (*report).writePath},
	{script: "lint-bundled-jar-class-version", in: inArtifact, f: filter{sel: "FAIL", mode: base}, v: rows},
	// issue #1581: the built jars' embedded libraries (Java 9+ bytecode FAILs; a missing licence and an unrelocated
	// common library WARN); a module with no built jar under build/libs SKIPs, never an env fault.
	// Mutation: RM-third-party-jar-nosource -- dropping noSource turns an unbuilt module into an env fault
	{script: "lint-third-party-jar", in: inArtifact, f: filter{sel: "FAIL|WARN", mode: whole}, v: failRows, noSource: "no *.jar found"},
	{script: "lint-duplicate-helper", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt, -ux or -wb part's src/"},
	{script: "lint-machine-default-path", in: inArtifact, f: warnOnly, noSource: "no *.java or *.js or *.properties sources found"},
	{script: "lint-inline-site-literal", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt or -ux part's src/ and no *.js under an rc/"},
	{script: "lint-private-api-import", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt, -ux, -wb or -se part's src/"},
	// issue #1265: an -rt class that loads a class of its own -ux or -wb part by name; a module with no such parts SKIPs.
	{script: "lint-cross-part-class", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt, -ux or -wb part's src/"},
	{script: "lint-ndriver-static-collection", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt part's src/"},
	{script: "lint-ndriver-tagless-correlation", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt part's src/"},
	// a module with no srcTest/ *.java has nothing to judge: its exit 3 is a SKIP row, never an env fault
	// Mutation: RM-vacuous-nosource -- dropping noSource turns every test-less module's report into an env fault
	{script: "lint-vacuous-tests", in: inArtifact, f: failOnly, v: rows, noSource: "no *.java under a srcTest/"},
	// kit-backlog B5.5: the run-3 module lints. A module without their sources SKIPs, never an env fault.
	// Mutation: RM-new-members-nosource -- dropping noSource turns a module with no permissions file or -rt Java into an env fault
	{script: "lint-permissions-xml", in: inArtifact, f: failWarn, v: failRows, noSource: "no module-permissions.xml and no *.java under a -rt part's src/"},
	{script: "lint-structural-tests", in: inArtifact, f: warnOnly, noSource: "no *.java under a srcTest/"},
	{script: "lint-logger-name", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt, -ux, -wb or -se part's src/"},
	{script: "lint-adapter-cfg-default", in: inArtifact, f: warnOnly, noSource: "no *.java under a -rt part's src/"},
	// issue #821: a -ux part that writes with the request Context and no station save in the module FAILs; a module
	// with no -ux part has no dashboard writes, so its exit 3 is a SKIP row.
	// Mutation: RM-dashboard-save-nosource -- dropping noSource turns every module without a -ux part into an env fault
	{script: "lint-dashboard-write-save", in: inArtifact, f: failOnly, v: rows, noSource: "no *.java under a -ux part's src/"},
	// retro coordination-stretch-deltas K2/K8: the template lint, with the installation report-module is given.
	// Mutation: RM-ntpl-home -- dropping home runs it without the installation, so a missing module is WARN and never blocks
	{script: ntplScript, in: inArtifact, f: filter{sel: "FAIL|WARN", mode: whole}, v: failRows, home: true, noSource: "no *.gradle.kts and no *.ntpl under the root"},
	// issue #1266: the module's API summary line (imports, com.tridium uses, deprecated uses, reflection) as one ADVISORY row; it runs only with --target-version.
	{script: "api-inventory", target: true, special: (*report).apiInventory},
}

// Scripts lists every toolbelt member the report runs, as script file names (lint-timers.sh, ...), each once
// and in report order; triage-console.sh is the last, run once per report. toolbelt/INDEX.md's Auto column
// reads it (go/internal/lintindex).
func Scripts() []string {
	var out []string
	seen := map[string]bool{}
	for _, list := range [][]member{perArtifact, perModule, {{script: "triage-console"}}} {
		for _, m := range list {
			if m.script != "" && !seen[m.script] {
				seen[m.script] = true
				out = append(out, m.script+".sh")
			}
		}
	}
	return out
}
