package statusvalidity

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1259). A condition that tests isFault() and isNull() of one
// status expression and none of isDown(), isStale() or isDisabled() is a WARN row (!getStatus().isValid() is the fix); so is
// an isOk() of a getStatus() chain or a BStatus local that is assigned to ok, valid or good or tested in an if that skips,
// continues or returns; an isOk() inside an assertion or another call, an unknown receiver, a differently named variable,
// srcTest/, a part's test/ and a -wb or -se part are clean; a "// status-ok: <reason>" line directly above waives a row (a bare
// marker and a distant one do not); exit 1 under --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
