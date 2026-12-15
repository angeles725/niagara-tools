package migrationreadiness

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1574). One case per category (security-manager,
// jvm-internals, reflection, javaee-removed, thread-stop, finalizer, java8-flags) with its row text and the summary
// row (count per category, effort); a clean module prints nothing; a --release in the build file silences java8-flags;
// srcTest/ is not read; --strict exits 1 on a row; the usage and the empty root are exit 3.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 12) }

func TestEffort(t *testing.T) {
	for n, want := range map[int]string{1: "S", 5: "S", 6: "M", 25: "M", 26: "L", 400: "L"} {
		if got := effort(n); got != want {
			t.Errorf("effort(%d) = %s, want %s", n, got, want)
		}
	}
}
