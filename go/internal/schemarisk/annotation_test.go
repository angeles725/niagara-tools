package schemarisk

import "testing"

// TestParenInLiteralOrComment: two equal trees are SAFE whatever parentheses their literals and comments
// hold, a commented-out annotation is no slot, and a change after such a slot is still classified.
func TestParenInLiteralOrComment(t *testing.T) {
	t.Parallel()
	const xml = "<types>\n  <type class=\"p.BPan\" name=\"Pan\"/>\n</types>\n"
	paren := "@NiagaraProperty(name=\"label\", type=\"String\", defaultValue=\"Mode (\") // (\n"
	dead := "/*\n@NiagaraProperty(name=\"gone\", type=\"int\")\n*/\n"
	before := snapshot(t, xml, paren+dead+"@NiagaraProperty(name=\"sp\", type=\"double\")\n")
	after := snapshot(t, xml, paren+"@NiagaraProperty(name=\"sp\", type=\"int\")\n")
	for _, tc := range []struct {
		a, b, out string
		code      int
	}{
		{before, before, "verdict=SAFE\n", 0},
		{before, after, "OUTAGE  retype_simple  Pan.sp: " + lookup("retype_simple").Evidence + " (" + lookup("retype_simple").Note + ")\nverdict=OUTAGE\n", 2},
	} {
		if code, out, errs := run(tc.a, tc.b); code != tc.code || out != tc.out || errs != "" {
			t.Errorf("exit %d out %q err %q, want %d, %q", code, out, errs, tc.code, tc.out)
		}
	}
}
