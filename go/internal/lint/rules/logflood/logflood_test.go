package logflood

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1205, corpus B1474 §1474.7 K4), one per testdata/*.txt. warn holds the
// rows (changed(), a scheduled tick and a per-message handler that log at INFO, WARNING or SEVERE with no state
// guard, through a Logger call or log(Level.X, ...)); clean holds what never rows (a guard that compares against a
// remembered state, a FINE call, started(), a method that is no hot path, comments and strings); strict, usage
// and empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 5) }
