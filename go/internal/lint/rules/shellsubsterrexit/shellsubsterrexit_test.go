package shellsubsterrexit

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt. SE1: a script with set -e (alone, in a bundle, as -o
// errexit or on its shebang) and no shopt -s inherit_errexit that takes a value through $(...) from a pipeline or
// from a function it defines WARNs once, at the first such substitution, counting the others; shopt -s
// inherit_errexit, a script without set -e, and a $(...) with neither a pipeline nor a script function ($(date +%F),
// ||, &&, $((..)), a redirection, a function name as an argument) are clean; comments, single quotes, heredoc
// bodies and double-quoted text are not code; a substitution nested in quotes or in another substitution is its own;
// --strict; the empty root and usage.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 10) }
