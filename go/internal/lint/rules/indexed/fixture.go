package indexed

import "github.com/angeles725/niagara-tools/go/internal/typeindex"

// FixtureVersion is the version of FixtureIndex.
const FixtureVersion = "9.9.9.1"

// FixtureIndex is the tiny invented index the lint tests run against (no Tridium data): modules alpha and core, the
// types alpha:Base,
// alpha:Point (extends Base), core:Obj and core:Folder, and the slots enabled, reset, fired, out. Names are invented.
func FixtureIndex() *typeindex.Index {
	return &typeindex.Index{
		Version: FixtureVersion,
		Modules: map[string]typeindex.Module{
			"alpha": {Vendor: "Tridium", Version: FixtureVersion},
			"core":  {Vendor: "Tridium", Version: FixtureVersion},
		},
		Types: map[string]string{
			"alpha:Base": "x.alpha.BBase", "alpha:Point": "x.alpha.BPoint", "alpha:Extra": "x.alpha.BExtra",
			"core:Obj": "x.core.BObj", "core:Folder": "x.core.BFolder", "core:Comp": "x.core.BComp",
		},
		Classes: map[string]typeindex.Class{
			"x.core.BObj": {},
			"x.core.BComp": {Super: "x.core.BObj", Slots: map[string]typeindex.Slot{
				"status": {Kind: typeindex.Property, Type: "x.core.BStatus"},
			}},
			"x.core.BFolder": {Super: "x.core.BComp"},
			"x.alpha.BBase": {Super: "x.core.BObj", Slots: map[string]typeindex.Slot{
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
