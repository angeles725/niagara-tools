package reportmodule

import (
	"bytes"
	"testing"
)

// TestThirdPartyJarMemberUnreadableJar (issue #1581): a built jar that is not a zip makes lint-third-party-jar exit 3
// ("cannot scan <jar>: not a valid zip file"). That is a jar the lint cannot judge, a SKIP row with the lint's own
// line, never an ERROR row: an ERROR made the report exit 3 and hid the floor's INCOMPLETE (exit 4). Any other
// exit 3 stays an ERROR row, and a FAIL row is still relayed.
func TestThirdPartyJarMemberUnreadableJar(t *testing.T) {
	// Not parallel: it writes an executable and runs it (ETXTBSY with a parallel fork, see TestTruncatedMemberIsAnEnvFault).
	var m member
	for _, c := range perModule {
		if c.script == "lint-third-party-jar" {
			m = c
		}
	}
	if m.script == "" {
		t.Fatal("the member table has no lint-third-party-jar")
	}
	tests := []struct {
		name, lint, want string
		fail, env        bool
	}{
		{"a jar that is not a zip", "echo 'lint-third-party-jar: cannot scan /m/A/build/libs/x.jar: not a valid zip file' >&2; exit 3\n",
			"(module)  SKIP  lint-third-party-jar  cannot scan /m/A/build/libs/x.jar: not a valid zip file (not judged)\n", false, false},
		{"no jar at all", "printf 'ERROR  lint-third-party-jar  /m  no *.jar found (give a built module jar)\\n'; exit 3\n",
			"(module)  SKIP  lint-third-party-jar  no *.jar found\n", false, false},
		{"another env fault", "echo 'lint-third-party-jar: cannot scan /m/x.jar: Permission denied' >&2; exit 3\n",
			"(module)  ERROR  lint-third-party-jar  env fault (exit 3): lint-third-party-jar: cannot scan /m/x.jar: Permission denied\n", false, true},
		{"a FAIL row", "printf 'FAIL  lint-third-party-jar  x.jar!/A.class  class major 55\\n'; exit 1\n",
			"(module)  FAIL  lint-third-party-jar  x.jar!/A.class  class major 55\n", true, false},
		{"clean", "exit 0\n", "(module)  PASS  lint-third-party-jar  clean\n", false, false},
	}
	for _, tt := range tests {
		root, tb := t.TempDir(), t.TempDir()
		script(t, tb, "lint-third-party-jar.sh", "#!/bin/sh\n"+tt.lint, 0o755)
		var out, errw bytes.Buffer
		r := &report{out: &out, errw: &errw, n: map[string]int{}, x: runner{tb: tb, env: []string{"PATH=/usr/bin:/bin"}}}
		r.step(artifact{"(module)", root}, m)
		if out.String() != tt.want || r.hadFail != tt.fail || r.hadEnv != tt.env {
			t.Errorf("%s: got %q (fail %v, env %v), want %q (fail %v, env %v)", tt.name, out.String(), r.hadFail, r.hadEnv, tt.want, tt.fail, tt.env)
		}
	}
}
