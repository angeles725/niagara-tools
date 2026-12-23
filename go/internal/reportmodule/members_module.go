package reportmodule

// perModule is every once-per-module step on the module root, in report order (the bash §8-§13).
var perModule = []member{
	{script: "lint-agent-on-shape", in: inArtifact, f: failOnly, v: rows},
	{script: "lint-agent-on-include-sync", in: inArtifact, f: failOnly, v: rows},
	{script: "lint-uberjar-api-conflict", in: inArtifact, f: filter{sel: "WARN", mode: base}},
	{script: "lint-structure", in: inArtifact, f: filter{sel: "FAIL|WARN|INFO"}, v: failRows}, // INFO: a declared empty part (#1744)
	{script: "lint-module-map", in: inArtifact, f: filter{sel: "FAIL|WARN", mode: base}, v: failRows},
	{special: (*report).modularity},
	{script: "lint-write-path", special: (*report).writePath},
	{script: "lint-bundled-jar-class-version", in: inArtifact, f: filter{sel: "FAIL", mode: base}, v: rows},
	// issue #1581: the built jars' embedded libraries (Java 9+ bytecode FAILs; a missing licence and an unrelocated
	// common library WARN); a module with no built jar under build/libs SKIPs, never an env fault, and neither does a
	// built jar that is not a zip (the floor stays INCOMPLETE on its own SKIP rows, never an ERROR that hides them).
	// Mutation: RM-third-party-jar-nosource -- dropping noSource turns an unbuilt module into an env fault
	// Mutation: RM-third-party-jar-unreadable -- dropping unreadable turns a jar that is not a zip into an env fault
	{script: "lint-third-party-jar", in: inArtifact, f: filter{sel: "FAIL|WARN", mode: whole}, v: failRows, noSource: "no *.jar found", unreadable: "not a valid zip file"},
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
	// issue #1574: code that breaks when the Niagara release leaves Java 8 (Security Manager, JDK internals, reflection,
	// removed Java EE, Thread.stop, finalizers, -source 8): WARN rows and one ADVISORY summary row, no verdict row.
	{script: "lint-migration-readiness", in: inArtifact, f: filter{sel: "WARN|ADVISORY"},
		noSource: "no *.java and no build file under the root"},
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
