package reportmodule

import (
	"bytes"
	"fmt"
	"testing"
)

const (
	tsNoIndex = "echo 'lint-type-spec: type index not available, run type-index (version 4.15)' >&2; exit 4\n"
	tsNothing = "echo 'ERROR  lint-type-spec  x  no *.java, *.js, *.bog, *.px, *.palette or " +
		"module-include.xml to scan'; " +
		"exit 3\n"
	tsSkipMsg = "A-rt  SKIP  lint-type-spec  no *.java, *.js, *.bog, *.px, *.palette or module-include.xml to scan\n"
	tsArgs    = "[ -d \"$3\" ] || exit 7\nprintf 'WARN  lint-type-spec  /x/A.java:1  %s %s\\n' \"$1\" \"$2\"\n"
	tsPass    = "A-rt  PASS  lint-type-spec  clean\n"
)

// TestTypeSpecMember (issue #1557): lint-type-spec runs with --target-version only, gets `--version <v> <artifact>`,
// relays
// its FAIL and WARN rows, and reports an absent type index (its exit 4) and an artifact with nothing to read (its exit
// 3
// "no ... to scan") as a SKIP row, never as an env fault, a PASS or a FAIL.
func TestTypeSpecMember(t *testing.T) {
	// Not parallel: it writes an executable and runs it (ETXTBSY with a parallel fork, see
	// TestTruncatedMemberIsAnEnvFault).
	var m member
	for _, c := range perArtifact {
		if c.script == "lint-type-spec" {
			m = c
		}
	}
	if m.script == "" {
		t.Fatal("the member table has no lint-type-spec")
	}
	root := tree(t, "A-rt/")
	tests := []struct {
		name, version, body, want string
		fail, env                 bool
		fails, warns              int
	}{
		{"a FAIL row", "4.15", "printf 'FAIL  lint-type-spec  /x/A.java:7  a:B is not a type\\n'; exit 1\n",
			"A-rt  FAIL  lint-type-spec  A.java:7  a:B is not a type\n", true, false, 1, 0},
		{"a WARN row", "4.15", "printf 'WARN  lint-type-spec  /x/A.java:2  a:C\\n'\n",
			"A-rt  WARN  lint-type-spec  A.java:2  a:C\n" + tsPass, false, false, 0, 1},
		{"clean", "4.15", "exit 0\n", tsPass, false, false, 0, 0},
		{"the arguments", "4.15", tsArgs,
			"A-rt  WARN  lint-type-spec  A.java:1  --version 4.15\n" + tsPass, false, false, 0, 1},
		{"no index is a SKIP", "4.15", tsNoIndex,
			"A-rt  SKIP  lint-type-spec  type index not available, run type-index\n", false, false, 0, 0},
		{"nothing to read is a SKIP", "4.15", tsNothing, tsSkipMsg, false, false, 0, 0},
		{"an env fault stays one", "4.15", "echo 'lint-type-spec: cannot scan x'; exit 3\n",
			"A-rt  ERROR  lint-type-spec  env fault (exit 3): lint-type-spec: cannot scan x\n", false, true, 0, 0},
		{"no target version: no row", "", "exit 1\n", "", false, false, 0, 0},
	}
	for _, tt := range tests {
		tb := t.TempDir()
		script(t, tb, "lint-type-spec.sh", "#!/bin/sh\n"+tt.body, 0o755)
		var out, errw bytes.Buffer
		env := []string{"PATH=/usr/bin:/bin"}
		o := options{targetVersion: tt.version}
		r := &report{out: &out, errw: &errw, n: map[string]int{}, o: o, x: runner{tb: tb, env: env}}
		r.step(artifact{"A-rt", root + "/A-rt"}, m)
		got := fmt.Sprintf("%q fail %v env %v %d FAIL %d WARN",
			out.String(), r.hadFail, r.hadEnv, r.n[failed], r.n[warn])
		want := fmt.Sprintf("%q fail %v env %v %d FAIL %d WARN", tt.want, tt.fail, tt.env, tt.fails, tt.warns)
		if got != want {
			t.Errorf("%s: got %s, want %s", tt.name, got, want)
		}
	}
}
