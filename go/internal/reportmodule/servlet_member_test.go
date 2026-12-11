package reportmodule

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestServletMemberTellsCleanFromNone (retro wymx-planta3-module Δ3): lint-servlet prints no row for a servlet with
// nothing to report, so the member read "no row" as "no BWebServlet" and SKIPped a module whose servlet it had
// scanned. A class of src/ that extends BWebServlet, with `extends` and the base name on one line or several, is
// PASS "clean"; a module with no such class, or one that only mentions it in a comment, stays SKIP "no BWebServlet";
// an INFO row, a FAIL row and the other outcomes are unchanged.
func TestServletMemberTellsCleanFromNone(t *testing.T) {
	// Not parallel: it writes an executable and runs it (ETXTBSY with a parallel fork, see TestTruncatedMemberIsAnEnvFault).
	var m member
	for _, c := range perArtifact {
		if c.script == "lint-servlet" {
			m = c
		}
	}
	if m.script == "" {
		t.Fatal("the member table has no lint-servlet")
	}
	tests := []struct {
		name, java, lint, want string
		fail                   bool
	}{
		{"extends and base on one line", "public class BS extends BWebServlet {\n}\n", "",
			"A-ux  PASS  lint-servlet  clean\n", false},
		{"extends at a line end", "public class BS extends\n    BWebServlet {\n}\n", "",
			"A-ux  PASS  lint-servlet  clean\n", false},
		{"extends on its own line", "public class BS\n  extends BWebServlet\n{\n}\n", "",
			"A-ux  PASS  lint-servlet  clean\n", false},
		{"no servlet class", "public class Plain {\n}\n", "", "A-ux  SKIP  lint-servlet  no BWebServlet\n", false},
		{"the base only in a comment", "// class BS extends BWebServlet\npublic class Plain {\n}\n", "",
			"A-ux  SKIP  lint-servlet  no BWebServlet\n", false},
		{"an INFO row proves a scan", "public class Plain {\n}\n", "printf 'INFO  api-response-headers  a.java:3  no headers\\n'\n",
			"A-ux  PASS  lint-servlet  clean\n", false},
		{"a FAIL row is relayed", "public class BS extends BWebServlet {\n}\n",
			"printf 'FAIL  auth  a.java:3  no gate\\n'; exit 1\n", "A-ux  FAIL  auth  a.java:3  no gate\n", true},
	}
	for _, tt := range tests {
		root := t.TempDir()
		src := filepath.Join(root, "A-ux", "src", "com", "x")
		must(t, os.MkdirAll(src, 0o755))
		must(t, os.WriteFile(filepath.Join(src, "A.java"), []byte(tt.java), 0o644))
		tb := t.TempDir()
		script(t, tb, "lint-servlet.sh", "#!/bin/sh\n"+tt.lint, 0o755)
		var out, errw bytes.Buffer
		r := &report{out: &out, errw: &errw, n: map[string]int{}, x: runner{tb: tb, env: []string{"PATH=/usr/bin:/bin"}}}
		r.step(artifact{"A-ux", root + "/A-ux"}, m)
		if out.String() != tt.want || r.hadFail != tt.fail || r.hadEnv {
			t.Errorf("%s: got %q (fail %v, env %v), want %q (fail %v)", tt.name, out.String(), r.hadFail, r.hadEnv, tt.want, tt.fail)
		}
	}
}
