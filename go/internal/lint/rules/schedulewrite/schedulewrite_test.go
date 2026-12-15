package schedulewrite

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1554). A time range built with no value, and a special
// event written in a file with no save, are WARN rows (exit 1 under --strict); a range with a value, a file that names
// effectiveValue or a trigger schedule, a file that saves, a -ux or -wb part, a comment or a string, a declaration
// and srcTest/ are clean; a reasoned marker above the line or at its end waives a row, a bare marker, one further up
// and one in a string do not; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
