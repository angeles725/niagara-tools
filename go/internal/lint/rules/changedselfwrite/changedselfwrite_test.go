package changedselfwrite

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1269). Inside changed(Property p, ...) a branch that tests
// the property X itself (p == X, p.equals(X), X.equals(p)) and calls the setter of X (setX(...) or set(X, ...)) with no
// condition before the call that compares the new value with the current one (a != or !equals, an abs/< /> deadband
// that reads getX()) is a WARN row at the call, exit 1 under --strict; the same write guarded, a write of another
// property, a write on another receiver, a helper of the same class (one level) that writes unguarded (a row) or guarded
// (clean), and two branches that write each other unguarded (a row at each); a "// self-write-ok: <reason>" line directly
// above waives a call (a bare marker, a distant one and one that trails code do not); srcTest/ is not read; usage and the
// empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
