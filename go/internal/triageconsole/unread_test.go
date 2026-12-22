package triageconsole

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// An empty console says that it is empty and a binary one is an error: neither reads as a clean log.
func TestEmptyAndBinaryConsole(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		text, err string
		code      int
	}{
		"empty":  {"", "triage-console: %s is empty\n", 0},
		"binary": {"\x1f\x8b\x08\x00\x00\n", "triage-console: cannot read %s: it is a binary file (a NUL byte and no console record)\n", 3},
	} {
		p := filepath.Join(t.TempDir(), "console.txt")
		if err := os.WriteFile(p, []byte(c.text), 0o644); err != nil {
			t.Fatal(err)
		}
		var o, e bytes.Buffer
		code := fileMain([]string{p}, cli.Stdio{Out: &o, Err: &e})
		want := fmt.Sprintf(c.err, p)
		if code != c.code || o.Len() != 0 || e.String() != want {
			t.Errorf("%s: exit %d out %q err %q\nwant %d %q", name, code, o.String(), e.String(), c.code, want)
		}
	}
}
