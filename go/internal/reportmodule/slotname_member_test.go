package reportmodule

import (
	"bytes"
	"testing"
)

// TestSlotNameMember (issue #1557): lint-slot-name is a member like lint-type-spec: only with --target-version,
// `--version <v> <artifact>`, its FAIL and WARN rows relayed, and its exit 4 (no type index) or its exit 3 "no ... to
// scan" a SKIP row.
func TestSlotNameMember(t *testing.T) {
	// Not parallel: it writes an executable and runs it (ETXTBSY with a parallel fork, see
	// TestTruncatedMemberIsAnEnvFault).
	var m member
	for _, c := range perArtifact {
		if c.script == "lint-slot-name" {
			m = c
		}
	}
	if m.script == "" {
		t.Fatal("the member table has no lint-slot-name")
	}
	root := tree(t, "A-rt/")
	tests := []struct {
		name, version, body, want string
	}{
		{"a FAIL row", "4.15", "printf 'FAIL  lint-slot-name  /x/A.java:7  get(\"a\") on B\\n'; exit 1\n",
			"A-rt  FAIL  lint-slot-name  A.java:7  get(\"a\") on B\n"},
		{"clean", "4.15", "exit 0\n", "A-rt  PASS  lint-slot-name  clean\n"},
		{"no index", "4.15", "echo 'lint-slot-name: type index not available' >&2; exit 4\n",
			"A-rt  SKIP  lint-slot-name  type index not available, run type-index\n"},
		{"nothing to read", "4.15",
			"echo 'ERROR  lint-slot-name  x  no *.java, *.js, *.bog or *.palette to scan'; exit 3\n",
			"A-rt  SKIP  lint-slot-name  no *.java, *.js, *.bog or *.palette to scan\n"},
		{"no target version", "", "exit 1\n", ""},
	}
	for _, tt := range tests {
		tb := t.TempDir()
		script(t, tb, "lint-slot-name.sh", "#!/bin/sh\n"+tt.body, 0o755)
		var out, errw bytes.Buffer
		o := options{targetVersion: tt.version}
		env := []string{"PATH=/usr/bin:/bin"}
		r := &report{out: &out, errw: &errw, n: map[string]int{}, o: o, x: runner{tb: tb, env: env}}
		r.step(artifact{"A-rt", root + "/A-rt"}, m)
		if out.String() != tt.want || r.hadEnv {
			t.Errorf("%s: got %q (env %v), want %q", tt.name, out.String(), r.hadEnv, tt.want)
		}
	}
}
