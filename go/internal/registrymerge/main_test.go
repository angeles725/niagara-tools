package registrymerge

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func run(t *testing.T, base, ours, theirs string, extra ...string) (code int, outFile, stderr string) {
	t.Helper()
	dir := t.TempDir()
	for n, text := range map[string]string{"base": base, "ours": ours, "theirs": theirs} {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	order := []string{filepath.Join(dir, "base"), filepath.Join(dir, "ours"), filepath.Join(dir, "theirs")}
	var out, errb bytes.Buffer
	code = Main(append(order, extra...), cli.Stdio{Out: &out, Err: &errb})
	data, _ := os.ReadFile(order[1])
	return code, string(data), errb.String() + out.String()
}

func TestMainWritesTheMergeOverOurs(t *testing.T) {
	code, got, stderr := run(t, reg("a"), reg("a", "c"), reg("a", "d"), "go/internal/mcpn4/registry/registry.json")
	if code != 0 || got != reg("a", "c", "d") || stderr != "" {
		t.Errorf("exit %d, ours %q, output %q", code, got, stderr)
	}
}

func TestMainRefusalLeavesOursAndNamesThePath(t *testing.T) {
	ours := reg("a", "c")
	code, got, stderr := run(t, reg("a"), ours, registry("2", "u", []string{entry("a", "")}, nil), "reg.json")
	if code != 1 || got != ours || !strings.Contains(stderr, "registry-merge: reg.json: server or cli changed") {
		t.Errorf("exit %d, ours %q, stderr %q", code, got, stderr)
	}
}

func TestMainUsageAndUnreadableFile(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"a", "b"}, cli.Stdio{Out: &out, Err: &errb}); code != 2 || !strings.HasPrefix(errb.String(), "usage: registry-merge") {
		t.Errorf("usage: exit %d, stderr %q", code, errb.String())
	}
	errb.Reset()
	if code := Main([]string{"/none/a", "/none/b", "/none/c"}, cli.Stdio{Out: &out, Err: &errb}); code != 2 || !strings.Contains(errb.String(), "/none/a") {
		t.Errorf("missing file: exit %d, stderr %q", code, errb.String())
	}
}
