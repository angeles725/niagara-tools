package dynamicslotstore

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1254). unescaped-name: an add(name, value[, flags[, facets, cx]])
// on this, no receiver or a component (a name declared BXxx or assigned from a cast, new BXxx or get()) whose name argument is
// not a string literal, not null and holds no SlotPath.escape( call is a WARN row; a collection's add and a map's put are not.
// add-in-callback: such an add with a name that is not a literal, with no Flags.TRANSIENT argument, inside changed(Property),
// a do<Action> handler, a poll or message callback or a same-class method one of them calls, in a class with no remove( call,
// is a WARN row too (both rows on one call when the name is not escaped); a "// slot-store-ok: <reason>" line directly above
// waives a row (a bare marker and one that trails code do not); srcTest/ is not read; usage and the empty root. A name
// that is legal by construction ("a" + 1-based index, a trailing "?", getTypeName()) is no row, and add(int, x) is no slot add.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 11) }
