package jobsubmitcallback

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1268). A submit( on a job (a receiver constructed with
// new, or a variable or field typed as one) inside changed, added or removed (with a Property parameter), the handler of
// an action that a Clock.schedule* call names, a poll or ping callback, or a same-class method they call is a WARN row at
// the submit, exit 1 under --strict; the same submit in an operator action, a submit on an executor or the service, a
// comment and a string are clean; a "// job-submit-ok: <reason>" line directly above waives it (a bare marker, a distant
// one, one that trails code and a block comment do not); srcTest/ and a part's test/ and build/ are not read; usage and
// the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 9) }
