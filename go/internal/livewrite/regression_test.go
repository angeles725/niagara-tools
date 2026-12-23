package livewrite

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// B9: a signal cancels what the run is doing and the cleanup then runs under a context of its own: the run exits
// with the signal's code, rolls the fixture back and has no data race (run with go test -race).
func TestAnInterruptedRunCleansUpWithoutARace(t *testing.T) {
	r := newRun(t)
	curl := filepath.Join(t.TempDir(), "curl")
	if err := os.WriteFile(curl, []byte("#!/usr/bin/env bash\nkill -INT $PPID\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(fixtures)
	var out, errs bytes.Buffer
	code := Main([]string{"--spec", abs + "/spec-small.json", "--run", "--station", "Lab=https://lab.invalid",
		"--i-own-this-station", "Lab", "--env-file", r.env["ENVF"], "--n4call", abs + "/fake-n4call.sh",
		"--mcp-n4", abs + "/fake-mcp-n4.sh", "--curl", curl},
		cli.Stdio{Out: &out, Err: &errs, Getenv: func(k string) string { return r.env[k] }})
	if code != 130 || !strings.Contains(out.String(), "live-write-check: end state equals start state\n") || !r.treeUnchanged() {
		t.Errorf("exit %d, stderr %q\nstdout:\n%s", code, errs.String(), out.String())
	}
}
