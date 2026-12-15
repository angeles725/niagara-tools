package typespec

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGoldenLexiconFloor: the lexicon key check and the dependency checks (issue #1557), against the small index
// testdata/index.json (invented names, version 9.9.9.1; testdata/index-nolex.json is the same without lexicon, for a
// case whose tree holds a file called nolex). Per check one case with a hit and one that is clean: a key that the
// module's own lexicon or the registry's has is clean, one that neither has is a FAIL (a registry module) or a WARN
// (the module's own lexicon); a floor above what the install provides is a FAIL, one below its major.minor a WARN;
// a type of a module the part's build script does not declare is a WARN.
func TestGoldenLexiconFloor(t *testing.T) {
	command := lint.Command(Spec())
	golden.Runner{
		Dir: "testdata/lexfloor", Cases: 9, AtLeast: true,
		Setup: func(t *testing.T, dir string, _ map[string]string) []string {
			src := "testdata/index.json"
			if _, err := os.Stat(filepath.Join(dir, "nolex")); err == nil {
				src = "testdata/index-nolex.json"
			}
			data, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dir, "idx"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "idx", "9.9.9.1.json"), data, 0o644); err != nil {
				t.Fatal(err)
			}
			return []string{"idx/"}
		},
		Main: func(_, args []string, s cli.Stdio) int { return command(append([]string{ID}, args...), s) },
	}.Run(t)
}
