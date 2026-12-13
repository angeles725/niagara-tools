package setteraction

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1267). (a) A visible @NiagaraAction named set<Upper> whose do<Name> handler
// is one slot assignment (a set call or a field assignment) is a WARN row on the handler; an action named reset whose handler clears
// counters, a name that is set followed by a lower-case letter, a HIDDEN action, a handler of several statements and an action with
// no handler in the file are clean. (b) In changed(Property p, ...), a branch for p == X that sets X back to false (setX(false...),
// set(X, BBoolean.FALSE), setBoolean(X, false...)) is a WARN row; a branch that sets another property, sets X to true or does not
// test p is clean. A `// setter-action-ok: <reason>` line directly above the handler or the write waives a row, a bare or trailing
// marker does not; srcTest/; --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
