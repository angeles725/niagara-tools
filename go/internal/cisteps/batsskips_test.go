package cisteps

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const allowlist = "# header\n^launcher not installed on this machine$\n^no Chrome \\(set KIT_CHROME\\)$\n"

// skipsRepo is gitRepo plus a committed allowlist and a committed bats file whose one skip is allowlisted
// and one is deliberately not (a reason that must never skip in CI).
func skipsRepo(t *testing.T) (dir string, git func(args ...string) string) {
	t.Helper()
	dir, git = gitRepo(t)
	testutil.WriteIn(t, dir, "tests/bats-skip-allowlist.txt", allowlist)
	testutil.WriteIn(t, dir, "tests/a.bats", "@test \"a\" {\n  skip \"launcher not installed on this machine\"\n}\n@test \"b\" {\n  skip \"node not installed\"\n}\n")
	git("add", "-A")
	git("commit", "-q", "-m", "skips")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	return dir, git
}

func runSkips(t *testing.T, dir string, args ...string) (code int, out, errs string) {
	t.Helper()
	t.Chdir(dir)
	var o, e bytes.Buffer
	code = Main(append([]string{"bats-skips"}, args...), cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), e.String()
}

func TestBatsSkipsNothingChangedChecksNothing(t *testing.T) {
	dir, _ := skipsRepo(t)
	code, out, errs := runSkips(t, dir)
	if code != 0 || out != "check-bats-skips: no changed tests/*.bats and no allowlist change; nothing to check\n" || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestBatsSkipsAChangedReasonNoLineMatchesFailsAnAllowedOnePasses(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/a.bats", "@test \"a\" {\n  skip \"launcher is not installed on this machine\"\n}\n@test \"b\" {\n  skip \"node not installed\"\n}\n")
	code, out, errs := runSkips(t, dir)
	if code != 1 || out != "UNLISTED skip: tests/a.bats:2 — launcher is not installed on this machine\n" ||
		!strings.Contains(errs, "check-bats-skips: 1 of 1 changed skip(s) match no line of tests/bats-skip-allowlist.txt") {
		t.Errorf("reworded: exit %d, stdout %q, stderr %q", code, out, errs)
	}
	testutil.WriteIn(t, dir, "tests/a.bats", "@test \"a\" {\n  skip \"no Chrome (set KIT_CHROME)\"\n}\n@test \"b\" {\n  skip \"node not installed\"\n}\n")
	code, out, errs = runSkips(t, dir)
	if code != 0 || out != "check-bats-skips: 1 changed skip(s), all allowlisted\n" || errs != "" {
		t.Errorf("allowed: exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestBatsSkipsAnUnchangedUnlistedReasonOfAChangedFileIsNotReported(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/a.bats", "# a comment added\n@test \"a\" {\n  skip \"launcher not installed on this machine\"\n}\n@test \"b\" {\n  skip \"node not installed\"\n}\n")
	if code, out, errs := runSkips(t, dir); code != 0 || out != "check-bats-skips: 0 changed skip(s), all allowlisted\n" || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestBatsSkipsANewFileIsCheckedWhole(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/new.bats", "@test \"n\" {\n  skip 'node not installed'\n}\n")
	code, out, _ := runSkips(t, dir)
	if code != 1 || out != "UNLISTED skip: tests/new.bats:2 — node not installed\n" {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

func TestBatsSkipsAReasonBuiltFromVariablesIsUncheckedNotAFailure(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/new.bats", "@test \"n\" {\n  skip \"no $TOOL here\"\n}\n")
	code, out, errs := runSkips(t, dir)
	if code != 0 || errs != "" || !strings.Contains(out, "unchecked skip: tests/new.bats:2 — no $TOOL here (built from variables)\n") ||
		!strings.Contains(out, "0 changed skip(s), all allowlisted (1 unchecked)") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestBatsSkipsAnAllowlistChangeRechecksTheSkipsItNoLongerAllows(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/bats-skip-allowlist.txt", "^no Chrome \\(set KIT_CHROME\\)$\n") // the launcher line is gone
	code, out, _ := runSkips(t, dir)
	if code != 1 || out != "UNLISTED skip: tests/a.bats:2 — launcher not installed on this machine\n" {
		t.Errorf("a needed line removed: exit %d, stdout %q (the unlisted node skip was never allowlisted and stays quiet)", code, out)
	}
	testutil.WriteIn(t, dir, "tests/bats-skip-allowlist.txt", allowlist+"^another reason$\n")
	if code, out, _ := runSkips(t, dir); code != 0 || !strings.Contains(out, "all allowlisted") {
		t.Errorf("a line added: exit %d, stdout %q", code, out)
	}
}

func TestBatsSkipsAnAllowlistThatIsNotTheDialectIsAnEnvError(t *testing.T) {
	dir, _ := skipsRepo(t)
	testutil.WriteIn(t, dir, "tests/bats-skip-allowlist.txt", "^tool (x not installed$\n")
	code, out, errs := runSkips(t, dir)
	if code != ExitEnv || out != "" || !strings.Contains(errs, "allowlist line is not a valid ERE: ^tool (x not installed$") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestBatsSkipsRangeReadsTheBytesOfTheRangeEnd(t *testing.T) {
	dir, git := skipsRepo(t)
	base := git("rev-parse", "HEAD")
	testutil.WriteIn(t, dir, "tests/a.bats", "@test \"a\" {\n  skip \"a new reason\"\n}\n")
	git("add", "-A")
	git("commit", "-q", "-m", "reword")
	head := git("rev-parse", "HEAD")
	testutil.WriteIn(t, dir, "tests/a.bats", "@test \"a\" {\n  skip \"launcher not installed on this machine\"\n}\n") // the work tree is not pushed
	code, out, _ := runSkips(t, dir, "--range", base+".."+head)
	if code != 1 || out != "UNLISTED skip: tests/a.bats:2 — a new reason\n" {
		t.Errorf("exit %d, stdout %q", code, out)
	}
	if code, _, _ := runSkips(t, dir, "--range", "nosuch..HEAD"); code != ExitEnv {
		t.Errorf("a bad range: exit %d, want %d", code, ExitEnv)
	}
}

func TestBatsSkipsUsage(t *testing.T) {
	dir, _ := skipsRepo(t)
	if code, _, errs := runSkips(t, dir, "extra"); code != ExitBad || !strings.Contains(errs, "usage: ci-steps bats-skips [--range <from>..<to>]") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

func TestBatsSkipsATreeWithNoAllowlistChecksNothing(t *testing.T) {
	dir, git := gitRepo(t)
	testutil.WriteIn(t, dir, "tests/x.bats", "@test \"a\" {\n  true\n}\n")
	git("add", "-A")
	git("commit", "-q", "-m", "x")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	testutil.WriteIn(t, dir, "tests/x.bats", "@test \"a\" {\n  skip \"anything\"\n}\n")
	code, out, errs := runSkips(t, dir)
	if code != 0 || out != "check-bats-skips: no tests/bats-skip-allowlist.txt in this tree; nothing to check\n" || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}
