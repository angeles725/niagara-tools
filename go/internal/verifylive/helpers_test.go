package verifylive

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// The tests drive the whole command on the fake n4call of tests/fixtures/live-write-check, the fake station that
// live-write-check and tests/live-write-check.bats use (a station kept in $FAKE_DIR), extended with its read side.

const (
	liveFixtures   = "../../../tests/fixtures/live-write-check"
	verifyFixtures = "../../../tests/fixtures/verify-live"
	fixedNow       = "2026-12-14T10:00:00Z"
)

type run struct {
	t                *testing.T
	fake, work, root string
	env              map[string]string
}

// newRun makes a fake station that serves the healthy MyModule (loaded at 1.2.0, both types registered, one service
// with its slots, a log with warnings but no severe record) and a module root holding a BUILD-STATE.md envelope.
func newRun(t *testing.T) *run {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Fatal("jq is not on PATH: the fake n4call needs it")
	}
	r := &run{t: t, fake: t.TempDir(), work: t.TempDir(), root: t.TempDir()}
	r.put("modules", "MyModule-rt\tAcme\t1.2.0\nother-rt\tTridium\t4.14.0.162\n")
	r.put("types", "MyModule:MyService\nMyModule:MyPoint\n")
	r.put("components", "station:|slot:/Services/MyService\tMyModule:MyService\tenabled,status,fault\n")
	r.put("log", "myModule\t0\t3\nother\t5\t0\n")
	state, err := os.ReadFile(verifyFixtures + "/BUILD-STATE.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.root, "BUILD-STATE.md"), state, 0o644); err != nil {
		t.Fatal(err)
	}
	r.env = map[string]string{"FAKE_DIR": r.fake, "MCP_N4_USER": "srv-user", "MCP_N4_PASSWORD": "srv-secret-pass"}
	for k, v := range r.env {
		t.Setenv(k, v) // the fake n4call reads FAKE_DIR from the process environment
	}
	Now = func() time.Time { at, _ := time.Parse(time.RFC3339, fixedNow); return at }
	t.Cleanup(func() { Now = time.Now })
	return r
}

func (r *run) put(name, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.fake, name), []byte(content), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *run) read(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

// do runs the command with the fake binaries named; args come first.
func (r *run) do(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	abs, _ := filepath.Abs(liveFixtures)
	args = append(args, "--n4call", abs+"/fake-n4call.sh", "--mcp-n4", abs+"/fake-mcp-n4.sh")
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return r.env[k] }})
	return code, o.String(), e.String()
}

// verify is a real run of the fixture module against the fake station Lab.
func (r *run) verify(extra ...string) (int, string, string) {
	abs, _ := filepath.Abs(verifyFixtures)
	args := []string{"--module", "MyModule", "--module-xml", abs + "/module.xml", "--spec", abs + "/spec.json",
		"--station", "Lab=https://lab.invalid", "--module-root", r.root}
	return r.do(append(args, extra...)...)
}

func (r *run) receipt() string {
	for _, ln := range strings.Split(r.read(filepath.Join(r.root, "BUILD-STATE.md")), "\n") {
		if strings.HasPrefix(ln, "live_verify:") {
			return ln
		}
	}
	return ""
}

// onlyReads is true when the fake station saw read calls only: no executed write (seq), no batch, no write flag.
func (r *run) onlyReads() bool {
	if _, err := os.Stat(filepath.Join(r.fake, "seq")); err == nil {
		return false
	}
	server := r.read(filepath.Join(r.fake, "server.log"))
	if r.read(filepath.Join(r.fake, "batches.jsonl")) != "" || strings.Contains(server, "--execute") {
		return false
	}
	log := strings.TrimSpace(r.read(filepath.Join(r.fake, "calls.log")))
	for _, ln := range strings.Split(log, "\n") {
		if !strings.HasPrefix(ln, "read ") {
			return false
		}
	}
	return log != ""
}

func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o600) }
