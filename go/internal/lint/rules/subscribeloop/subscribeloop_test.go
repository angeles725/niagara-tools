package subscribeloop

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1207, corpus B1271 §1271.3.3, B1474 §1474.7 K10), one per testdata/*.txt.
// rows holds the WARN rows (subscribe( in a for over a query result, a while over a cursor, a do loop, a forEach,
// a nested loop whose outer loop is capped); clean holds what never rows (a single call, a loop bounded by a
// literal, a constant or a limit, a counted cap that breaks out, a subList or limit() in the header, a
// subscribe-bound comment, comments and strings); strict, usage and empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 5) }
