package lint

import (
	"errors"
	"fmt"
	"testing"
)

// exitFake is a Configurer whose Configure fails with the error it was built with.
type exitFake struct {
	fakeRule
	err error
}

func (r exitFake) Configure(Args) (Configured, error) { return nil, r.err }

// TestConfigureExitCode: a Configure error that carries an exit code (ExitError) exits with it, its text printed
// verbatim on
// stderr, no row; any other Configure error stays exit 3 (issue #1557: "type index not available" is exit 4, never a
// pass).
func TestConfigureExitCode(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	for _, tc := range []struct {
		name string
		err  error
		code int
	}{
		{"coded", &ExitError{Code: 4, Msg: "lint-c: type index not available, run type-index\n"}, 4},
		{"wrapped", fmt.Errorf("wrap: %w", &ExitError{Code: 4, Msg: "x\n"}), 4},
		{"plain", errors.New("lint-c: plain\n"), 3},
	} {
		sp := Spec{Rule: exitFake{fakeRule{"lint-c", "MARK", Fail}, tc.err}, Mode: Valued, Option: "--map",
			Usage: "usage: lint-c.sh [--map <file>] <src>", Select: Selection{Names: []string{"*.java"}}}
		s, o, e := stdio()
		code := Command(sp)([]string{"lint-c", "--map", "m", root}, s)
		want := tc.err.Error()
		if code != tc.code || o.Len() != 0 || e.String() != want {
			t.Errorf("%s: exit %d out %q err %q, want exit %d and err %q", tc.name, code, o, e, tc.code, want)
		}
	}
}
