package certexpiryalarm

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1244). A stock bog WARNs once per certificate, named by its alias or
// its slot name, at the expiry point (at the certificate when it has none); an expiry point with an alarm:AlarmSourceExt
// child is clean, the type resolved through the bog's m="prefix=module" declarations (a vendor AlarmSourceExt of another
// module is not it); a Services container with no nss:SecurityService is one row; a bog with no Services container is
// not a station file; a malformed bog is exit 3; --strict; usage and a
// directory with no *.bog.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
