package changelog

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

func runMain(main func([]string, cli.Stdio) int, args ...string) (code int, stderr string) {
	var out, errb bytes.Buffer
	code = main(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(string) string { return "" }})
	return code, errb.String()
}

// TestUsageIsExit2 pins the usage class of both commands: a wrong argument list (and, for the gate, a malformed
// range) is ExitUsage (2), and an unreadable CHANGELOG.md stays the environment class (3).
func TestUsageIsExit2(t *testing.T) {
	t.Parallel()
	if ExitUsage != 2 || ExitEnv != 3 || gen.ExitEnv != 3 {
		t.Fatalf("ExitUsage %d, ExitEnv %d, gen.ExitEnv %d, want 2, 3, 3", ExitUsage, ExitEnv, gen.ExitEnv)
	}
	gate := "usage: changelog-gate --range <base>..<head>\n"
	if code, errText := runMain(Main); code != 2 || errText != gate {
		t.Errorf("gate, no arguments: exit %d stderr %q, want 2 and %q", code, errText, gate)
	}
	if code, errText := runMain(Main, "--bogus", "x"); code != 2 || errText != gate {
		t.Errorf("gate, unknown option: exit %d stderr %q, want 2 and %q", code, errText, gate)
	}
	fold := "usage: gen-changelog.sh --check|--write [<repo-root>]\n"
	for _, args := range [][]string{{}, {"--bogus"}, {"--check", "--write"}, {"/x"}} {
		if code, errText := runMain(FoldMain, args...); code != 2 || errText != fold {
			t.Errorf("fold %v: exit %d stderr %q, want 2 and %q", args, code, errText, fold)
		}
	}
	missing := filepath.Join(t.TempDir(), "no-root")
	if code, _ := runMain(FoldMain, "--check", missing); code != 3 {
		t.Errorf("fold, no CHANGELOG.md: exit %d, want 3", code)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("the missing root was created")
	}
}
