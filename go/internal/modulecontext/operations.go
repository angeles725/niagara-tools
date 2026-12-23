package modulecontext

import (
	"regexp"
	"slices"
	"strings"
)

// The tracked operational sources: the offline 4.15 check, the station gates, the timing runner, the historical
// build record and the build-verify card. No key, profile, password, store or .env file is ever on the allowlist.
const (
	gradle415  = "n4-platform/docs/GRADLE-415.md"
	gates      = "n4-platform/docs/NEXT-GATES.md"
	timing     = "n4-platform/docs/PURE-TIMING.md"
	buildState = "build-n4-module-kit/BUILD-STATE.src.md"
	verifyCard = "build-n4-module-kit/build-verify.md"
)

// historicalSigner is the past signer the build record names; it is shown only to a request that names it.
const historicalSigner = "angeles"

// topic is one operational request: the literal phrases that name it (Spanish and English, folded; "<4.15>" is
// 4.15 or a 4.15.x version), the evidence it needs in priority order, what stays unknown and its lead: the needs a
// request naming two or more topics (or the signer) takes before any secondary evidence.
type topic struct {
	id       string
	phrases  [][]string
	needs    []string
	unknowns []string
	lead     []string
}

var topics = []topic{
	{"build-4.15", [][]string{{"compila", "para", "niagara", "<4.15>"}, {"compilar", "para", "niagara", "<4.15>"},
		{"build", "for", "niagara", "<4.15>"}, {"compile", "for", "niagara", "<4.15>"}},
		[]string{"limits-415", "toolchain-415", "distribution-415", "isolation-415"}, []string{"target-patch", "module"},
		[]string{"limits-415"}},
	{"sign-angeles", [][]string{{"firma", "con", "angeles"}, {"firmalo", "con", "angeles"}, {"sign", "with", "angeles"},
		{"sign", "it", "with", "angeles"}},
		[]string{"approved-signer", "signing-properties", "expected-signer", "signer-history", "signer-negative-control"},
		[]string{"approved-signer", "signing-profile"}, []string{"approved-signer", "signing-properties", "expected-signer"}},
	{"install-test-station", [][]string{{"instalalo", "en", "la", "estacion", "de", "pruebas"},
		{"instala", "en", "la", "estacion", "de", "pruebas"}, {"install", "it", "on", "the", "test", "station"},
		{"install", "on", "the", "test", "station"}},
		[]string{"test-window", "mcp-n4", "install-order", "console"}, []string{"test-station", "test-window", "backup", "authorization"},
		[]string{"test-window", "install-order"}},
	{"check-works", [][]string{{"comprueba", "que", "funciona"}, {"check", "that", "it", "works"}, {"verify", "that", "it", "works"}},
		[]string{"verify-gate", "expected-signer", "mcp-n4", "install-order"}, []string{"test-station", "authorization"},
		[]string{"verify-gate", "expected-signer"}},
	{"investigate-failure", [][]string{{"investiga", "por", "que", "falla"}, {"investigate", "why", "it", "fails"}},
		[]string{"failure-triage", "stop-on-mismatch"}, []string{"failing-command", "failure-log"}, []string{"failure-triage"}},
	{"optimize-build", [][]string{{"optimiza", "la", "compilacion"}, {"optimize", "the", "build"}, {"optimise", "the", "build"},
		{"optimize", "the", "compilation"}},
		[]string{"single-probe", "timing-limits", "not-speed-trial"}, []string{"baseline-measurement"}, []string{"not-speed-trial"}},
}

var opsNeeds = map[string]need{
	"limits-415":              {"limits-415", gradle415, "**The wrapper, vendor plugins, Slot-o-Matic and rt compiler worked", 1},
	"toolchain-415":           {"toolchain-415", gradle415, "Seed the lab wrapper cache with the unpacked Gradle 7.6", 1},
	"distribution-415":        {"distribution-415", gradle415, "Mount only the lab distribution subset", 1},
	"isolation-415":           {"isolation-415", gradle415, "Use a disposable export under `n4-platform/.lab/`", 1},
	"not-speed-trial":         {"not-speed-trial", gradle415, "This is not a speed trial.", 1},
	"signer-negative-control": {"signer-negative-control", gradle415, "**Separate negative control:**", 1},
	"signer-history":          {"signer-history", buildState, "angelessigner (ANGELESS)", 1},
	"signing-properties":      {"signing-properties", verifyCard, "Pass the two properties through `build.sh`", 2},
	"failure-triage":          {"failure-triage", gates, "Reproduce the failing step offline before assigning a cause.", 1},
	"expected-signer":         {"expected-signer", verifyCard, "--expected-signer <alias> <jar>`", 1},
	"approved-signer":         {"approved-signer", gates, "1. Re-export the complete fixture", 1},
	"verify-gate":             {"verify-gate", gates, "2. Keep `allowDefaultProfile=false`", 1},
	"stop-on-mismatch":        {"stop-on-mismatch", gates, "3. Stop on any mismatch", 1},
	"test-window":             {"test-window", gates, "Before a live test, confirm an explicit test window", 1},
	"console":                 {"console", gates, "Use the distribution's `bin/console.exe`", 1},
	"mcp-n4":                  {"mcp-n4", gates, "Prefer the operator's registered MCP-N4 test connection", 1},
	"install-order":           {"install-order", gates, "Installation requires its own authorization", 1},
	"single-probe":            {"single-probe", timing, "## `--single-probe`", 1},
	"timing-limits":           {"timing-limits", timing, "## Limits", 1},
}

// opsConstraints hold for every operational request, whatever the budget.
var opsConstraints = []constraint{
	{"no-secrets", "No key, password, signing profile, store or .env file enters the context, the lab or a report; the selector reads none and runs no command.", gates, "No keys, passwords, profile contents or signing stores belong in the lab or in reports"},
	{"history-not-authority", "A historical signer or build record is neither current nor an authorization to act; the operator names the approved signer and profile through the protected build process.", gates, "The operator must identify an approved signer and profile through the protected build process"},
	{"live-separate", "Live work is a separate decision: no installation, station command or restart follows from this selection.", gates, "## Live work is a separate decision"},
}

// Treat decomposed Spanish accents like their precomposed forms for routing
// and signer filtering. Never modify quoted excerpts or their byte counts.
func operationText(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\u0301', '\u0303':
			return -1
		case '\u00a0', '\u202f':
			return ' '
		}
		return r
	}, text)
}

// Topics returns the operational topics a request names, in table order. Only the literal phrases match, so another
// version (4.14, 4.150) or another signer never routes. A phrase right after no, nunca, not, never or don't, with no
// punctuation between, is negated and skipped; no other negation is understood.
func Topics(text string) []string {
	var w []string
	var brk []bool // brk[i]: punctuation separates w[i-1] and w[i]
	cut := false
	for _, t := range token.FindAllString(fold(operationText(text)), -1) {
		if word := strings.Trim(t, "."); isWordRune(t[0]) && word != "" {
			w, brk, cut = append(w, word), append(brk, cut || t[0] == '.'), strings.HasSuffix(t, ".")
		} else {
			cut = true // punctuation, or dots alone
		}
	}
	var out []string
	for _, tp := range topics {
		if slices.ContainsFunc(tp.phrases, func(p []string) bool { return holds(w, brk, p) }) {
			out = append(out, tp.id)
		}
	}
	return out
}

// token is a run of letters, digits and dots (a word) or one punctuation character.
var token = regexp.MustCompile(`[a-z0-9.]+|[^a-z0-9.\s]`)

func isWordRune(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' }

// holds reports whether w contains phrase as consecutive words that are not immediately negated.
func holds(w []string, brk []bool, phrase []string) bool {
	for i := 0; i+len(phrase) <= len(w); i++ {
		if matchAt(w[i:], phrase) && !negated(w, brk, i) {
			return true
		}
	}
	return false
}

func negated(w []string, brk []bool, i int) bool {
	if i == 0 || brk[i] {
		return false
	}
	switch w[i-1] {
	case "no", "nunca", "not", "never", "dont":
		return true
	}
	return w[i-1] == "t" && i > 1 && w[i-2] == "don" // don't: the apostrophe splits it
}

// namesSigner reports whether an excerpt names the historical signer or its alias, accents folded: a word holding
// "angeles" (Ángeles, angelessigner, ANGELESS), but not the place name Los Angeles.
func namesSigner(excerpt string) bool {
	w := words(operationText(excerpt))
	for i, x := range w {
		if strings.Contains(x, historicalSigner) && (x != historicalSigner || i == 0 || w[i-1] != "los") {
			return true
		}
	}
	return false
}

var version415 = regexp.MustCompile(`^4\.15(\.[0-9]+){0,2}$`)

func matchAt(w, phrase []string) bool {
	for j, p := range phrase {
		if p == w[j] || (p == "<4.15>" && version415.MatchString(w[j])) {
			continue
		}
		return false
	}
	return true
}

// operations returns the needs, leads and unknowns of ts, without duplicates. Leads apply to two or more topics or to
// the signer (whose lead is its head): they come first, and a secondary waits for them on a short budget.
func operations(ts []string) (ids, leads, unknowns []string) {
	for _, tp := range topics {
		if slices.Contains(ts, tp.id) && (len(ts) > 1 || tp.id == "sign-angeles") {
			for _, id := range tp.lead {
				leads = appendOnce(leads, id)
			}
		}
	}
	ids = slices.Clone(leads)
	for _, tp := range topics {
		if slices.Contains(ts, tp.id) {
			for _, id := range tp.needs {
				ids = appendOnce(ids, id)
			}
			for _, u := range tp.unknowns {
				unknowns = appendOnce(unknowns, u)
			}
		}
	}
	return ids, leads, unknowns
}
