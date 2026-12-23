package spapollrate

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// TestUnreadableConfigOutsideTheRootIsExit3: the property search reads the whole rc/ folder, more than a root
// below it scans, so a config file it cannot read there is exit 3 with its path, never a judgement without it.
func TestUnreadableConfigOutsideTheRootIsExit3(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	dir := t.TempDir()
	files := map[string]string{
		"/rc/views/view.js": "setInterval(poll, cfg.pollMs);\n",
		"/rc/other.js":      "var o = { pollMs: 5000 };\n",
		"/rc/config.js":     "var c = { pollMs: 1000 };\n",
	}
	if err := os.MkdirAll(dir+"/rc/views", 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range files {
		if err := os.WriteFile(dir+path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir+"/rc/config.js", 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir+"/rc/config.js", 0o644) })
	var out, errs bytes.Buffer
	code := lint.Command(Spec())([]string{ID, dir + "/rc/views"},
		cli.Stdio{Out: &out, Err: &errs, Getenv: func(string) string { return "" }})
	all := out.String() + errs.String()
	if code != 3 || !strings.Contains(all, "cannot read "+dir+"/rc/config.js: Permission denied") {
		t.Errorf("exit %d, want 3 with the path and cause:\n%s", code, all)
	}
}
