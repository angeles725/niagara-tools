package typespec

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// TestUnreadableOwnSourceIsExit3: the module's own module-include.xml and lexicons are sources, under the root
// and beside it (the sibling parts), so one that cannot be read is exit 3 with its path, never a clean run.
func TestUnreadableOwnSourceIsExit3(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	for name, locked := range map[string]string{
		"a lexicon under the root":   "Mine-rt/module.lexicon",
		"a lexicon of a sibling":     "Mine-wb/module.lexicon",
		"a sibling's module-include": "Mine-wb/module-include.xml",
		"a module-include under it":  "Mine-rt/module-include.xml",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := typeindex.Save(filepath.Join(dir, "idx"), indexed.FixtureIndex()); err != nil {
				t.Fatal(err)
			}
			for path, text := range map[string]string{
				"Mine-rt/src/A.java":         "class A {}\n",
				"Mine-rt/module.lexicon":     "a=b\n",
				"Mine-rt/module-include.xml": "<types><type name=\"A\"/></types>\n",
				"Mine-wb/module.lexicon":     "c=d\n",
				"Mine-wb/module-include.xml": "<types><type name=\"B\"/></types>\n",
			} {
				p := filepath.Join(dir, path)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			p := filepath.Join(dir, locked)
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
			var out, errs bytes.Buffer
			code := lint.Command(Spec())([]string{ID, "--version", "9.9.9.1", "--index-dir", dir + "/idx", dir + "/Mine-rt"},
				cli.Stdio{Out: &out, Err: &errs, Getenv: func(string) string { return "" }})
			all := out.String() + errs.String()
			if code != 3 || !strings.Contains(all, p) || !strings.Contains(strings.ToLower(all), "permission denied") {
				t.Errorf("exit %d, want 3 with %s and its cause:\n%s", code, p, all)
			}
		})
	}
}
