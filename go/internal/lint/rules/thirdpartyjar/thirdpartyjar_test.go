package thirdpartyjar

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// class is a handcrafted class header: CAFEBABE, minor 0, the major version, and a few bytes of body.
func class(major int) []byte {
	return []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, byte(major >> 8), byte(major), 0, 1, 0, 0}
}

// mkjar writes a jar of entries (name -> bytes) in name order and returns its path.
func mkjar(t *testing.T, path string, entries map[string][]byte) string {
	t.Helper()
	var names []string
	for n := range entries {
		names = append(names, n)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(entries[n]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const moduleXML = `<module name="my" bajaVersion="0">` +
	`<types><type name="Foo" class="com.acme.my.BFoo"/></types></module>`

const licensedPom = `<project><groupId>org.example</groupId>` +
	`<licenses><license><name>Apache-2.0</name></license></licenses></project>`

// run runs the rule the way n4lint does and returns the exit code, stdout and stderr.
func run(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	code := lint.Command(Spec())(append([]string{ID}, args...), cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), e.String()
}

func TestRows(t *testing.T) {
	dir := t.TempDir()
	own := map[string][]byte{"META-INF/module.xml": []byte(moduleXML), "com/acme/my/BFoo.class": class(52)}
	with := func(extra map[string][]byte) map[string][]byte {
		m := map[string][]byte{}
		for k, v := range own {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	tests := []struct {
		name    string
		entries map[string][]byte
		args    []string
		code    int
		want    string
	}{
		{"clean: relocated library with a licensed pom", with(map[string][]byte{
			"com/acme/my/shaded/lib/X.class": class(52), "META-INF/LICENSE.txt": []byte("Apache")}), nil, 0, ""},
		{"a Java 9+ class is a FAIL", with(map[string][]byte{"org/example/lib/X.class": class(55),
			"org/example/lib/Y.class": class(55), "META-INF/LICENSE": []byte("x")}), nil, 1,
			"FAIL  lint-third-party-jar  JAR!/org/example/lib/X.class: class major 55 (> 52 = Java 8), 2 classes under " +
				"org/example/lib: UnsupportedClassVersionError at load; compile or take the Java 8 build of the library " +
				"(types/third-party-libraries.md § Java 8 bytecode)\n"},
		{"multi-release classes are not read", with(map[string][]byte{"org/example/lib/X.class": class(52),
			"META-INF/versions/11/org/example/lib/X.class": class(55), "META-INF/LICENSE": []byte("x")}), nil, 0, ""},
		{"a Java 9 module descriptor is not a loadable class", with(map[string][]byte{"module-info.class": class(53),
			"META-INF/LICENSE": []byte("x")}), nil, 0, ""},
		{"a root with no licence is a WARN", with(map[string][]byte{"org/example/lib/X.class": class(52)}), nil, 0,
			"WARN  lint-third-party-jar  JAR: licence: third-party package root org/example/lib (1 class) has no licence: " +
				"ship META-INF/LICENSE and META-INF/NOTICE, or keep META-INF/maven/<group>/<artifact>/pom.xml with a " +
				"<licenses> block (types/third-party-libraries.md § Licence)\n"},
		{"a licensed pom of the root's group covers it", with(map[string][]byte{"org/example/lib/X.class": class(52),
			"META-INF/maven/org.example/lib/pom.xml": []byte(licensedPom)}), nil, 0, ""},
		{"a pom with no licence does not", with(map[string][]byte{"org/example/lib/X.class": class(52),
			"META-INF/maven/org.example/lib/pom.xml": []byte("<project/>")}), nil, 0,
			"WARN  lint-third-party-jar  JAR: licence: third-party package root org/example/lib (1 class) has no licence: " +
				"ship META-INF/LICENSE and META-INF/NOTICE, or keep META-INF/maven/<group>/<artifact>/pom.xml with a " +
				"<licenses> block (types/third-party-libraries.md § Licence)\n"},
		{"an unrelocated common package is a WARN", with(map[string][]byte{
			"com/fasterxml/jackson/databind/A.class": class(52), "com/fasterxml/jackson/core/B.class": class(52),
			"META-INF/NOTICE": []byte("x")}), nil, 0,
			"WARN  lint-third-party-jar  JAR: unrelocated: com/fasterxml/jackson (2 classes) is embedded under its own name: " +
				"another module's copy or the boot parent's shadows or is shadowed by it, first dependency wins; relocate it " +
				"under your own package (types/third-party-libraries.md § Relocation)\n"},
		{"--own-package keeps a package out of the third-party roots", map[string][]byte{
			"org/mine/Util.class": class(52)}, []string{"--own-package", "org.mine"}, 0, ""},
		{"--strict turns a WARN into exit 1", with(map[string][]byte{"org/example/lib/X.class": class(52)}),
			[]string{"--strict"}, 1,
			"WARN  lint-third-party-jar  JAR: licence: third-party package root org/example/lib (1 class) has no licence: " +
				"ship META-INF/LICENSE and META-INF/NOTICE, or keep META-INF/maven/<group>/<artifact>/pom.xml with a " +
				"<licenses> block (types/third-party-libraries.md § Licence)\n"},
		{"Niagara's own packages are never third party", map[string][]byte{"javax/baja/x/A.class": class(52),
			"com/tridium/y/B.class": class(52)}, nil, 0, ""},
	}
	for i, tt := range tests {
		jar := mkjar(t, filepath.Join(dir, "c"+string(rune('a'+i)), "my-rt.jar"), tt.entries)
		code, out, errOut := run(append(append([]string{}, tt.args...), jar)...)
		want := strings.ReplaceAll(tt.want, "JAR", jar)
		if code != tt.code || out != want || errOut != "" {
			t.Errorf("%s: exit %d out %q err %q\nwant %d %q", tt.name, code, out, errOut, tt.code, want)
		}
	}
}

func TestDirectoryRoot(t *testing.T) {
	dir := t.TempDir()
	good := map[string][]byte{"com/acme/my/BFoo.class": class(52), "META-INF/module.xml": []byte(moduleXML)}
	bad := map[string][]byte{"com/acme/my/BFoo.class": class(60), "META-INF/module.xml": []byte(moduleXML)}
	mkjar(t, filepath.Join(dir, "m-rt", "build", "libs", "m-rt.jar"), good)
	mkjar(t, filepath.Join(dir, "m-rt", "build", "libs", "m-rt-sources.jar"), bad)
	code, out, e := run(filepath.Join(dir, "m-rt"))
	if code != 0 || out != "" || e != "" {
		t.Errorf("module part root: exit %d out %q err %q, want 0 and nothing (sources jar is not read)", code, out, e)
	}
	mkjar(t, filepath.Join(dir, "libs", "b.jar"), bad)
	mkjar(t, filepath.Join(dir, "libs", "a.jar"), good)
	code, out, _ = run(filepath.Join(dir, "libs"))
	want := "FAIL  lint-third-party-jar  " + dir + "/libs/b.jar!/com/acme/my/BFoo.class: class major 60 " +
		"(> 52 = Java 8), 1 class under the module's own code: UnsupportedClassVersionError at load; " +
		"compile or take the Java 8 build of the library (types/third-party-libraries.md § Java 8 bytecode)\n"
	if code != 1 || out != want {
		t.Errorf("dir of jars: exit %d out %q, want 1 and %q (jars in name order)", code, out, want)
	}
}

func TestErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	want := "ERROR  lint-third-party-jar  " + empty + "  no *.jar found (give a built module jar, " +
		"a part root with build/libs, or a directory of jars)\n"
	if code, out, e := run(empty); code != 3 || out != want || e != "" {
		t.Errorf("empty root: exit %d out %q err %q, want 3 and %q", code, out, e, want)
	}
	notZip := filepath.Join(dir, "bad.jar")
	if err := os.WriteFile(notZip, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, e := run(notZip)
	if code != 3 || out != "" || !strings.HasPrefix(e, "lint-third-party-jar: cannot scan "+notZip+": ") {
		t.Errorf("not a zip: exit %d out %q err %q, want 3 and a cannot-scan line", code, out, e)
	}
	usage := "usage: lint-third-party-jar.sh [--strict] [--own-package <package>]... " +
		"<built-jar | part-root | dir-of-jars>\n"
	if code, out, e := run(); code != 3 || out != "" || e != usage {
		t.Errorf("no root: exit %d out %q err %q, want 3 and %q", code, out, e, usage)
	}
}

func TestModuleRoot(t *testing.T) {
	dir := t.TempDir()
	bad := map[string][]byte{"com/acme/my/BFoo.class": class(60), "META-INF/module.xml": []byte(moduleXML)}
	mkjar(t, filepath.Join(dir, "m-ux", "build", "libs", "m-ux.jar"), bad)
	mkjar(t, filepath.Join(dir, "m-rt", "build", "libs", "m-rt.jar"), bad)
	code, out, e := run(dir)
	if code != 1 || e != "" || strings.Count(out, "FAIL  lint-third-party-jar  ") != 2 ||
		strings.Index(out, "m-rt.jar") > strings.Index(out, "m-ux.jar") {
		t.Errorf("module root: exit %d out %q err %q, want 1 and one FAIL per part jar, m-rt first", code, out, e)
	}
}
