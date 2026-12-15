package unboundedqueue

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1204). A no-argument Queue or CoalesceQueue in a file
// that names a Worker is a WARN row at the line of `new` (exit 1 under --strict), a qualified name and a split call
// included; a sized one is clean; a file with no Worker is clean; a call in a comment, a Javadoc or a string is not
// code; jdk.txt the JDK rows (an Executors factory, a LinkedBlockingQueue or Deque with no capacity, a
// ConcurrentLinkedQueue) in a file with no Worker, and the bounded forms clean; test source (srcTest/, a part's
// test/ and build/) is not read; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
