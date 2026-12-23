package nonexistentapi

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1558). A BJobs. use is a FAIL row; a postAsync call on
// a BWorker (qualified by the type, a typed variable, getWorker(), or a bare call in a same-file subclass that
// declares no postAsync) is a FAIL row; postAsync on a network or device, or one the file declares itself, is clean;
// a getWorker() that returns another type, or may (not declared here, unknown superclass), is a WARN; a name in a
// comment or a string is not code; srcTest/ is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
