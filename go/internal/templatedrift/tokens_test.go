package templatedrift

import (
	"reflect"
	"testing"
)

func TestTokenizeDropsCommentsAndFoldsLiterals(t *testing.T) {
	src := "a.b(\"x\\\"y\", 'c') // note \"q\"\n/* c ( */ if (x == null || !y) { z = 1; }\n"
	want := []string{"a", ".", "b", "(", tokString, ",", tokChar, ")", "if", "(", "x", "==", "null", "||", "!", "y",
		")", "{", "z", "=", "1", ";", "}"}
	if got := tokenize(src); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestPatternMatchesOneContiguousRunAndWildcardTakesOneToken(t *testing.T) {
	tokens := tokenize("static String line(String name) { return 1; }")
	for p, want := range map[string]bool{
		"static String line ( String * ) {": true,
		"line ( String * * ) {":             false, // one token only
		"String name ) return":              false, // not contiguous
		"":                                  false,
	} {
		if got := pat(p).in(tokens); got != want {
			t.Errorf("%q: got %v, want %v", p, got, want)
		}
	}
}

// Every fix of the table is judged against its own old, current and shared patterns only: a table whose old and
// current patterns can both match one class would report a fixed copy as behind.
func TestEveryFixSeparatesItsShapes(t *testing.T) {
	for _, f := range fixes() {
		if len(f.locate) == 0 || len(f.current) == 0 || f.id == "" || f.missing == "" {
			t.Errorf("%s: incomplete row", f.id)
		}
		for _, cur := range f.current {
			if anyIn(f.old, []string(cur)) {
				t.Errorf("%s: a current pattern %v also matches an old one", f.id, cur)
			}
		}
	}
}

// The per-user lookup of the first screen also came in two other spellings, in copies of an older login module.
func TestPerUserLookupVariantsAreOld(t *testing.T) {
	var first fix
	for _, f := range fixes() {
		if f.id == "login-first-screen" {
			first = f
		}
	}
	for _, body := range []string{
		".digest(scheme != null && scheme.getType().equals(T))",
		".digest(LoginView.speaksPassword(scheme != null, d))",
		".digest(scheme == null || scheme.getType().equals(T))",
	} {
		if got := first.judge(tokenize("static void pointAtDashboard(R r) {} " + body)); got != shapeOld {
			t.Errorf("%s: judged %s", body, got)
		}
	}
	current := tokenize("static void pointAtDashboard(R r) {} SchemeChoice.apply(i, s, d)")
	if got := first.judge(current); got != shapeCurrent {
		t.Errorf("the schemes-based call judged %s", got)
	}
}
