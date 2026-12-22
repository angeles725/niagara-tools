package lint

import "testing"

// A .java that no compiler could read is judged by the engine, once for every rule: no row, one message, exit 3.
func TestRunDamagedJava(t *testing.T) {
	for name, c := range map[string]struct{ src, why string }{
		"NUL byte":       {"class A {\x00}\n", "it holds a NUL byte"},
		"open comment":   {"class A {}\n/* cut\n", "it ends inside a /* comment"},
		"open textblock": {"class A {}\nString s = \"\"\"\n", `it ends inside a """ text block`},
		"open brace":     {"class A {\n  void x() {\n", ""},
		"sound":          {"class A { String s = \"{\"; char c = '{'; /* { */ } // {\n", ""},
		"empty":          {"", ""},
		"Latin-1":        {"class A { String s = \"caf\xe9\"; } // a\xf1o\n", ""},
	} {
		root := tree(t, map[string]string{"A.java": c.src})
		s, out, errs := stdio()
		code := Command(javaSpec(fakeRule{id: "lint-f", sev: Warn}))([]string{"lint-f", root}, s)
		wantCode, wantErr := 0, ""
		if c.why != "" {
			wantCode, wantErr = 3, "lint-f: cannot scan "+root+"/A.java: "+c.why+"\n"
		}
		if code != wantCode || errs.String() != wantErr || c.why != "" && out.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q\nwant %d %q", name, code, out, errs, wantCode, wantErr)
		}
	}
}
