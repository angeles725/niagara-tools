package asyncargqueue

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1251, corpus B1316 §1316.1, B1238 §1238.4; module-best-practices §7 rule A2), one per
// testdata/*.txt. warn holds the rows (an action declared through the NiagaraAction annotation with Flags.ASYNC and a
// parameterType, hidden or not, a parameterType that is no plain class name, in a class with no post(Action, ...) override);
// clean holds what never rows (the same action in a class that overrides post(), an ASYNC action with no parameter, a hidden
// timer callback with no parameter, an action with a parameter that is not ASYNC, a comment and a string); static-import reads
// the named flag ASYNC; strict, usage and empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 6) }
