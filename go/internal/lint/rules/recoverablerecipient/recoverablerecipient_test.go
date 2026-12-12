package recoverablerecipient

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1238). A `return false` inside a catch of sendAlarm in a class that
// extends BRecoverableRecipient (or a same-file subclass) is a WARN row at the return, exit 1 under --strict; a
// rethrow, a return false outside a catch and a class that is no recoverable recipient are clean; with --target-version
// below 4.15.6 a direct subclass with no one-retry comment and no queue field is a WARN, and 4.15, 4.15.6 and above are
// not below; a bad version is exit 3; test source is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }

// TestBelow: the version gate compares over the parts given.
func TestBelow(t *testing.T) {
	for v, want := range map[string]bool{"4.14": true, "4.14.0.162": true, "4.13.2.18": true, "4.15": false, "4.15.5": true,
		"4.15.6": false, "4.15.6.20": false, "4.16": false, "5.0": false, "4": false, "x": false, "": false} {
		if got := below(v); got != want {
			t.Errorf("below(%q) = %v, want %v", v, got, want)
		}
	}
}
