package trustalltls

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1237). Each pattern of the package comment is a FAIL row at its
// line (a named and an anonymous trust manager, an always-true hostname verifier as a lambda, an anonymous class and
// a class, an ExemptionApprover and a setExemptionApprover call, a KeyStore loaded from a file); the platform socket
// factory, a cast, load(null, null), a host-checking verifier, a comment and a string are clean; a `lint-ok: <reason>`
// line above is a WARN that prints the reason, a bare or distant marker waives nothing; test source and a -wb part
// are not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 6) }
