package indexed

import "github.com/angeles725/niagara-tools/go/internal/typeindex"

// FixtureVersion is the version of FixtureIndex.
const FixtureVersion = "9.9.9.1"

// FixtureIndex is the tiny invented index the lint tests run against (no Tridium data): modules alpha, core and baja,
// the types alpha:Base, alpha:Point (extends Base), core:Obj, baja:Component and baja:Folder, and the slots enabled,
// reset, fired, out, ratio and status. alpha:Extra is registered with no class entry (an unindexed class). Names are
// invented.
func FixtureIndex() *typeindex.Index {
	return &typeindex.Index{
		Version: FixtureVersion,
		Modules: map[string]typeindex.Module{
			"alpha": {Vendor: "Tridium", Version: FixtureVersion},
			"core":  {Vendor: "Tridium", Version: FixtureVersion},
			"baja":  {Vendor: "Tridium", Version: FixtureVersion},
		},
		Types: map[string]string{
			"alpha:Base": "x.alpha.BBase", "alpha:Point": "x.alpha.BPoint", "alpha:Extra": "x.alpha.BExtra",
			"core:Obj": "x.core.BObj", "baja:Component": "javax.baja.sys.BComponent",
			"baja:Folder": "javax.baja.util.BFolder",
		},
		Classes: map[string]typeindex.Class{
			"x.core.BObj":             {},
			"x.core.BLex":             {Super: "x.core.BObj"},
			"javax.baja.sys.BComplex": {Super: "x.core.BObj"},
			"javax.baja.sys.BComponent": {Super: "javax.baja.sys.BComplex", Slots: map[string]typeindex.Slot{
				"status": {Kind: typeindex.Property, Type: "x.core.BStatus"},
			}},
			"javax.baja.util.BFolder": {Super: "javax.baja.sys.BComponent"},
			"x.alpha.BBase": {Super: "javax.baja.sys.BComplex", Slots: map[string]typeindex.Slot{
				"enabled": {Kind: typeindex.Property, Type: "x.core.BBoolean", Default: "true"},
				"reset":   {Kind: typeindex.Action},
				"fired":   {Kind: typeindex.Topic},
			}},
			"x.alpha.BPoint": {Super: "x.alpha.BBase", Slots: map[string]typeindex.Slot{
				"out":   {Kind: typeindex.Property, Type: "x.core.BDouble"},
				"ratio": {Kind: typeindex.Property, Type: "x.core.BDouble", Default: "BDouble.make(0.5)"},
			}},
		},
	}
}
