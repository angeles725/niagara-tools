package jobresultcap

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1328). An add( on the job itself with 2, 3 or 5 arguments
// inside a for, while, do or forEach in a class that extends BSimpleJob or BJob (or a same-file subclass) is a WARN row
// unless the class names a cap (a max/limit/cap identifier, or a break on a numeric count), the loop is bounded by a
// number or an upper-case constant, or a `// job-cap-ok: <reason>` comment line is directly above the add; a bare marker,
// a trailing one and a further-up one do not waive; a class that is no job, another receiver's add, srcTest/; usage and
// the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
