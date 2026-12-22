package deprecatedapi

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1255), each with its own small deprecated lists under data/. With
// --version <v> (a registered version, or its major.minor) the lint FAILs an import of a deprecated type and a use whose receiver
// resolves to the class of a deprecated member with the same arity: a static call or field through an imported (explicit or
// wildcard) class, an instance call on a name declared with such a class, an unqualified, this. or super. call in an in-file
// subclass, a constructor; a call that only shares a name (a List's add, toString) and an unresolved receiver give no row. With
// --next <w> the entries deprecated in w and not in v are WARN rows; the first row names the lists used. srcTest/ is not
// read; a Collection parameter given a class literal or an array is another overload, and given an unknown
// value is a WARN; a method the class itself declares with that name and arity is not the deprecated one; a root with no *.java is clean; a missing or unknown version and usage exit 3.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 13) }
