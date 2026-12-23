package typeindex

import "testing"

func build(t *testing.T) *Index {
	t.Helper()
	home, bajadoc, source := fabricate(t)
	x, err := Build(Sources{Home: home, Bajadoc: []string{bajadoc}, Source: source})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return x
}

// TestBuildTypes: module:Type -> class from every module.xml, a jar with no module.xml is skipped, and the version is
// the one of the baja-less install's first module that carries one (alpha: 9.9.9.1).
func TestBuildTypes(t *testing.T) {
	t.Parallel()
	x := build(t)
	want := map[string]string{"alpha:Base": "x.alpha.BBase", "alpha:Point": "x.alpha.BPoint", "core:Obj": "x.core.BObj"}
	if len(x.Types) != len(want) {
		t.Errorf("types = %v, want %v", x.Types, want)
	}
	for spec, class := range want {
		if got, ok := x.Class(spec); !ok || got != class {
			t.Errorf("Class(%q) = %q, %v; want %q", spec, got, ok, class)
		}
	}
	if _, ok := x.Class("alpha:Missing"); ok {
		t.Error("Class(alpha:Missing) found a type that is not registered")
	}
	m := x.Modules["alpha"]
	if m.Vendor != "Tridium" || m.Version != "9.9.9.1" || m.Profile != "rt" || m.Depends["core"] != "9.9.9" {
		t.Errorf("module alpha = %+v", m)
	}
	if !x.HasModule("core") || x.HasModule("nope") || x.Version != "9.9.9.1" {
		t.Errorf("HasModule/Version wrong: version %q", x.Version)
	}
}

// TestBuildSlots: kind, type and the superclass come from the bajadoc, a method is not a slot.
func TestBuildSlots(t *testing.T) {
	t.Parallel()
	x := build(t)
	base := x.Classes["x.alpha.BBase"]
	if base.Super != "x.core.BObj" || x.Classes["x.alpha.BPoint"].Super != "x.alpha.BBase" {
		t.Errorf("supers: %q, %q", base.Super, x.Classes["x.alpha.BPoint"].Super)
	}
	want := map[string]Slot{
		"enabled": {Kind: Property, Type: "x.core.BBoolean", Default: "true", Flags: "s"},
		"reset":   {Kind: Action, Type: "x.core.BInt", Default: "BInt.make(1)", Flags: "o"},
		"fired":   {Kind: Topic, Type: "x.core.BString", Flags: "-"},
		"ratio":   {Kind: Property, Type: "BDouble", Default: "BDouble.make(0.5)"},
	}
	if len(base.Slots) != len(want) {
		t.Errorf("slots = %v, want %v", base.Slots, want)
	}
	for name, w := range want {
		if got := base.Slots[name]; got != w {
			t.Errorf("slot %s = %+v, want %+v", name, got, w)
		}
	}
}

// TestBuildWithoutSource: no docSource, no defaults, the slots are the bajadoc's.
func TestBuildWithoutSource(t *testing.T) {
	t.Parallel()
	home, bajadoc, _ := fabricate(t)
	x, err := Build(Sources{Home: home, Bajadoc: []string{bajadoc}})
	if err != nil {
		t.Fatal(err)
	}
	if got := x.Classes["x.alpha.BBase"].Slots["enabled"]; got.Default != "" || got.Kind != Property {
		t.Errorf("enabled = %+v", got)
	}
	if _, ok := x.Classes["x.alpha.BBase"].Slots["ratio"]; ok {
		t.Error("a source-only slot appeared without a docSource")
	}
}

// TestBuildErrors: an install with no module.xml at all is an error, never an empty index.
func TestBuildErrors(t *testing.T) {
	t.Parallel()
	if _, err := Build(Sources{Home: t.TempDir()}); err == nil {
		t.Error("Build of a home with no modules/ succeeded")
	}
	dir := t.TempDir()
	writeJar(t, dir+"/modules/a.jar", "")
	if _, err := Build(Sources{Home: dir}); err == nil {
		t.Error("Build of a home whose jars hold no module.xml succeeded")
	}
	dir = t.TempDir()
	writeJar(t, dir+"/modules/a.jar", "<module moduleName=")
	if _, err := Build(Sources{Home: dir}); err == nil {
		t.Error("Build of a malformed module.xml succeeded")
	}
}
