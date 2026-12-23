package slotname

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
// indexed.FixtureIndex (version 9.9.9.1, written to <case>/idx before the run). A slot name used on a variable whose
// declared class the index knows (getSlot, get, set, getProperty, getAction, getTopic in Java; get, getSlot, set,
// invoke in BajaScript on a baja.$ value; the n= of a <p> with no t= and of an <a> in a .bog or palette) must be a
// slot of that class or a supertype: a name that is on none is a WARN (a dynamic slot is not in the index), a name
// that is a slot of another kind is a FAIL (a frozen slot holds the name). A property whose `// tridium-default:
// module:Type.slot` comment says it mirrors a Tridium default must carry the docSource default. With no index the
// exit is 4, never a pass. A `// slot-name-ok: <reason>` line above waives a Java or script row. A missing name on a
// variable of a base class (the value is a subclass) is no row; on a concrete type and in a class extending a base it is.
func TestGolden(t *testing.T) {
	command := lint.Command(Spec())
	golden.Runner{
		Cases: 13, AtLeast: true,
		Setup: func(t *testing.T, dir string, _ map[string]string) []string {
			x := indexed.FixtureIndex()
			for _, base := range []string{"javax.baja.sys.BStruct", "javax.baja.control.BControlPoint"} {
				x.Classes[base] = typeindex.Class{Super: "javax.baja.sys.BComplex"}
			}
			if _, err := typeindex.Save(filepath.Join(dir, "idx"), x); err != nil {
				t.Fatal(err)
			}
			return []string{"idx/"}
		},
		Main: func(_, args []string, s cli.Stdio) int { return command(append([]string{ID}, args...), s) },
	}.Run(t)
}
