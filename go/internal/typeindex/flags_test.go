package typeindex

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const flagBajadoc = `<bajadoc version="2.0"><class qualifiedName="x.alpha.BFlag" name="BFlag">
<property name="stated" flags="st"><type class="x.core.BBoolean"/></property>
<property name="none" flags=""><type class="x.core.BBoolean"/></property>
<property name="silent"><type class="x.core.BBoolean"/></property>
<property name="filled"><type class="x.core.BBoolean"/></property>
<property name="zero"><type class="x.core.BBoolean"/></property>
<property name="constant"><type class="x.core.BBoolean"/></property>
<action name="go" flags="ca"></action>
<topic name="fired" flags="h"><eventType><type class="x.core.BString"/></eventType></topic>
</class></bajadoc>`

const flagSource = `package x.alpha;

@NiagaraProperty(name = "stated", type = "BBoolean", flags = Flags.HIDDEN)
@NiagaraProperty(name = "none", type = "BBoolean", flags = Flags.HIDDEN)
@NiagaraProperty(name = "silent", type = "BBoolean")
@NiagaraProperty(name = "filled", type = "BBoolean", flags = Flags.OPERATOR | Flags.READONLY)
@NiagaraProperty(name = "zero", type = "BBoolean", flags = 0)
@NiagaraProperty(name = "constant", type = "BBoolean", flags = Flags.SUMMARY | OWN_FLAGS)
@NiagaraProperty(name = "added", type = "BBoolean", flags = javax.baja.sys.Flags.NO_AUDIT|Flags.USER_DEFINED_1)
public class BFlag
{
}
`

// The bajadoc states a slot's flags; an annotation is read only where the bajadoc is silent; what neither states
// stays unknown ("") and is never "none" ("-").
func TestBuildReadsSlotFlags(t *testing.T) {
	t.Parallel()
	home, bajadoc, source := fabricate(t)
	write(t, filepath.Join(bajadoc, "alpha-rt", "x", "alpha", "BFlag.bajadoc"), flagBajadoc)
	write(t, filepath.Join(source, "alpha-rt", "x", "alpha", "BFlag.java"), flagSource)
	x, err := Build(Sources{Home: home, Bajadoc: []string{bajadoc}, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if !x.Flags {
		t.Error("a built index does not say it records flags")
	}
	got := x.Classes["x.alpha.BFlag"].Slots
	for name, want := range map[string]string{"stated": "ts", "none": "-", "silent": "", "filled": "ro",
		"zero": "-", "constant": "", "added": "A1", "go": "ac", "fired": "h"} {
		if got[name].Flags != want {
			t.Errorf("flags of %s = %q, want %q", name, got[name].Flags, want)
		}
	}
}

func TestFlagNames(t *testing.T) {
	t.Parallel()
	for letters, want := range map[string][]string{"": nil, "-": nil, "rtso": {"READONLY", "TRANSIENT",
		"SUMMARY", "OPERATOR"}, "A1z": {"NO_AUDIT", "USER_DEFINED_1", "z"}} {
		if got := FlagNames(letters); !slices.Equal(got, want) {
			t.Errorf("FlagNames(%q) = %v, want %v", letters, got, want)
		}
	}
}

// An index written before flags were recorded still loads, and says it has none.
func TestOpenAnIndexWithoutFlags(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := `{"version":"4.15","classes":{"x.BA":{"slots":{"on":{"kind":"property","type":"x.BBoolean"}}}}}`
	if err := os.WriteFile(filepath.Join(dir, "4.15.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	x, err := Open(dir, "4.15")
	if err != nil {
		t.Fatal(err)
	}
	if x.Flags || x.Classes["x.BA"].Slots["on"].Flags != "" {
		t.Errorf("old index: %v %+v", x.Flags, x.Classes["x.BA"].Slots["on"])
	}
}
