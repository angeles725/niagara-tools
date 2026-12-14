package readunsubscribed

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1558). A readUnsubscribed that polls or sends
// (directly, or through a helper of its class) and calls no unregister is a WARN row, exit 1 under --strict; one that
// unregisters (scheduler unsubscribe, COV unregister), one that only logs, one with a read-unsubscribed-ok marker with
// a reason directly above the call, and a method of another name are clean; a bare marker is not a waiver; srcTest/
// is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
