package typespec

import (
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1557), each run against the invented index of
// indexed.FixtureIndex
// (version 9.9.9.1, written to <case>/idx before the run). A module:Type in a type context (Sys.getType, @AgentOn, a
// BQL from clause,
// a .bog/.palette t= attribute, an <on type> of module-include.xml, baja.$ in script) that names a module of the
// registry and a type it
// does not have is a FAIL, with the nearest type names; a module the registry lacks is a WARN; the same text in any
// other string is a
// WARN only when its module is in the registry. A module's own specs are checked against its module-include.xml. With
// no index the
// exit is 4, never a pass. A `// type-spec-ok: <reason>` line above waives a row.
func TestGolden(t *testing.T) {
	command := lint.Command(Spec())
	golden.Runner{
		Cases: 14, AtLeast: true,
		Setup: func(t *testing.T, dir string, _ map[string]string) []string {
			if _, err := typeindex.Save(filepath.Join(dir, "idx"), indexed.FixtureIndex()); err != nil {
				t.Fatal(err)
			}
			return []string{"idx/"}
		},
		Main: func(_, args []string, s cli.Stdio) int { return command(append([]string{ID}, args...), s) },
	}.Run(t)
}
