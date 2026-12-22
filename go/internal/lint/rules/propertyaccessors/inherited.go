// Which accessors a slot may get from a superclass, so that a redeclared inherited slot is not a finding.

package propertyaccessors

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// slotless are the javax.baja bases that declare no Property: nothing is inherited from them. BAbstractService is not
// one (status, faultCause, enabled).
var slotless = map[string]bool{"BObject": true, "BValue": true, "BSimple": true, "BComplex": true, "BStruct": true,
	"BComponent": true, "BFolder": true, "BUnrestrictedFolder": true}

// inherited adds to own the methods of c's superclasses declared in the same file, and names the superclass declared
// in another file that may hold more ("" when the chain ends at a slotless base or at Object).
func inherited(toks []javasrc.Token, classes []javasrc.Class, c javasrc.Class, own map[string]method) (map[string]method, string) {
	seen := map[string]bool{c.Name: true}
	up := c.Extends
walk:
	for up != "" && !seen[up] {
		seen[up] = true
		for _, k := range classes {
			if k.Name != up {
				continue
			}
			for name, m := range methods(toks, k.Body) {
				own[name] = method{public: m.public || own[name].public}
			}
			up = k.Extends
			continue walk
		}
		if !slotless[up] {
			return own, up
		}
		break
	}
	return own, ""
}

// overridden reports whether an @NiagaraProperty(name = "<name>", override = true) stands in the header tokens:
// Slot-o-Matic then writes the field only, and the superclass keeps the accessors.
func overridden(header []javasrc.Token, name string) bool {
	for i := 0; i+1 < len(header); i++ {
		if header[i].Text != "NiagaraProperty" || header[i+1].Text != "(" {
			continue
		}
		named, override := false, false
		for depth, j := 0, i+1; j < len(header); j++ {
			switch header[j].Text {
			case "(":
				depth++
			case ")":
				depth--
			case "name":
				named = named || depth == 1 && j+2 < len(header) && header[j+2].Text == `"`+name+`"`
			case "override":
				override = override || depth == 1 && j+2 < len(header) && header[j+2].Text == "true"
			}
			if depth == 0 {
				break
			}
		}
		if named && override {
			return true
		}
	}
	return false
}
