package typeindex

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSlotLookup: a slot is found on the class or a superclass; a name that is on none is Missing only when the whole
// chain is indexed; a class or a chain link that is not indexed is Unknown (never Missing).
func TestSlotLookup(t *testing.T) {
	t.Parallel()
	x := build(t)
	tests := []struct {
		class, slot string
		res         Result
		kind        string
		from        string
	}{
		{"x.alpha.BPoint", "out", Found, Property, "x.alpha.BPoint"},
		{"x.alpha.BPoint", "enabled", Found, Property, "x.alpha.BBase"},
		{"x.alpha.BPoint", "reset", Found, Action, "x.alpha.BBase"},
		{"x.alpha.BPoint", "fired", Found, Topic, "x.alpha.BBase"},
		{"x.alpha.BPoint", "nope", Missing, "", ""},
		{"x.core.BObj", "enabled", Missing, "", ""},
		{"x.other.BUnknown", "enabled", Unknown, "", ""},
	}
	for _, tt := range tests {
		s, from, res := x.Slot(tt.class, tt.slot)
		if res != tt.res || s.Kind != tt.kind || from != tt.from {
			t.Errorf("Slot(%s, %s) = %+v from %q, %v; want %v %q from %q",
				tt.class, tt.slot, s, from, res, tt.res, tt.kind, tt.from)
		}
	}
	x.Classes["x.alpha.BBroken"] = Class{Super: "x.gone.BGone"}
	if _, _, res := x.Slot("x.alpha.BBroken", "enabled"); res != Unknown {
		t.Errorf("a chain with an unindexed link: %v, want Unknown", res)
	}
	x.Classes["x.alpha.BLoop"] = Class{Super: "x.alpha.BLoop"}
	if _, _, res := x.Slot("x.alpha.BLoop", "enabled"); res != Unknown {
		t.Errorf("a superclass cycle: %v, want Unknown", res)
	}
}

// TestSlotsOf: every slot of a class and its supers, nearest declaration first, for the action listing of #1271.
func TestSlotsOf(t *testing.T) {
	t.Parallel()
	x := build(t)
	var got []string
	for _, s := range x.SlotsOf("x.alpha.BPoint", Action) {
		got = append(got, s.Name+"@"+s.Class)
	}
	if strings.Join(got, ",") != "reset@x.alpha.BBase" {
		t.Errorf("action slots = %v", got)
	}
	if n := len(x.SlotsOf("x.alpha.BPoint", "")); n != 5 {
		t.Errorf("all slots of BPoint = %d, want 5", n)
	}
}

func TestStoreRoundTripAndResolve(t *testing.T) {
	t.Parallel()
	x := build(t)
	dir := t.TempDir()
	path, err := Save(dir, x)
	if err != nil || filepath.Base(path) != "9.9.9.1.json" {
		t.Fatalf("Save = %q, %v", path, err)
	}
	for _, v := range []string{"9.9.9.1", "9.9", "9"} {
		got, err := Open(dir, v)
		if err != nil || got.Types["alpha:Point"] != "x.alpha.BPoint" ||
			got.Classes["x.alpha.BBase"].Slots["reset"].Kind != Action {
			t.Errorf("Open(%q) = %v", v, err)
		}
	}
	for _, v := range []string{"9.8", "9.9.9.10", "", "../9.9.9.1"} {
		if _, err := Open(dir, v); !errors.Is(err, ErrNotAvailable) {
			t.Errorf("Open(%q) error = %v, want ErrNotAvailable", v, err)
		}
	}
	if _, err := Open(filepath.Join(dir, "none"), "9.9"); !errors.Is(err, ErrNotAvailable) {
		t.Errorf("a missing directory: %v", err)
	}
	if !strings.Contains(ErrNotAvailable.Error(), "type index not available, run type-index") {
		t.Errorf("message = %q", ErrNotAvailable)
	}
}

// TestOpenPicksNewestPrefix: "9.9" with two versions indexed takes the greater one; a corrupt file is an error, not a
// skip.
func TestOpenPicksNewestPrefix(t *testing.T) {
	t.Parallel()
	x := build(t)
	dir := t.TempDir()
	Save(dir, x)
	x.Version = "9.9.10.2"
	Save(dir, x)
	got, err := Open(dir, "9.9")
	if err != nil || got.Version != "9.9.10.2" {
		t.Fatalf("Open(9.9) = %v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "9.9.10.2.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, "9.9.10.2"); err == nil || errors.Is(err, ErrNotAvailable) {
		t.Errorf("a corrupt index: %v, want a parse error", err)
	}
}

func TestDir(t *testing.T) {
	t.Setenv("NIAGARA_TYPEINDEX_DIR", "")
	t.Setenv("XDG_CACHE_HOME", "/x/cache")
	if got := Dir(os.Getenv); got != "/x/cache/niagara-tools/typeindex" {
		t.Errorf("Dir = %q", got)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "/h")
	if got := Dir(os.Getenv); got != "/h/.cache/niagara-tools/typeindex" {
		t.Errorf("Dir = %q", got)
	}
	t.Setenv("NIAGARA_TYPEINDEX_DIR", "/own")
	if got := Dir(os.Getenv); got != "/own" {
		t.Errorf("Dir = %q", got)
	}
}
