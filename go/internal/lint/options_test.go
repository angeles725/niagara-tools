package lint

import "testing"

func TestRowStatus(t *testing.T) {
	f := Finding{Rule: "lint-w", Severity: Warn, Status: "STALE", Path: "docs/m.md", Line: 4, Msg: "slot x: gone"}
	if got, want := f.Row(), "STALE  lint-w  docs/m.md:4  slot x: gone"; got != want {
		t.Errorf("Row() = %q, want %q", got, want)
	}
}

// configuredRoot is a RootRule and a Configurer: it reports the last --bog value it was configured with as a
// STALE row (a Warn), then fails with a RowError when that value is "broken".
type configuredRoot struct{ bog string }

func (*configuredRoot) ID() string         { return "lint-w" }
func (*configuredRoot) Severity() Severity { return Fail }
func (r *configuredRoot) Configure(a Args) (Configured, error) {
	c := &configuredRoot{}
	c.bog = a.Last("--bog")
	return c, nil
}
func (r *configuredRoot) CheckRoot(root string) ([]Finding, error) {
	out := []Finding{{Path: root, Msg: "bog=" + r.bog, Severity: Warn, Status: "STALE"}}
	if r.bog == "broken" {
		return out, &RowError{Row: "lint-w  ERROR  " + root + "  broken bog"}
	}
	return out, nil
}

// TestCommandValuedRootRule: a RootRule run alone with value options gets its option values through Configure; a
// Status row counts as its severity (exit 1 only under --strict); a RowError prints on stdout after the rows,
// exit 3. In a rule list no option is parsed.
func TestCommandValuedRootRule(t *testing.T) {
	dir := t.TempDir()
	sp := Spec{Root: &configuredRoot{}, Usage: "usage: lint-w.sh <root>", Options: []string{"--bog"}}
	main := Command(sp, rootSpec(rootFake{seen: new([]string)}))
	for _, tc := range []struct {
		args     []string
		code     int
		out, err string
	}{
		{[]string{"lint-w", dir, "--bog", "a", "--bog", "b"}, 0, "STALE  lint-w  " + dir + ": bog=b\n", ""},
		{[]string{"lint-w", "--strict", dir}, 1, "STALE  lint-w  " + dir + ": bog=\n", ""},
		{[]string{"lint-w", dir, "--bog", "broken"}, 3, "STALE  lint-w  " + dir + ": bog=broken\nlint-w  ERROR  " + dir + "  broken bog\n", ""},
		{[]string{"lint-w", dir, "--nope"}, 3, "", "lint-w: unknown option: --nope\nusage: lint-w.sh <root>\n"},
		{[]string{"lint-w,lint-r", dir}, 1, "STALE  lint-w  " + dir + ": bog=\nFAIL  lint-r  " + dir + ": root seen\n", ""},
		{[]string{"lint-w,lint-r", dir, "--bog", "b"}, 3, "", "n4lint: unknown option: --bog\n" + usage + "\n"},
	} {
		s, o, e := stdio()
		if code := main(tc.args, s); code != tc.code || o.String() != tc.out || e.String() != tc.err {
			t.Errorf("%q: exit %d out %q err %q, want %d, %q and %q", tc.args, code, o, e, tc.code, tc.out, tc.err)
		}
	}
}

// TestConfigureNeverMutatesTheRegisteredRule: Configure returns a configured copy, so in one process a
// configured run leaves no option value behind: the next run of the same Command, alone without the option
// or in a rule list (where Configure is not called), sees none.
func TestConfigureNeverMutatesTheRegisteredRule(t *testing.T) {
	dir := t.TempDir()
	sp := Spec{Root: &configuredRoot{}, Usage: "usage: lint-w.sh <root>", Options: []string{"--bog"}}
	main := Command(sp, rootSpec(rootFake{seen: new([]string)}))
	for _, tc := range []struct {
		args []string
		out  string
	}{
		{[]string{"lint-w", dir, "--bog", "x"}, "STALE  lint-w  " + dir + ": bog=x\n"},
		{[]string{"lint-w,lint-r", dir}, "STALE  lint-w  " + dir + ": bog=\nFAIL  lint-r  " + dir + ": root seen\n"},
		{[]string{"lint-w", dir}, "STALE  lint-w  " + dir + ": bog=\n"},
	} {
		s, o, _ := stdio()
		if main(tc.args, s); o.String() != tc.out {
			t.Errorf("%q: out %q, want %q", tc.args, o, tc.out)
		}
	}
}
