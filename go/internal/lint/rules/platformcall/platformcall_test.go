package platformcall

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1554). A host call or a PlatformDaemon.make( in a
// handler with no permission check before it, and a PlatformDaemon.make( in a lifecycle callback, are WARN rows (exit 1
// under --strict); a guarded call, a method with no caller, a file that names no platform type, a lambda or anonymous
// class in a callback, a -wb part, a comment or a string and srcTest/ are clean; a reasoned marker above the line or at
// its end waives a row, a bare marker, one further up and one in a string do not; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
