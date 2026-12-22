package stationsnapshot

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// A manifest that leaves out part of the station must not look complete: what could not be read is a FAIL row
// with its path, exit 1, and no size nobody read (#1795).
func TestWhatCannotBeReadFailsTheSnapshot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	for _, c := range []struct {
		name, closed string
		mode         os.FileMode
	}{
		{"a folder of the history", "history/b", 0o755},
		{"a file of the history", "history/a/h.hdb", 0o644},
		{"the history", "history", 0o755},
		{"the station folder", ".", 0o755},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			st, out := filepath.Join(dir, "st"), filepath.Join(dir, "out")
			for _, f := range []string{"config.bog", "console.txt", "history/a/h.hdb", "history/b/h.hdb"} {
				p := filepath.Join(st, f)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("data"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			closed := filepath.Join(st, c.closed)
			deny := os.FileMode(0)
			if c.closed == "." {
				deny = 0o111 // the files open by name, the list does not
			}
			if err := os.Chmod(closed, deny); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(closed, c.mode)
			var stdout, stderr bytes.Buffer
			code := Command(Host{Now: time.Now})([]string{st, out}, cli.Stdio{Out: &stdout, Err: &stderr,
				Getenv: os.Getenv})
			row := "FAIL  station-snap    " + c.closed + "  unreadable"
			if code != ExitFailed || !strings.Contains(stdout.String(), row) {
				t.Errorf("exit %d, want %d and the row %q:\n%s%s", code, ExitFailed, row, &stdout, &stderr)
			}
			manifest, err := os.ReadFile(filepath.Join(out, "manifest.json"))
			if err != nil || strings.Contains(string(manifest), `"bytes": 0`) {
				t.Errorf("manifest, %v:\n%s", err, manifest)
			}
		})
	}
}
