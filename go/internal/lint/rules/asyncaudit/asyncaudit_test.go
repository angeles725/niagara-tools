package asyncaudit

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1208, corpus B1471 §1471.3.4 item 2a, B1477 §1477.2), one per
// testdata/*.txt. warn holds the rows (a visible ASYNC action on the default post(); a post() override that queues
// an Invocation without the Context, one that does not queue an Invocation, and one whose Invocation ends in
// another name than its Context parameter); clean holds what never rows (HIDDEN, a post() override that queues
// new Invocation(this, action, arg, cx) under whatever name the Context parameter has, a handler that writes its
// own record through Sys.getAuditor(), a non-ASYNC action, a static-imported ASYNC); strict, usage and
// empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 5) }
