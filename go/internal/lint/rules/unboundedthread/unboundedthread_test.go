package unboundedthread

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1549). `new Thread(` and the Executors factories
// newCachedThreadPool, newFixedThreadPool and newSingleThreadExecutor are WARN rows (exit 1 under --strict); a bounded
// ThreadPoolExecutor, a mention in a comment or a string, a class of another name, a ThreadFactory's newThread and
// srcTest/ are clean; a marker with a reason on the line above or at the end of the line waives a row, a bare marker,
// one further up and one in a string do not; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
