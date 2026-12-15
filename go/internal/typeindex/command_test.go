package typeindex

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func run(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(string) string { return "" }})
	return code, o.String(), e.String()
}

// TestCommandBuildThenCheckAndSlots: build writes <out>/<version>.json and prints the counts; check and slots read it
// back.
func TestCommandBuildThenCheckAndSlots(t *testing.T) {
	t.Parallel()
	home, bajadoc, source := fabricate(t)
	out := filepath.Join(t.TempDir(), "idx")
	code, stdout, stderr := run(t, "--niagara-home", home, "--bajadoc", bajadoc, "--source", source, "--out", out)
	counts := "type-index: 9.9.9.1: 3 types in 2 modules, 3 classes, 5 slots (3 properties, 1 actions, 1 topics), " +
		"3 defaults, 4 lexicon keys -> "
	if code != 0 || stderr != "" || !strings.HasPrefix(stdout, counts) {
		t.Fatalf("build: exit %d\nstdout %q\nstderr %q", code, stdout, stderr)
	}
	if !strings.HasSuffix(strings.TrimSpace(stdout), filepath.Join("idx", "9.9.9.1.json")) {
		t.Errorf("the path is not printed: %q", stdout)
	}
	code, stdout, _ = run(t, "check", "--index-dir", out, "--version", "9.9")
	if code != 0 || stdout != "type-index: 9.9.9.1: 3 types in 2 modules\n" {
		t.Errorf("check: %d %q", code, stdout)
	}
	code, stdout, _ = run(t, "slots", "--index-dir", out, "--version", "9.9.9.1", "--kind", "action", "alpha:Point")
	if code != 0 || stdout != "reset\taction\tx.core.BInt\tBInt.make(1)\tx.alpha.BBase\n" {
		t.Errorf("slots --kind action: %d %q", code, stdout)
	}
	code, stdout, _ = run(t, "slots", "--index-dir", out, "--version", "9.9", "alpha:Point")
	first := "out\tproperty\tx.core.BDouble\t\tx.alpha.BPoint\n"
	if code != 0 || strings.Count(stdout, "\n") != 5 || !strings.HasPrefix(stdout, first) {
		t.Errorf("slots: %d %q", code, stdout)
	}
}

// TestCommandNoIndex: a missing index is exit 4 and the one sentence, for check and slots alike; never exit 0.
func TestCommandNoIndex(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"check", "--index-dir", dir, "--version", "9.9"},
		{"slots", "--index-dir", dir, "--version", "9.9", "alpha:Point"},
	} {
		code, out, errOut := run(t, args...)
		if code != 4 || out != "" || errOut != "type-index: type index not available, run type-index\n" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
}

func TestCommandErrors(t *testing.T) {
	t.Parallel()
	home, _, _ := fabricate(t)
	out := t.TempDir()
	if code, _, _ := run(t, "--niagara-home", home, "--out", out); code != 0 {
		t.Errorf("build with the default bajadoc (none in the fabricated install): exit %d", code)
	}
	tests := []struct {
		name string
		args []string
		msg  string
	}{
		{"no args", nil, "usage: type-index"},
		{"build without a home", []string{"--out", out}, "usage: type-index"},
		{"unknown flag", []string{"--bogus"}, "usage: type-index"},
		{"unknown command", []string{"frob"}, "usage: type-index"},
		{"slots without a spec", []string{"slots", "--index-dir", out, "--version", "9.9"}, "usage: type-index"},
		{"bad home", []string{"--niagara-home", t.TempDir(), "--out", out}, "type-index: no META-INF/module.xml"},
	}
	for _, tt := range tests {
		code, stdout, stderr := run(t, tt.args...)
		if code != 3 || stdout != "" || !strings.Contains(stderr, tt.msg) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", tt.name, code, stdout, stderr)
		}
	}
	code, _, stderr := run(t, "slots", "--index-dir", out, "--version", "9.9", "alpha:Nope")
	if code != 3 || !strings.Contains(stderr, "not in the index") {
		t.Errorf("an unregistered spec: exit %d %q", code, stderr)
	}
}
