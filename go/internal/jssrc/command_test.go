package jssrc_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/subscribeleakjs"
)

// TestSubscriberAfterSlash: lint-subscribe-js --strict sees the Subscriber that follows a division or a
// pattern on the same line.
func TestSubscriberAfterSlash(t *testing.T) {
	for name, src := range map[string]string{
		"division after a property named return": "var r = a.return / 2; var s = new baja.Subscriber(); r = r / 3;\n",
		"pattern after an if head":               "if (q) /\"/.test(q); var s = new baja.Subscriber();\n",
		"pattern after a block":                  "if (q) {} /\"/.test(q); var s = new baja.Subscriber();\n",
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		var o, e bytes.Buffer
		spec := subscribeleakjs.Spec()
		code := lint.Command(spec)([]string{spec.ID(), "--strict", dir}, cli.Stdio{Out: &o, Err: &e})
		want := "FAIL  lint-subscribe-js  " + filepath.Join(dir, "a.js") + ":1  new-no-teardown:"
		if code != 1 || !bytes.HasPrefix(o.Bytes(), []byte(want)) || bytes.Count(o.Bytes(), []byte("\n")) != 1 || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 1 and one row %q", name, code, o.String(), e.String(), want)
		}
	}
}
