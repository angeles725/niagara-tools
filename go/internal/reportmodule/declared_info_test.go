package reportmodule

import (
	"bytes"
	"testing"
)

// TestDeclaredEmptyPartRowsAreRelayed (#1744): the INFO row quoting an empty part's reason reaches the report,
// uncounted, and a FAIL beside it still fails.
func TestDeclaredEmptyPartRowsAreRelayed(t *testing.T) {
	// Not parallel: it writes an executable and runs it (ETXTBSY with a parallel fork).
	for _, tt := range []struct {
		name, lint, want string
		fail             bool
	}{
		{"lint-structure", "printf 'INFO  lint-structure  M-ux  L9: declared empty part: why\\n'\n",
			"(module)  INFO  lint-structure  M-ux:  L9: declared empty part: why\n(module)  PASS  lint-structure  clean\n", false},
		{"lint-structure", "printf 'INFO  lint-structure  M-ux  L9: why\\nFAIL  lint-structure  M-wb  L9: empty\\n'; exit 1\n",
			"(module)  INFO  lint-structure  M-ux:  L9: why\n(module)  FAIL  lint-structure  M-wb:  L9: empty\n", true},
	} {
		var m member
		for _, c := range perModule {
			if c.script == tt.name {
				m = c
			}
		}
		tb := t.TempDir()
		script(t, tb, tt.name+".sh", "#!/bin/sh\n"+tt.lint, 0o755)
		var out bytes.Buffer
		r := &report{out: &out, errw: &out, n: map[string]int{}, x: runner{tb: tb, env: []string{"PATH=/usr/bin:/bin"}}}
		r.step(artifact{"(module)", t.TempDir()}, m)
		if out.String() != tt.want || r.hadFail != tt.fail {
			t.Errorf("got %q (fail %v), want %q (fail %v)", out.String(), r.hadFail, tt.want, tt.fail)
		}
	}
}

func TestDeclaredEmptyPartGateRowIsRelayed(t *testing.T) {
	// Not parallel, as above.
	root, tb := tree(t, "M-ux/build/libs/M-ux.jar"), t.TempDir()
	script(t, tb, "verify-module.sh", "#!/bin/sh\nprintf 'INFO  bytecode   /x/M-ux.jar  no .class entries, declared empty: why\\n'\n", 0o755)
	var out bytes.Buffer
	r := &report{out: &out, errw: &out, n: map[string]int{}, o: options{root: root}, x: runner{tb: tb, env: []string{"PATH=/usr/bin:/bin"}}}
	r.verifyModule(artifact{"M-ux", root + "/M-ux"})
	if want := "M-ux  INFO  bytecode  no .class entries, declared empty: why\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
