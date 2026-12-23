package n4kit

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/modulecontext"
)

// Synthetic copies of the operational sources, each holding the anchors the selector cites.
var opsFiles = map[string]string{
	"n4-platform/docs/GRADLE-415.md": "# Niagara 4.15.6.20: offline fixture checks\n\n" +
		"**The wrapper, vendor plugins, Slot-o-Matic and rt compiler worked. No signed module was built.**\n\n" +
		"**Separate negative control:** the historical record names `angelessigner`; a missing profile failed the jar.\n\n" +
		"## Inputs and isolation\n- Use a disposable export under `n4-platform/.lab/` with Java 8 and two workers.\n" +
		"- Mount only the lab distribution subset read-only: 4.15.6.20.\n" +
		"- Seed the lab wrapper cache with the unpacked Gradle 7.6 binary distribution. Specify `-PniagaraPluginVersion=7.6.22`.\n" +
		"## Timeout follow-up\nThis is not a speed trial.\n",
	"n4-platform/docs/NEXT-GATES.md": "# Evidence required before a station test\n## Package first\n" +
		"1. Re-export the complete fixture. The operator must identify an approved signer and profile through the protected build process. No keys, passwords, profile contents or signing stores belong in the lab or in reports.\n" +
		"Reproduce the failing step offline before assigning a cause.\n" +
		"2. Keep `allowDefaultProfile=false`. Build rt and ux and confirm the expected public signer.\n3. Stop on any mismatch.\n" +
		"## Live work is a separate decision\n- Before a live test, confirm an explicit test window and a restorable backup.\n" +
		"- Use the distribution's `bin/console.exe` when authorized.\n- Prefer the operator's registered MCP-N4 test connection.\n" +
		"- Installation requires its own authorization. Verify health afterwards.\n",
	"n4-platform/docs/PURE-TIMING.md":        "# Timing\n## `--single-probe`: one `javac -version` per build\n- one probe.\n## Limits\n- no benchmark.\n",
	"build-n4-module-kit/BUILD-STATE.src.md": "# State\nsigned: yes                         # angelessigner (ANGELESS); jarsigner verifies both jars\n",
	"build-n4-module-kit/build-verify.md": "# Verify\nrun `verify-module.sh --src <MOD dir> --expected-signer <alias> <jar>` first.\n" +
		"- with no properties, configure passes and `:<MOD>-rt:jar` FAILS\n  (\"signingAwareArchive.aliases\" unset, exit 30).\n" +
		"  Pass the two properties through `build.sh` as `--gradle-prop niagaraSigningAlias=<alias> --gradle-prop\n" +
		"  niagaraSigningProfile=<path>` (repeatable).\n",
}

func fixtureText(src string) string {
	if s, ok := fixFiles[src]; ok {
		return s
	}
	return opsFiles[src]
}

func allFiles(extra map[string]string) map[string]string {
	all := map[string]string{}
	for _, m := range []map[string]string{fixFiles, opsFiles, extra} {
		for k, v := range m {
			all[k] = v
		}
	}
	return all
}

// countLookup counts corpus queries: only a dashboard request may make one.
type countLookup struct{ n *int }

func (c countLookup) Lookup(string) modulecontext.Answer {
	*c.n++
	return modulecontext.Answer{Status: modulecontext.Miss}
}

func ids(cs []ctxCite) string {
	var l []string
	for _, c := range cs {
		l = append(l, c.ID)
	}
	return strings.Join(l, ",")
}

const opsConstraints = "read-only,no-inference,reuse-first,no-secrets,history-not-authority,live-separate"

func TestContextJSONRoutesTheSixOperationRequests(t *testing.T) {
	cases := []struct{ es, en, topic, needs string }{
		{"Compila para Niagara 4.15", "Build for Niagara 4.15.", "build-4.15", "limits-415,toolchain-415,distribution-415,isolation-415"},
		{"Firma con Ángeles", "Sign it with Angeles.", "sign-angeles", "approved-signer,signing-properties,expected-signer,signer-history,signer-negative-control"},
		{"Instálalo en la estación de pruebas", "Install it on the test station.", "install-test-station", "test-window,mcp-n4,install-order,console"},
		{"Comprueba que funciona", "Check that it works.", "check-works", "verify-gate,expected-signer,mcp-n4,install-order"},
		{"Investiga por qué falla", "Investigate why it fails.", "investigate-failure", "failure-triage,stop-on-mismatch"},
		{"Optimiza la compilación", "Optimize the build.", "optimize-build", "single-probe,timing-limits,not-speed-trial"},
	}
	for _, tc := range cases {
		for _, req := range []string{tc.es, tc.en} {
			repo, kit := ctxRepo(t, allFiles(nil))
			n := 0
			code, r, errs := ctxCall(t, repo, kit, countLookup{&n}, req)
			if code != 0 || errs != "" || r.Status != "selected" || r.Intent == nil || *r.Intent != "operations" ||
				strings.Join(r.Topics, ",") != tc.topic || needsOf(r.Evidence) != tc.needs || ids(r.Constraints) != opsConstraints ||
				len(r.Exclusions) != 0 || contains(r.Unknowns, "ui-profile") || contains(r.Unknowns, "operator-writes") ||
				n != 0 || r.Corpus.Status != "not_queried" || len(r.Omissions) != 0 || !r.Complete {
				t.Errorf("%q: code %d stderr %q %+v (lookups %d)", req, code, errs, r, n)
			}
			cited(t, r.Evidence)
			cited(t, r.Constraints)
			if tc.topic != "sign-angeles" && strings.Contains(strings.ToLower(asJSON(t, r)), "angeles") {
				t.Errorf("%q: a request that does not name the signer sees it: %+v", req, r.Evidence)
			}
		}
	}
}

func TestContextJSONCombinesBuildAngelesSigningAndDashboardControls(t *testing.T) {
	repo, kit := ctxRepo(t, allFiles(map[string]string{".env": "CANARY_SECRET=1", "signing/ANGELESS.p12": "CANARY_SECRET"}))
	code, r, _ := ctxCall(t, repo, kit, nil, "Compila para Niagara 4.15 y firma con Ángeles.")
	if len(r.Evidence) != 9 {
		t.Fatalf("build+sign: code %d %+v", code, r)
	}
	hist := r.Evidence[7]
	if code != 0 || strings.Join(r.Topics, ",") != "build-4.15,sign-angeles" || ids(r.Constraints) != opsConstraints ||
		needsOf(r.Evidence) != "limits-415,approved-signer,signing-properties,expected-signer,toolchain-415,distribution-415,isolation-415,signer-history,signer-negative-control" ||
		hist.Grade != "historical" || !strings.Contains(hist.Excerpt, "angelessigner (ANGELESS)") ||
		!strings.Contains(r.Evidence[2].Excerpt, "niagaraSigningAlias") || !strings.Contains(r.Evidence[2].Excerpt, "niagaraSigningProfile") ||
		!contains(r.Unknowns, "approved-signer") || strings.Contains(asJSON(t, r), "CANARY") {
		t.Errorf("build+sign: code %d %+v", code, r)
	}
	cited(t, r.Evidence)
	n := 0
	code, r, _ = ctxCall(t, repo, kit, countLookup{&n}, "Necesito un módulo de dashboard. Solo PX. Compila para Niagara 4.15.")
	if code != 0 || *r.Intent != "dashboard" || strings.Join(r.Controls, ",") != "px-only" || len(r.Exclusions) != 5 ||
		needsOf(r.Evidence) != "px-rules,checks,limits-415,toolchain-415,distribution-415,isolation-415" || n != 1 ||
		ids(r.Constraints) != "read-only,no-inference,facade-no-logic,reuse-first,no-secrets,history-not-authority,live-separate" ||
		strings.Join(r.Topics, ",") != "build-4.15" || strings.Contains(strings.ToLower(asJSON(t, r)), "angeles") {
		t.Errorf("dashboard+build: code %d %+v (lookups %d)", code, r, n)
	}
}

func TestContextJSONKeepsHistoryNotAuthorityOnAShortBudget(t *testing.T) {
	repo, kit := ctxRepo(t, allFiles(nil))
	code, r, _ := ctxCall(t, repo, kit, nil, "--budget", "40", "Firma con Ángeles.")
	if code != 3 || r.Status != "insufficient_budget" || len(r.Evidence) != 0 || ids(r.Constraints) != opsConstraints ||
		len(r.Omissions) != 5 || r.Omissions[0].Reason != "budget" {
		t.Errorf("code %d %+v", code, r)
	}
}

func TestContextJSONOperationsStayNarrow(t *testing.T) {
	for _, req := range []string{"Compila para Niagara 4.14.", "Build for Niagara 4.150", "Build for Niagara 4.15.other", "Firma con Pedro.", "Sign with Angela.",
		"Optimiza la cafetera.", "Compila para Niagara 4.1"} {
		repo, kit := ctxRepo(t, allFiles(nil))
		code, r, errs := ctxCall(t, repo, kit, nil, req)
		if code != 3 || r.Status != "unrouted" || r.Intent != nil || len(r.Topics) != 0 || len(r.Evidence) != 0 ||
			strings.Contains(strings.ToLower(asJSON(t, r)), "angelessigner") ||
			errs != "n4kit: --context-json: no supported intent (supported: dashboard and the operation requests in --help)\n" {
			t.Errorf("%q: code %d stderr %q %+v", req, code, errs, r)
		}
	}
}

func TestContextJSONWithholdsTheHistoricalSignerFromOtherRequests(t *testing.T) {
	leak := allFiles(nil)
	leak["n4-platform/docs/GRADLE-415.md"] = strings.Replace(leak["n4-platform/docs/GRADLE-415.md"],
		"Specify `-PniagaraPluginVersion=7.6.22`.", "Specify `-PniagaraPluginVersion=7.6.22` (signed by angelessigner).", 1)
	repo, kit := ctxRepo(t, leak)
	code, r, _ := ctxCall(t, repo, kit, nil, "Build for Niagara 4.15.")
	if code != 0 || len(r.Omissions) != 1 || r.Omissions[0].Need != "toolchain-415" || r.Omissions[0].Reason != "withheld" ||
		r.Complete || strings.Contains(strings.ToLower(asJSON(t, r)), "angeles") {
		t.Errorf("code %d %+v", code, r)
	}
}

func TestContextJSONWithholdsTheAccentedSignerAndAliasButNotLosAngeles(t *testing.T) {
	for _, name := range []string{"Ángeles", "A\u0301ngeles"} {
		t.Run(name, func(t *testing.T) {
			files := allFiles(map[string]string{"build-n4-module-kit/types/dashboard.md": strings.Replace(fixDash,
				"no control logic.", "no control logic. Sites: Los Angeles, LOS ÁNGELES.", 1)})
			g := files["n4-platform/docs/GRADLE-415.md"]
			g = strings.Replace(g, "Specify `-PniagaraPluginVersion=7.6.22`.", "Specify `-PniagaraPluginVersion=7.6.22` (firmado por "+name+").", 1)
			files["n4-platform/docs/GRADLE-415.md"] = strings.Replace(g, "read-only: 4.15.6.20.", "read-only: 4.15.6.20 (store ANGELESS).", 1)
			repo, kit := ctxRepo(t, files)
			code, r, _ := ctxCall(t, repo, kit, nil, "Build for Niagara 4.15.")
			if code != 0 || needsOf(r.Evidence) != "limits-415,isolation-415" || len(r.Omissions) != 2 ||
				r.Omissions[0].Reason != "withheld" || r.Omissions[1].Reason != "withheld" || strings.Contains(strings.ToLower(asJSON(t, r)), "ngeles") {
				t.Errorf("build: code %d %+v", code, r)
			}
			code, r, _ = ctxCall(t, repo, kit, nil, "Firma con "+name+" y compila para Niagara 4.15.")
			if code != 0 || len(r.Omissions) != 0 || !strings.Contains(asJSON(t, r), "firmado por "+name+"") || !strings.Contains(asJSON(t, r), "ANGELESS") {
				t.Errorf("sign: code %d %+v", code, r)
			}
			code, r, _ = ctxCall(t, repo, kit, nil, "I need a dashboard module.")
			if code != 0 || len(r.Omissions) != 0 || !strings.Contains(r.Evidence[0].Excerpt, "Los Angeles, LOS ÁNGELES") {
				t.Errorf("dashboard: code %d %+v", code, r)
			}
		})
	}
}

func TestContextJSONDropsAnImmediatelyNegatedOperation(t *testing.T) {
	repo, kit := ctxRepo(t, allFiles(nil))
	for _, req := range []string{"No\u00a0compila para Niagara 4.15", "No compila para Niagara 4.15", "No firmes con Ángeles", "No firma con Ángeles.", "Do not sign with Angeles",
		"Don't sign it with Angeles.", "Never build for Niagara 4.15", "Nunca compila para Niagara 4.15.1"} {
		code, r, errs := ctxCall(t, repo, kit, nil, req)
		if code != 3 || r.Status != "unrouted" || len(r.Topics) != 0 || strings.Contains(strings.ToLower(asJSON(t, r)), "angelessigner") ||
			errs != "n4kit: --context-json: no supported intent (supported: dashboard and the operation requests in --help)\n" {
			t.Errorf("%q: code %d stderr %q %+v", req, code, errs, r)
		}
	}
	for req, want := range map[string]string{"Do not sign with Angeles. Build for Niagara 4.15": "build-4.15",
		"No firma con Ángeles; compila para Niagara 4.15.": "build-4.15", "No. Compila para Niagara 4.15": "build-4.15",
		"No, sign it with Angeles.": "sign-angeles", "Don't sign with Angeles, investigate why it fails": "investigate-failure"} {
		code, r, _ := ctxCall(t, repo, kit, nil, req)
		if code != 0 || strings.Join(r.Topics, ",") != want || ids(r.Constraints) != opsConstraints ||
			want != "sign-angeles" && strings.Contains(strings.ToLower(asJSON(t, r)), "angeles") {
			t.Errorf("%q: code %d %+v", req, code, r)
		}
	}
}

// budgetCall runs contextJSON with a budget whose digits may appear in the output (ctxCall rejects an echo).
func budgetCall(t *testing.T, repo, kit string, budget int, req string) (int, ctxOut) {
	t.Helper()
	var out, errb bytes.Buffer
	code := contextJSON([]string{"--budget", strconv.Itoa(budget), req}, cli.Stdio{Out: &out, Err: &errb,
		Getenv: func(n string) string { return map[string]string{RootEnv: kit}[n] }}, nil)
	var r ctxOut
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%q: %v", req, err)
	}
	return code, r
}

func TestContextJSONKeepsGatesBeforeSecondaryEvidenceOnAShortBudget(t *testing.T) {
	repo, kit := ctxRepo(t, allFiles(nil))
	cases := []struct{ req, order string }{
		{"Compila para Niagara 4.15, firma con Ángeles, instálalo en la estación de pruebas y comprueba que funciona.",
			"limits-415,approved-signer,signing-properties,expected-signer,test-window,install-order,verify-gate|" +
				"toolchain-415,distribution-415,isolation-415,signer-history,signer-negative-control,mcp-n4,console"},
		{"Firma con Ángeles.", "approved-signer,signing-properties,expected-signer|signer-history,signer-negative-control"},
	}
	for _, tc := range cases {
		lead, rest, _ := strings.Cut(tc.order, "|")
		code, full := budgetCall(t, repo, kit, modulecontext.MaxBudget, tc.req)
		if code != 0 || needsOf(full.Evidence) != lead+","+rest || !full.Complete || ids(full.Constraints) != opsConstraints {
			t.Fatalf("%q full: code %d %+v", tc.req, code, full)
		}
		budget := 0
		for _, c := range full.Constraints {
			budget += len(c.Text)
		}
		for _, p := range full.Evidence[:strings.Count(lead, ",")+1] {
			budget += p.Bytes
		}
		last := lead[strings.LastIndex(lead, ",")+1:]
		// One byte less cuts the last lead, and a smaller secondary excerpt then waits instead of taking its place.
		for _, cut := range []struct {
			budget              int
			evidence, omissions string
		}{{budget, lead, rest}, {budget - 1, strings.TrimSuffix(lead, ","+last), last + "," + rest}} {
			code, r := budgetCall(t, repo, kit, cut.budget, tc.req)
			var omitted []string
			for _, o := range r.Omissions {
				if o.Reason == "budget" {
					omitted = append(omitted, o.Need)
				}
			}
			if code != 0 || r.Status != "selected" || needsOf(r.Evidence) != cut.evidence || strings.Join(omitted, ",") != cut.omissions ||
				len(r.Omissions) != len(omitted) || !r.Truncated || r.Complete || ids(r.Constraints) != opsConstraints {
				t.Errorf("%q budget %d: code %d %+v", tc.req, cut.budget, code, r)
			}
		}
	}
}
