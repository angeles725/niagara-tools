package spapollrate

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: hand-written cases (issue #1207, corpus B1474 §1474.7 K8), one per testdata/*.txt. rows holds the
// WARN rows (setInterval and a recurring setTimeout under the floor with no pausing visibilitychange handler, an
// interval read from a const, one that is not readable, an inline <script>); config the delays read as cfg.pollMs
// from a property of another rc/ file (one value is read, two values or none stay not readable); clean holds what
// never rows (an interval at or over the floor, a handler that clears the interval or stops the poll, one that
// cannot be resolved, a one-shot setTimeout, comments and strings); floor the --min-interval-ms option; strict,
// usage and empty-root the argument contract.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 7) }
