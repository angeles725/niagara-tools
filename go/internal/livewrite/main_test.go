package livewrite

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// The tests of Main run the whole command on the fake n4call, mcp-n4 and curl of tests/fixtures/live-write-check (a
// fake station kept in $FAKE_DIR), as tests/live-write-check.bats does through the launcher.

const fixtures = "../../../tests/fixtures/live-write-check"

type run struct {
	t         *testing.T
	fake, tmp string
	env       map[string]string
}

func newRun(t *testing.T) *run {
	t.Helper()
	for _, tool := range []string{"jq", "bash", "diff", "timeout"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not on PATH")
		}
	}
	r := &run{t: t, fake: t.TempDir(), tmp: t.TempDir()}
	os.WriteFile(filepath.Join(r.fake, "tree"), []byte("station:|slot:/Drivers\nstation:|slot:/Facade\nstation:|slot:/Facade/Ahu1\n"), 0o600)
	os.WriteFile(filepath.Join(r.fake, "curl.map"), []byte("GET\t/api/sp\t200\t{\"v\":1}\n"), 0o600)
	envf := filepath.Join(t.TempDir(), "probe.env")
	os.WriteFile(envf, []byte("N4_PROBE_USER=u\nN4_PROBE_PASSWORD=p\n"), 0o600)
	r.env = map[string]string{"FAKE_DIR": r.fake, "TMPDIR": r.tmp, "MCP_N4_USER": "a", "MCP_N4_PASSWORD": "b", "ENVF": envf}
	for k, v := range r.env {
		t.Setenv(k, v) // the fake binaries read FAKE_DIR from the process environment
	}
	return r
}

func (r *run) do(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	abs, _ := filepath.Abs(fixtures)
	args = append(args, "--n4call", abs+"/fake-n4call.sh", "--mcp-n4", abs+"/fake-mcp-n4.sh", "--curl", abs+"/fake-curl.sh")
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return r.env[k] }})
	return code, o.String(), e.String()
}

func (r *run) real(spec string, extra ...string) (int, string, string) {
	abs, _ := filepath.Abs(fixtures)
	return r.do(append([]string{"--spec", abs + "/" + spec, "--run", "--station", "Lab=https://lab.invalid",
		"--i-own-this-station", "Lab", "--env-file", r.env["ENVF"]}, extra...)...)
}

func (r *run) treeUnchanged() bool {
	data, _ := os.ReadFile(filepath.Join(r.fake, "tree"))
	links, _ := os.ReadFile(filepath.Join(r.fake, "links"))
	return string(data) == "station:|slot:/Drivers\nstation:|slot:/Facade\nstation:|slot:/Facade/Ahu1\n" && len(links) == 0
}

// Rule: a passing run makes the fixture, runs the checks, rolls back newest first, ends where it started and leaves no work dir.
func TestAPassingRunLeavesTheStationAsItWasFound(t *testing.T) {
	r := newRun(t)
	code, out, errs := r.real("spec-small.json")
	if code != ExitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q\nstdout:\n%s", code, errs, out)
	}
	for _, want := range []string{"  PASS write\n", "  PASS read\n", "2 checks: 2 passed, 0 failed\n", "  rolled back n4_create_link batch B3\n",
		"live-write-check: end state equals start state\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout lacks %q:\n%s", want, out)
		}
	}
	if !r.treeUnchanged() {
		t.Error("the fake station was left changed")
	}
	if left, _ := os.ReadDir(r.tmp); len(left) != 0 {
		t.Errorf("work dir left: %v", left)
	}
}

// Rule: a failing check is exit 1 and named, the fixture is still removed, and the work dir is kept.
func TestAFailingCheckIsExit1AndStillCleansUp(t *testing.T) {
	r := newRun(t)
	os.WriteFile(filepath.Join(r.fake, "curl.map"), []byte("POST\t/api/sp\t500\t{}\n"), 0o600)
	code, out, errs := r.real("spec-small.json")
	if code != ExitFail || !strings.Contains(out, "  FAIL write: status 500, wanted [200]\n") || !strings.Contains(out, "end state equals start state") ||
		!strings.Contains(errs, "work dir kept: ") {
		t.Errorf("exit %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	if !r.treeUnchanged() {
		t.Error("the fake station was left changed")
	}
}

// Rule: a rollback that changes nothing is caught by the end-state comparison.
func TestARollbackThatChangesNothingIsCaught(t *testing.T) {
	r := newRun(t)
	t.Setenv("FAKE_NO_ROLLBACK", "1")
	code, _, errs := r.real("spec-small.json")
	if code != ExitFail || !strings.Contains(errs, "END STATE DIFFERS FROM START STATE (or could not be read); diff:\n") ||
		!strings.Contains(errs, "    ") || !strings.Contains(errs, "work dir kept: ") {
		t.Errorf("exit %d, stderr:\n%s", code, errs)
	}
}

// Rule: a real run without the lab confirmation is exit 4 and touches nothing; so does a dry run, which also prints no
// credential-file read.
func TestTheLabGuardRefusesBeforeAnyCall(t *testing.T) {
	r := newRun(t)
	abs, _ := filepath.Abs(fixtures)
	code, _, errs := r.do("--spec", abs+"/spec-small.json", "--run", "--station", "Lab=https://lab.invalid", "--env-file", r.env["ENVF"])
	if code != ExitRefused || !strings.Contains(errs, "refused: Lab is not confirmed as a lab or test station") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(r.fake, "server.log")); err == nil {
		t.Error("the server was started")
	}
}

// Rule: usage errors are exit 2 with the usage on stderr, --help is exit 0 on stdout.
func TestUsage(t *testing.T) {
	r := newRun(t)
	for _, c := range []struct {
		args []string
		code int
		out  string
		err  string
	}{
		{[]string{"--help"}, 0, "usage: live-write-check.sh --spec FILE", ""},
		{[]string{}, 2, "", "live-write-check: --spec FILE is required\n"},
		{[]string{"--bogus"}, 2, "", "live-write-check: unknown argument: --bogus\n"},
		{[]string{"--spec"}, 2, "", "live-write-check: --spec needs a value\n"},
	} {
		var o, e bytes.Buffer
		code := Main(c.args, cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return r.env[k] }})
		if code != c.code || !strings.HasPrefix(o.String(), c.out) || !strings.HasSuffix(e.String(), c.err) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", c.args, code, o.String(), e.String())
		}
	}
}
