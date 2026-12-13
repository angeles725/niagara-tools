package noauditvisible

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1208, corpus B1471 §1471.3.4 item 3), one per testdata/*.txt. fail holds
// the FAIL rows (a visible action and a property with Flags.NO_AUDIT, in the annotation form and in a newAction or
// newProperty call, a qualified or static-imported flag); clean holds what never rows (a hidden timer callback with
// HIDDEN | ASYNC | NO_AUDIT, a hidden slot, a slot with no such flag, a flag in a comment or a string, a numeric
// flags value); waiver the waiver forms (a reason: a WARN that prints it, on the annotation's line or the comment
// line above; a bare marker or a marker further up: the FAIL stands); usage and empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 5) }
