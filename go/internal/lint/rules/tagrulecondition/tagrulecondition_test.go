package tagrulecondition

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1325). A BTagRule created with no setCondition( or "condition" in
// the file, and a palette or bog element whose type ends in TagRule with no condition child, are WARN rows; a HasAncestor or
// HasRelation condition in a rule that is not scoped (Java: a file with new BTagRule( and no new BScopedTagRule(; XML: under an
// element of type TagRule, not ScopedTagRule) is a WARN row; an Or of more than --max-or terms (default 6) is a WARN row; a
// `tag-rule-ok: <reason>` comment line above waives a row, a bare marker does not; a malformed palette is exit 3; usage and the
// empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 9) }
