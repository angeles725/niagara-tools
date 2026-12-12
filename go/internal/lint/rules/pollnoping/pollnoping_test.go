package pollnoping

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1246). In a module with a BProxyExt subclass (or a BIPollable class) a
// readFail( in the catch of a timeout or I/O exception, in the then-branch of `if (x == null)` or in the else of
// `if (x != null)` is a WARN row at the call (exit 1 under --strict) when no class of the module calls pingFail( or
// ping() outside doPing; a pingFail( in doPing alone does not clear it, one anywhere else does; a readFail in another
// kind of catch or no branch is not a row; a module with no proxy extension and no pollable class gives no row;
// test source is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
