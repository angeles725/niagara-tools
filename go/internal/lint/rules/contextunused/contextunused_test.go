package contextunused

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1240). A do<X>, a @NiagaraRpc method, a method of a
// BIServerSideCallHandler class and run(Context) of a BSimpleJob that call a one-argument setter or a two-argument set
// on another component and never name their Context are WARN rows at the method name (exit 1 under --strict); passing
// cx, writing only this, using cx anywhere, a JDK setter, a private or static handler method and a method with no
// Context are clean; a waiver with a reason is an ADVISORY row that never fails, a bare marker waives nothing; test
// source and a -wb part are not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
