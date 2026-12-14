package checkbatsskips

import (
	"reflect"
	"testing"
)

// TestStaticSkips pins what the static scan of a bats file reads: the quoted reason of a `skip "..."` or
// `skip '...'` command; a reason built from a variable or a substitution is unchecked; a comment, a
// `# skip` inside a string and a bare `skip` are not skips.
func TestStaticSkips(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, text string
		want       []StaticSkip
	}{
		{"double quotes", "@test \"a\" {\n  skip \"launcher not installed on this machine\"\n}\n",
			[]StaticSkip{{Line: 2, Reason: "launcher not installed on this machine", Checked: true}}},
		{"single quotes", "  skip 'no Chrome (set KIT_CHROME)'\n", []StaticSkip{{Line: 1, Reason: "no Chrome (set KIT_CHROME)", Checked: true}}},
		{"after a test and ||", "[ -f \"$X\" ] || skip \"x missing\"\ncommand -v node >/dev/null || skip 'node absent'\n",
			[]StaticSkip{{Line: 1, Reason: "x missing", Checked: true}, {Line: 2, Reason: "node absent", Checked: true}}},
		{"inside if and braces", "if [ -z \"$A\" ]; then skip \"a unset\"; fi\n{ skip \"b\"; }\n",
			[]StaticSkip{{Line: 1, Reason: "a unset", Checked: true}, {Line: 2, Reason: "b", Checked: true}}},
		{"a variable makes it unchecked", "skip \"no $TOOL here\"\nskip \"no `tool` here\"\nskip \"x\"$SUFFIX\n",
			[]StaticSkip{{Line: 1, Reason: "no $TOOL here"}, {Line: 2, Reason: "no `tool` here"}, {Line: 3, Reason: "x"}}},
		{"an escaped quote stays in the reason", "skip \"say \\\"hi\\\"\"\n", []StaticSkip{{Line: 1, Reason: "say \"hi\"", Checked: true}}},
		{"not skips", "# skip \"in a comment\"\n  # skip 'also'\nfake_bats 'ok 1 a # skip a reason'\nskip\nskipped \"x\"\nrun skip_it \"x\"\n", nil},
	}
	for _, c := range cases {
		if got := StaticSkips(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

// TestStaticSkipsUseTheTAPMatcher: a static reason is judged by the Allowlist the TAP check uses.
func TestStaticSkipsUseTheTAPMatcher(t *testing.T) {
	t.Parallel()
	allow, fault := ParseAllowlist("^launcher not installed on this machine$\n")
	if fault != "" {
		t.Fatal(fault)
	}
	for _, c := range []struct {
		reason string
		want   bool
	}{{"launcher not installed on this machine", true}, {"launcher not installed on this machine!", false}} {
		if got := allow.Allows(StaticSkips("skip \"" + c.reason + "\"\n")[0].Reason); got != c.want {
			t.Errorf("%q allowed = %v, want %v", c.reason, got, c.want)
		}
	}
}

// TestStaticSkipsKeepAnApostropheInADoubleQuotedReason: the quote character is the one that opened it.
func TestStaticSkipsKeepAnApostropheInADoubleQuotedReason(t *testing.T) {
	t.Parallel()
	want := []StaticSkip{{Line: 1, Reason: "don't run here", Checked: true}}
	if got := StaticSkips("skip \"don't run here\"\n"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}
