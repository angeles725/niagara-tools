package bajascriptcalls

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1261). In a file that is BajaScript (it names baja) a set( with
// one argument that is not an object literal, on a receiver that is a Promise callback parameter, a variable initialised from
// baja, or a name the file never declares, is a WARN row; so is a slot-and-literal value in an object literal given to set( or
// invoke(, an ok: or fail: callback in an object literal given to a BajaScript call, baja.lex( and .getValueOf(. The promise
// form, a baja value, a Map's set, a generated setter, a file that is not BajaScript, *.min.js, vendor, node_modules and build
// are clean; a "// bajascript-ok: <reason>" line directly above waives a row (a bare marker, a distant one and one that
// trails code do not); exit 1 under --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
