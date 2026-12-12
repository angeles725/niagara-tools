package edgeseed

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1243). The counter shape (a boolean field, an edge test of it in
// changed(), an empty started()) is a WARN row at the edge test, exit 1 under --strict; the rising, falling and != forms,
// a this. field and a test in a method that onExecute() calls are rows, a method nothing calls is not; a field assigned
// in started(), atSteadyState() or descendantsStarted(), a numeric memory, a slot, a never-assigned field, another
// method and a comment are clean; a waiver with a reason is an ADVISORY row, a bare marker waives nothing; test source
// is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
