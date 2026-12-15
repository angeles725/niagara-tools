package runtimelab

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// lab is one test's fake station, its tools and its report directory.
type lab struct {
	t                  *testing.T
	dir, out           string // $FAKE_DIR and the --out directory
	n4call, jcmd, self string
}

func newLab(t *testing.T) *lab {
	t.Helper()
	l := &lab{t: t, dir: t.TempDir(), out: filepath.Join(t.TempDir(), "report"), self: os.Args[0]}
	bin := t.TempDir()
	l.n4call, l.jcmd = filepath.Join(bin, "n4call"), filepath.Join(bin, "jcmd")
	for _, p := range []string{l.n4call, l.jcmd} {
		if err := os.Symlink(l.self, p); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"RUNTIMELAB_FAKE": "1", "FAKE_DIR": l.dir, "MCP_N4_USER": "a",
		"MCP_N4_PASSWORD": "b", "LABB_USER": "c", "LABB_PASSWORD": "d"} {
		t.Setenv(k, v)
	}
	return l
}

// base is the command line of a run that passes every guard, with waits short enough for a test.
func (l *lab) base(extra ...string) []string {
	args := []string{"--run", "--station", "LabStation", "--url", "https://lab.invalid", "--i-understand-this-writes",
		"--n4call", l.n4call, "--mcp-n4", l.self, "--out", l.out, "--sleep-ms", "200", "--hold-ms", "700",
		"--settle-ms", "50"}
	return append(args, extra...)
}

func (l *lab) do(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: os.Getenv})
	return code, o.String(), e.String()
}

// report reads one experiment's report file.
func (l *lab) report(n string) map[string]any {
	l.t.Helper()
	data, err := os.ReadFile(filepath.Join(l.out, "exp-"+n+".json"))
	if err != nil {
		l.t.Fatalf("no report for experiment %s: %v", n, err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		l.t.Fatalf("exp-%s.json is not JSON: %v", n, err)
	}
	return m
}

func obs(m map[string]any) map[string]any {
	o, _ := m["observations"].(map[string]any)
	return o
}

// contacted is true when the fake n4call was ever started.
func (l *lab) contacted() bool {
	_, err := os.Stat(filepath.Join(l.dir, "server.log"))
	return err == nil
}

func (l *lab) serverLog() string {
	data, _ := os.ReadFile(filepath.Join(l.dir, "server.log"))
	return string(data)
}

func has(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}
