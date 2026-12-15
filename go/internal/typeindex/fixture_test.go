package typeindex

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// The fabricated install the tests build an index from: two modules, three types, a bajadoc tree and a docSource
// tree, all invented XML and Java (no Tridium text). alpha:Point extends alpha:Base extends core:Obj.
const alphaModuleXML = `<?xml version="1.0"?>
<module name="alpha-rt" vendor="Tridium" vendorVersion="9.9.9.1" moduleName="alpha" runtimeProfile="rt">
 <dependencies><dependency name="core" vendor="Tridium" vendorVersion="9.9.9"/></dependencies>
 <types>
  <type name="Base" class="x.alpha.BBase"/>
  <type name="Point" class="x.alpha.BPoint"/>
 </types>
</module>`

const coreModuleXML = `<module name="core-rt" vendor="Tridium" vendorVersion="9.9.9.1" moduleName="core"
 runtimeProfile="rt">
 <types><type name="Obj" class="x.core.BObj"/></types>
</module>`

const baseBajadoc = `<bajadoc version="2.0"><class qualifiedName="x.alpha.BBase" name="BBase">
<extends><type class="x.core.BObj"/></extends>
<method name="getEnabled"><return><type class="boolean"/></return></method>
<property name="enabled" flags="s"><type class="x.core.BBoolean"/></property>
<action name="reset" flags="o"><parameter name="p"><type class="x.core.BInt"/></parameter>
<return><type class="void"/></return></action>
<topic name="fired" flags=""><eventType><type class="x.core.BString"/></eventType></topic>
</class></bajadoc>`

const pointBajadoc = `<bajadoc version="2.0"><class qualifiedName="x.alpha.BPoint" name="BPoint">
<extends><type class="x.alpha.BBase"/></extends>
<property name="out" flags=""><type class="x.core.BDouble"/></property>
</class></bajadoc>`

const objBajadoc = `<bajadoc version="2.0"><class qualifiedName="x.core.BObj" name="BObj"></class></bajadoc>`

const baseSource = `package x.alpha;

@NiagaraType
@NiagaraProperty(
  name = "enabled",
  type = "BBoolean",
  defaultValue = "true",
  flags = Flags.SUMMARY
)
@NiagaraProperty(name = "ratio", type = "BDouble", defaultValue = "BDouble.make(0.5)")
@NiagaraAction(name = "reset", parameterType = "BInt", defaultValue = "BInt.make(1)")
public class BBase extends BObj
{
}
`

// fabricate writes the install and returns its home, the bajadoc directory and the docSource directory.
func fabricate(t *testing.T) (home, bajadoc, source string) {
	t.Helper()
	dir := t.TempDir()
	home, bajadoc, source = filepath.Join(dir, "home"), filepath.Join(dir, "bajadoc"), filepath.Join(dir, "source")
	writeJar(t, filepath.Join(home, "modules", "alpha-rt.jar"), alphaModuleXML, "alpha-rt.lexicon", alphaLexicon,
		"other.lexicon", "ignored=a language file of another module\n")
	writeJar(t, filepath.Join(home, "modules", "core-rt.jar"), coreModuleXML, "module.lexicon", "Obj.displayName=Obj\n")
	writeJar(t, filepath.Join(home, "modules", "noxml-doc.jar"), "")
	for path, body := range map[string]string{
		filepath.Join(bajadoc, "alpha-rt", "x", "alpha", "BBase.bajadoc"):  baseBajadoc,
		filepath.Join(bajadoc, "alpha-rt", "x", "alpha", "BPoint.bajadoc"): pointBajadoc,
		filepath.Join(bajadoc, "core-rt", "x", "core", "BObj.bajadoc"):     objBajadoc,
		filepath.Join(source, "alpha-rt", "x", "alpha", "BBase.java"):      baseSource,
	} {
		write(t, path, body)
	}
	return home, bajadoc, source
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// alphaLexicon is invented: a comment, a plain key, a key with a blank separator, a continued value and a ":" key.
const alphaLexicon = "# lexicon\nhello=Hi\nfoo.bar = x\\\n second line=y\nbaz:v\nhello=again\n"

// writeJar writes a zip with META-INF/module.xml set to xml (a jar with no module.xml when xml is empty) and the
// extra entries given as name, body pairs.
func writeJar(t *testing.T, path, xml string, extra ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	name := "META-INF/MANIFEST.MF"
	body := "Manifest-Version: 1.0\n"
	if xml != "" {
		name, body = "META-INF/module.xml", xml
	}
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(extra); i += 2 {
		if w, err = zw.Create(extra[i]); err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(extra[i+1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
