package retroissues

import (
	"strings"
	"testing"
)

// An --only or --new that names no row is a usage error: an empty --only used to select every row.
func TestEmptyListIsUsage(t *testing.T) {
	for _, flag := range []string{"--only", "--new"} {
		for _, list := range []string{"", ",", " , "} {
			e := newEnv(t)
			p := e.kitRetro("2026-02-01-alpha.md", alphaRetro)
			code, out, errs := e.run("--apply", "--write-back", flag, list, p)
			want := "retro-issues: " + flag + " names no row id\n"
			if code != ExitUsage || out != "" || !strings.HasPrefix(errs, want) {
				t.Errorf("%s %q: exit %d out %q err %q, want %d and %q", flag, list, code, out, errs, ExitUsage, want)
			}
			if len(e.gh.calls) != 0 || e.read(p) != alphaRetro {
				t.Errorf("%s %q: gh calls %q, retro changed %v", flag, list, e.gh.calls, e.read(p) != alphaRetro)
			}
		}
	}
}
