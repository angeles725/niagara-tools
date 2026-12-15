package wsplacement

import (
	"os"
	"path/filepath"
)

// withoutSiblingValues drops the properties whose type's own source, <dir>/<Type>.java, extends a value base
// (valueBase): a struct or an enum held as a property is a value, never a wire-sheet child (#1636). A type with no
// readable sibling source is kept, so the row stays advisory rather than silent.
func withoutSiblingValues(dir string, props []frozenProp) []frozenProp {
	kept := props[:0]
	for _, p := range props {
		b, err := os.ReadFile(filepath.Join(dir, p.typ+".java"))
		if err == nil && valueBase.Match(b) {
			continue
		}
		kept = append(kept, p)
	}
	return kept
}
