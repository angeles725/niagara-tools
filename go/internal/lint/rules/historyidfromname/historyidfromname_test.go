package historyidfromname

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1302). A BHistoryId.make( whose argument is a concatenation
// (or String.format) holding getName(), getDisplayName(), a slot path or a variable named like a name is a WARN row at its
// line; a fixed id, a concatenation of a counter and a lone name are clean; a class that stores an id in a BHistoryId
// property (a newProperty( with BHistoryId, a type = "BHistoryId" annotation, a BHistoryId get...() getter) is clean; a
// `// history-id-name-ok: <reason>` line above waives a row, a bare or trailing marker does not; srcTest/; usage and the
// empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
