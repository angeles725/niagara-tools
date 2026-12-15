package ordtargetcontext

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1257). A permission test (canRead, canWrite, canInvoke) on an
// OrdTarget that was resolved with no Context (resolve(base), resolve(base, null), get(), get(base): a variable assigned from
// one in the method, or the call chain itself) is a WARN row at the test, one per line; the same with the WebOp or the
// action's cx is clean; cx.getUser() or a bare getUser() followed by a call, in a do<Action> or changed body with no null test
// of the Context or of getUser() before it, is a WARN row; a "// ord-context-ok: <reason>" line directly above turns a row
// into an ADVISORY row that prints the reason (it never counts under --strict; a bare marker does nothing); srcTest/ is not
// read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 9) }
