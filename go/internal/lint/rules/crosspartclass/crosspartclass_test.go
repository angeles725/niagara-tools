package crosspartclass

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1265). A Class.forName("<literal>") or loadClass("<literal>")
// in an -rt part whose literal names a class of a package that a -ux or -wb part of the same module root declares is a WARN
// row at the call, exit 1 under --strict; a JDBC driver, the rt part's own classes, a package that rt also declares, a
// computed name, a call in a comment or a string, srcTest/ and a part's test/ and build/, a ux or wb part naming its own
// classes, and the ux part of another module are clean; a "// cross-part-ok: <reason>" line directly above waives it (a bare
// marker, a distant one and one that trails code do not); usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 6) }
