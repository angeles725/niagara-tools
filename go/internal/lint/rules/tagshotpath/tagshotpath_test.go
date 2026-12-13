package tagshotpath

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1325). A .tags().get(, .tags().contains( or .relations() call
// inside changed(Property ...), the do<Name> handler of an action a Clock.schedule* call names, a poll or ping callback, a same-class
// method one of them calls, or the body of a for, while, do or forEach( loop is a WARN row; the same call in started() (loops
// included), in a plain method, a slot read, a name that is no call of the tag API, a string and a comment are clean; a
// `// tags-hot-path-ok: <reason>` line above waives a row, a bare or trailing marker does not; srcTest/; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
