package outputimagedefault

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1249). A class that holds a primitive array initialised by `new T[n]` or a
// `{...}` list, or an int bit field named like an output image, initialised to a literal, and passes it whole to a send/write/transmit/push/
// flush call from a Clock.schedule* ticket handler, a poll callback, run() or a method they call, with no written/known/valid/touched mark
// named before the send, is a WARN row on the field; the same class with a mark tested before the send, a class that assigns the field
// elsewhere or Arrays.fill()s it, a field with no initialiser, a static table, a send from a method no periodic callback calls and a
// call that is no send are clean. A `// output-image-ok: <reason>` line above the field waives a row, a bare or trailing marker does
// not; srcTest/; --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 10) }
