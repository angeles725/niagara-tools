package noforcedgc

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1326). Each of the three forms (System.gc(),
// Runtime.getRuntime().gc(), Runtime.gc()) is a WARN row, exit 1 under --strict; a call with a gc-ok marker that
// names a reason on the comment line above is clean, a bare marker, a marker two lines up and a marker that
// trails code are not; a call in a comment, a Javadoc, a string or a text block is not code; a call in test
// source (srcTest/, a part's test/ and build/) is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
