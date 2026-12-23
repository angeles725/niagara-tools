package auditortamper

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1209). A reference to Sys.setAuditor, Nre.auditor or
// Nre.setSecurityAuditor (also package-qualified, in an import-free chain, as an assignment or a read) in main source is a FAIL
// row at the line, exit 1 with or without --strict; the same text in a comment, a Javadoc or a string, another class's
// setAuditor, getAuditor, srcTest/ and a part's test/ and build/ are clean; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
