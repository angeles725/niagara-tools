package codelinkcheck

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1253). A method that calls .linkTo( with three or four
// arguments or constructs new BLink( (also fully qualified, in a lambda or in a constructor) and never calls checkLink(
// is a WARN row at the first trigger, exit 1 under --strict; the same method with checkLink( is clean; a linkTo( of
// another arity, a declaration, a comment and a string are not triggers; a -wb part, srcTest/ and a part's test/ and
// build/ are not read; a "// link-check-ok: <reason>" line above the method waives it (a bare marker, a distant one and
// one that trails code do not); usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
