package failedreaddefault

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1260). In a method that returns a number and reads a status value
// (getValue, getNumeric, getOut, getStatus or a slot get), a `return 0`, `0.0` or `0.0f` in a branch for `== null`, isFault(),
// isNull(), isDown(), isStale(), isDisabled() or `!isValid()`, or the zero arm of a ternary that tests one, is a WARN row; `return
// Double.NaN`, a zero returned as the sum of an empty list (no status branch), a method with no status read, a non-number
// return type, a test and a string are clean; a `// failed-read-ok: <reason>` line above the return turns the row into an INFO row
// that prints the reason, a bare or trailing marker does not; srcTest/; --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 11) }
