package pkgoverlap

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// mkjar writes a jar of entries (name -> body) in name order.
func mkjar(t *testing.T, dir, name string, entries map[string]string) {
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
		if _, err := w.Write([]byte(entries[n])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// moduleXML is a META-INF/module.xml naming the module part and the parts it depends on.
func moduleXML(name string, deps ...string) string {
	x := `<module name="` + name + `"><dependencies>`
	for _, d := range deps {
		x += `<dependency name="` + d + `"/>`
	}
	return x + `</dependencies></module>`
}

func run(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	code := Main(args, cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), e.String()
}

// install is a modules/ directory: a-rt and b-rt (b depends on a) share com/x and com/x/util; a-rt and c-rt, which
// do not depend on each other, share com/shared (one class name in both) and com/split (different classes);
// d-rt depends on b-rt, which depends on a-rt, and shares com/x with a-rt.
func install(t *testing.T) string {
	dir := t.TempDir()
	mkjar(t, dir, "a-rt.jar", map[string]string{"META-INF/module.xml": moduleXML("a-rt", "baja"),
		"com/x/A.class": "", "com/shared/Util.class": "", "com/split/A.class": "", "only/a/Z.class": ""})
	mkjar(t, dir, "b-rt.jar", map[string]string{"META-INF/module.xml": moduleXML("b-rt", "a-rt"),
		"com/x/B.class": "", "META-INF/versions/9/com/ghost/G.class": ""})
	mkjar(t, dir, "c-rt.jar", map[string]string{"META-INF/module.xml": moduleXML("c-rt"),
		"com/shared/Util.class": "", "com/shared/Other.class": "", "com/split/C.class": ""})
	mkjar(t, dir, "d-rt.jar", map[string]string{"META-INF/module.xml": moduleXML("d-rt", "b-rt"), "com/x/D.class": ""})
	mkjar(t, dir, "e.jar", map[string]string{"com/ghost/G.class": "", "res.txt": "x"})
	return dir
}

func TestReport(t *testing.T) {
	dir := install(t)
	want := "OVERLAP  com/shared  a-rt.jar, c-rt.jar  1 same class  a-rt and c-rt: unrelated\n" +
		"OVERLAP  com/split  a-rt.jar, c-rt.jar  0 same class  a-rt and c-rt: unrelated\n" +
		"OVERLAP  com/x  a-rt.jar, b-rt.jar, d-rt.jar  0 same class  b-rt -> a-rt (direct); d-rt -> a-rt (via b-rt); " +
		"d-rt -> b-rt (direct)\n" +
		"SUMMARY  module-package-overlap  5 jars, 3 overlapping packages, 2 with an unrelated pair, " +
		"1 with a same class\n"
	code, out, e := run(dir)
	if code != 0 || out != want || e != "" {
		t.Errorf("exit %d err %q out\n%s\nwant\n%s", code, e, out, want)
	}
}

func TestCountsOnly(t *testing.T) {
	code, out, e := run("--counts", install(t))
	want := "SUMMARY  module-package-overlap  5 jars, 3 overlapping packages, " +
		"2 with an unrelated pair, 1 with a same class\n"
	if code != 0 || out != want || e != "" {
		t.Errorf("exit %d err %q out %q, want %q", code, e, out, want)
	}
}

func TestReadOnly(t *testing.T) {
	dir := install(t)
	before := snapshot(t, dir)
	run(dir)
	run("--counts", dir)
	if after := snapshot(t, dir); after != before {
		t.Errorf("the modules directory changed:\nbefore %s\nafter  %s", before, after)
	}
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dir, func(p string, st os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(p + " " + st.ModTime().String() + " " + st.Mode().String() + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestErrors(t *testing.T) {
	usage := "usage: module-package-overlap [--counts] <modules-dir>\n"
	empty := t.TempDir()
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "x.jar"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		args []string
		code int // 2 usage, 3 environment
		err  string
	}{
		{"no argument", nil, 2, usage},
		{"an unknown option", []string{"--zzz", empty}, 2, usage},
		{"two roots", []string{empty, empty}, 2, usage},
		{"not a directory", []string{filepath.Join(empty, "nope")}, 3,
			"module-package-overlap: not a directory: " + filepath.Join(empty, "nope") + "\n"},
		{"no jar", []string{empty}, 3, "module-package-overlap: no *.jar under " + empty + "\n"},
	} {
		if code, out, e := run(tt.args...); code != tt.code || out != "" || e != tt.err {
			t.Errorf("%s: exit %d out %q err %q, want %d and %q", tt.name, code, out, e, tt.code, tt.err)
		}
	}
	code, out, e := run(bad)
	wantErr := "module-package-overlap: cannot read " + filepath.Join(bad, "x.jar") + ": "
	if code != 3 || !strings.HasPrefix(e, wantErr) || !strings.HasPrefix(out, "SUMMARY  module-package-overlap  0 jars") {
		t.Errorf("unreadable jar: exit %d out %q err %q, want 3, a cannot-read line and the report of the rest", code, out, e)
	}
}

func TestNoOverlap(t *testing.T) {
	dir := t.TempDir()
	mkjar(t, dir, "a.jar", map[string]string{"com/a/A.class": ""})
	mkjar(t, dir, "b.jar", map[string]string{"com/b/B.class": ""})
	code, out, _ := run(dir)
	want := "SUMMARY  module-package-overlap  2 jars, 0 overlapping packages, 0 with an unrelated pair, " +
		"0 with a same class\n"
	if code != 0 || out != want {
		t.Errorf("exit %d out %q, want %q", code, out, want)
	}
}
