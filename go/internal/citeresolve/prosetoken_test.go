package citeresolve

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// cardRows runs kit-cite-resolve over a card of text (placed at rel under a temp dir, or at kit/<rel> when inKit)
// and returns its stdout rows and exit code under --strict.
func cardRows(t *testing.T, text string, inKit bool, rel string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	if inKit {
		dir = fixtureRoots(t).Kit
	}
	card := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(card), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(card, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if inKit {
		t.Cleanup(func() { _ = os.Remove(card) })
	}
	code, out, _ := run(t, rootArgs(t, "--strict", card)...)
	return code, out
}

// A prose claim that names a variable (`GARGS`) next to a line cite is checked for that token on the cited
// lines (give or take the anchor window): TOKEN_ABSENT when it is not there (#1500).
func TestAProseTokenNextToALineCiteMustBeOnTheLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, text, status, detail string
		code                       int
	}{
		{"the token is on the cited line", "The script sets `GARGS=(-Pa)` at `toolbelt/vars.sh:3`.\n", "RESOLVED", "", 0},
		{"the token is within the window", "The script sets `GARGS=(-Pa)` at `toolbelt/vars.sh:5`.\n", "RESOLVED", "", 0},
		{"the token is not near the line", "The script sets `GARGS=(-Pa)` at `toolbelt/vars.sh:9`.\n", "TOKEN_ABSENT", "GARGS", 1},
		{"a token named before an evidence tag", "The script sets `GARGS=(-Pa)` here [ev: toolbelt/vars.sh:9]\n", "TOKEN_ABSENT", "GARGS", 1},
		{"a token of another sentence is not read", "It sets `GARGS=1`. See `toolbelt/vars.sh:9`.\n", "RESOLVED", "", 0},
		{"a bare constant or a short or lowercase span is no claim", "It runs `echo`, `GARGS` and `L15` at `toolbelt/vars.sh:9`.\n", "RESOLVED", "", 0},
		{"a lowercase assignment is not read", "It sets `gargs=1` at `toolbelt/vars.sh:9`.\n", "RESOLVED", "", 0},
		{"a cite with no line is not checked", "It sets `GARGS=1` in `toolbelt/vars.sh`.\n", "RESOLVED", "", 0},
		{"a Java constant declaration is read", "Has `static final int MAX_RETRIES = 5` at `toolbelt/vars.sh:9`.\n",
			"TOKEN_ABSENT", "MAX_RETRIES", 1},
		{"a Java declaration on the line", "Has `static final String GARGS = \"a\"` at `toolbelt/vars.sh:3`.\n",
			"RESOLVED", "", 0},
		{"a spaced constant assignment is read", "Sets `MAX_RETRIES = 5` at `toolbelt/vars.sh:9`.\n",
			"TOKEN_ABSENT", "MAX_RETRIES", 1},
		{"a Kotlin val is read", "Has `val retryLimit: Int = 5` at `toolbelt/vars.sh:9`.\n",
			"TOKEN_ABSENT", "retryLimit", 1},
		{"a camelCase assignment is read", "Sets `retryLimit = 5` at `toolbelt/vars.sh:9`.\n",
			"TOKEN_ABSENT", "retryLimit", 1},
		{"a launcher cite stays STALE_LAUNCHER", "It sets `GARGS=1` at `toolbelt/launcher.sh:4`.\n", "STALE_LAUNCHER", "launcher", 1},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			code, out := cardRows(t, tt.text, false, "card.md")
			if code != tt.code || !strings.Contains(out, "\t"+tt.status+"\t") || !strings.Contains(out, tt.detail) {
				t.Errorf("exit %d, rows %q; want exit %d, status %s ~%q", code, out, tt.code, tt.status, tt.detail)
			}
		})
	}
}

// On a history card the same finding is drift, not a finding.
func TestAnAbsentProseTokenIsDriftOnAHistoryCard(t *testing.T) {
	t.Parallel()
	code, out := cardRows(t, "It sets `GARGS=1` at `toolbelt/vars.sh:9`.\n", true, "retros/2026-01-01-token-history.md")
	if code != 0 || !strings.Contains(out, "\tHISTORICAL_DRIFT\t") || !strings.Contains(out, "was TOKEN_ABSENT") {
		t.Errorf("exit %d, rows %q; want exit 0, HISTORICAL_DRIFT was TOKEN_ABSENT", code, out)
	}
}

// proseTokens reads the name a code span declares or assigns: an ALL-CAPS constant, a camelCase identifier, or a
// Java/Kotlin declaration (modifiers and a type before the name), never a comparison, a lambda or a lowercase word.
func TestProseTokensReadsJavaAndKotlinForms(t *testing.T) {
	t.Parallel()
	cases := []struct {
		span string
		want []string
	}{
		{"GARGS=(-Pa)", []string{"GARGS"}},
		{"MAX_RETRIES = 5", []string{"MAX_RETRIES"}},
		{"private static final int MAX_RETRIES = 5", []string{"MAX_RETRIES"}},
		{"public static final String NAME = \"x\"", []string{"NAME"}},
		{"static final Map<String, Integer> byName = new HashMap<>()", []string{"byName"}},
		{"private val retryLimit = 3", []string{"retryLimit"}},
		{"val retryLimit: Int = 3", []string{"retryLimit"}},
		{"const val MAX_RETRIES = 3", []string{"MAX_RETRIES"}},
		{"retryLimit = 3", []string{"retryLimit"}},
		{"retryLimit=3", []string{"retryLimit"}},
		{"gargs=1", nil},
		{"retryLimit == 3", nil},
		{"MAX_RETRIES == 3", nil},
		{"retryLimit => 3", nil},
		{"retryLimit != 3", nil},
		{"retryLimit >= 3", nil},
		{"final int i = 0", nil},
		{"x = 1", nil},
		{"ASYNC", nil},
		{"MAX_RETRIES", nil},
		{"BComponent.retryLimit", nil},
	}
	for _, tt := range cases {
		got := proseTokens("It has `"+tt.span+"` at `a.java:1`.", "`a.java:1`")
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("proseTokens(%q) = %v, want %v", tt.span, got, tt.want)
		}
	}
}
