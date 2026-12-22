package slotcoverage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Blanks around a lexicon key are not part of it, before the key or before its "=".
func TestBlanksAroundAKey(t *testing.T) {
	const covered = "pct=100.0 (type-set)\nmissing=\nextra=\n"
	for name, c := range map[string]struct {
		lex, out string
		code     int
	}{
		"blank before =":       {"Foo.displayName=a\nFoo.displayName =b\n", "slot-coverage: FAIL dup-keys: Foo.displayName\n" + covered, 1},
		"blank before the key": {"  Foo.displayName=a\n", covered, 0},
		"twice, one indented":  {"Foo.displayName=a\n\tFoo.displayName=b\n", "slot-coverage: FAIL dup-keys: Foo.displayName\n" + covered, 1},
	} {
		dir := t.TempDir()
		xml, lex := filepath.Join(dir, "module-include.xml"), filepath.Join(dir, "module.lexicon")
		for p, text := range map[string]string{xml: "<types>\n<type name=\"Foo\" class=\"com.x.BFoo\"/>\n</types>\n", lex: c.lex} {
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		var o, e bytes.Buffer
		if code := Main([]string{xml, lex}, cli.Stdio{Out: &o, Err: &e}); code != c.code || o.String() != c.out || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want %d and %q", name, code, o.String(), e.String(), c.code, c.out)
		}
	}
}
