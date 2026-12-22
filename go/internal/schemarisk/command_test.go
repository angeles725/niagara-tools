package schemarisk

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// fixtures is tests/fixtures/schema-risk, shared with tests/schema-risk.bats (SR1-SR10).
const fixtures = "../../../tests/fixtures/schema-risk"

func run(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), e.String()
}

// snapshot writes a module-include.xml and the source java, in the class p.<Class> that the xml declares, else in p.A.
func snapshot(t *testing.T, xml, java string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "module-include.xml"), xml)
	in := "A"
	for _, class := range []string{"BPan", "BNew"} {
		if strings.Contains(xml, `"p.`+class+`"`) {
			in = class
			java += "class " + class + " {}\n"
		}
	}
	write(t, filepath.Join(dir, "p", in+".java"), java)
	return dir
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestGolden replays every fixture pair against the stdout schema-risk.sh printed for it (testdata/<pair>.golden);
// the exit code is the golden's verdict line. multi_row.golden is the declaration order the port prints where
// bash printed gawk for-in hash order (several rows in one category).
func TestGolden(t *testing.T) {
	t.Parallel()
	goldens, _ := filepath.Glob("testdata/*.golden")
	if len(goldens) < 9 {
		t.Fatalf("want the 9 fixture goldens, found %d", len(goldens))
	}
	exits := map[string]int{"verdict=SAFE\n": 0, "verdict=LOSSY\n": 1, "verdict=OUTAGE\n": 2}
	for _, g := range goldens {
		want, err := os.ReadFile(g)
		if err != nil {
			t.Fatal(err)
		}
		pair := filepath.Join(fixtures, strings.TrimSuffix(filepath.Base(g), ".golden"))
		code, out, errs := run(pair+"/before", pair+"/after")
		wantExit := exits[string(want[bytes.LastIndexByte(want[:len(want)-1], '\n')+1:])]
		if out != string(want) || code != wantExit || errs != "" {
			t.Errorf("%s: exit %d out %q err %q\nwant %d %q", g, code, out, errs, wantExit, want)
		}
	}
}

func TestEmbeddedTableMatchesB795(t *testing.T) {
	t.Parallel()
	oracle, err := os.ReadFile(filepath.Join(fixtures, "b795-795.4.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(table, "\n") != strings.TrimRight(string(oracle), "\n") {
		t.Errorf("embedded b795-795.4.csv differs from %s/b795-795.4.csv", fixtures)
	}
}

func TestMainEdges(t *testing.T) {
	t.Parallel()
	const xml = "<types>\n  <dependency name=\"\"/>\n  <type class=\"p.BPan\" name=\"Pan\"/>\n</types>\n"
	prop := "@NiagaraProperty(name=\"sp\", type=\"double\")\n"
	act := "  @NiagaraAction(\n    name = \"go\"\n  )\n"
	none := snapshot(t, xml, "class A {}\n")
	cases := []struct {
		name          string
		before, after string
		code          int
		out, errs     string
	}{
		{"same slots, same order: no row, SAFE", snapshot(t, xml, prop+act), snapshot(t, xml, prop+act), 0, "verdict=SAFE\n", ""},
		// An empty <type name=""> line is skipped; the first non-empty name="..." names the type.
		{"multi-line action removed", snapshot(t, xml, prop+act), snapshot(t, xml, prop), 1,
			"LOSSY  remove_action_or_topic  Pan.go: B754-754.6-r8 (warn-skip)\nverdict=LOSSY\n", ""},
		{"no type declares the class: its own name", snapshot(t, "<types/>\n", prop), snapshot(t, "<types/>\n", ""), 1,
			"LOSSY  remove_slot_simple  A.sp: B754-754.6-r7 (value-dropped)\nverdict=LOSSY\n", ""},
		{"complex removed: unknown subtype", snapshot(t, xml, "@NiagaraProperty(name=\"t\", type=\"baja:RelTime\")\n"), none, 1,
			"LOSSY  remove_slot_unknown  Pan.t: B754-754.6-r6r7-failsafe (use-when-subtype-unknown)\nverdict=LOSSY\n", ""},
		{"complex retype: retype_unknown", snapshot(t, xml, "@NiagaraProperty(name=\"t\", type=\"baja:RelTime\")\n"),
			snapshot(t, xml, "@NiagaraProperty(name=\"t\", type=\"baja:AbsTime\")\n"), 2,
			"OUTAGE  retype_unknown  Pan.t: B754-754.6-r10r11-failsafe (use-when-subtype-unknown)\nverdict=OUTAGE\n", ""},
		// T1: a before with no slot adds every after slot (bash read them as removed: awk NR==FNR on an empty first file).
		{"empty before adds every after slot", none, snapshot(t, xml, prop+act), 0,
			"SAFE  add_slot  Pan.sp: B754-754.6-r1 (new-default)\nSAFE  add_slot  Pan.go: B754-754.6-r1 (new-default)\nverdict=SAFE\n", ""},
		{"no slot either side: SAFE", none, none, 0, "verdict=SAFE\n", ""},
		{"missing module-include.xml: env", t.TempDir(), none, 4, "", "error: cannot read %B/module-include.xml\n"},
	}
	for _, c := range cases {
		code, out, errs := run(c.before, c.after)
		if want := strings.ReplaceAll(c.errs, "%B", c.before); code != c.code || out != c.out || errs != want {
			t.Errorf("%s: exit %d out %q err %q\nwant %d %q %q", c.name, code, out, errs, c.code, c.out, want)
		}
	}
	if code, out, errs := run(none); code != 3 || out != "" || errs != "usage: schema-risk.sh <before-dir> <after-dir>\n" {
		t.Errorf("one argument: exit %d out %q err %q", code, out, errs)
	}
}

// TestTypeName: the row prefix is the name of the <type> element that declares the class, or the class when none does;
// a <dependency> name or a commented-out <type> never wins, and malformed XML is env (T3).
func TestTypeName(t *testing.T) {
	t.Parallel()
	removed := func(xml string) (int, string, string) {
		return run(snapshot(t, xml, "@NiagaraProperty(name=\"sp\", type=\"double\")\n"), snapshot(t, xml, ""))
	}
	for _, c := range []struct{ xml, want string }{
		{"<module>\n  <dependency name=\"baja\" vendor=\"Tridium\"/>\n  <types>\n    <type class=\"p.BPan\" name=\"Pan\"/>\n  </types>\n</module>\n", "Pan"},
		{"<types>\n  <!-- <type name=\"Old\"/> -->\n  <type name=\"\"/>\n  <type\n    class=\"p.BNew\"\n    name=\"New\"/>\n</types>\n", "New"},
		{"<module name=\"pan\"><dependency name=\"baja\"/></module>\n", "A"},
	} {
		code, out, errs := removed(c.xml)
		if want := "LOSSY  remove_slot_simple  " + c.want + ".sp: B754-754.6-r7 (value-dropped)\nverdict=LOSSY\n"; code != 1 || out != want || errs != "" {
			t.Errorf("%q: exit %d out %q err %q\nwant 1 %q", c.xml, code, out, errs, want)
		}
	}
	if code, out, errs := removed("<types><type name=\"Pan\"></types>\n"); code != 4 || out != "" || !strings.HasPrefix(errs, "error: ") || !strings.Contains(errs, "module-include.xml:1:") {
		t.Errorf("malformed: exit %d out %q err %q, want 4 and the XML error", code, out, errs)
	}
}

// TestUnparsedAnnotation: an annotation whose parentheses never balance in its file, or that has no name, is an
// UNKNOWN row (OUTAGE) naming its file and line, never skipped, and the slots after an unbalanced one are still read
// (L3; bash joined it to the end of input, swallowing them, and classified what it read).
func TestUnparsedAnnotation(t *testing.T) {
	t.Parallel()
	const xml = "<type name=\"Pan\"/>\n"
	before := snapshot(t, xml, "@NiagaraProperty(name=\"sp\", type=\"double\")\n")
	open := snapshot(t, xml, "@NiagaraProperty(name=\"sp\", type=\"double\"\n@NiagaraProperty(name=\"hidden\", type=\"int\")\n")
	code, out, _ := run(before, open)
	want := "LOSSY  remove_slot_simple  A.sp: B754-754.6-r7 (value-dropped)\n" +
		"SAFE  add_slot  A.hidden: B754-754.6-r1 (new-default)\n" +
		"OUTAGE  UNKNOWN  <unparsed>@" + open + "/p/A.java:1: B795-795.2-failsafe (default-fail-safe)\nverdict=OUTAGE\n"
	if code != 2 || out != want {
		t.Errorf("unbalanced: exit %d out %q\nwant 2 %q", code, out, want)
	}
	noName := snapshot(t, xml, "@NiagaraProperty(name=\"sp\", type=\"double\")\n  @NiagaraAction(flags=1)\n")
	code, out, _ = run(before, noName)
	want = "OUTAGE  UNKNOWN  <unparsed>@" + noName + "/p/A.java:2: B795-795.2-failsafe (default-fail-safe)\nverdict=OUTAGE\n"
	if code != 2 || out != want {
		t.Errorf("no name: exit %d out %q\nwant 2 %q", code, out, want)
	}
}

// TestUnreadableJava: an unreadable *.java is env (4) with no row, never a verdict from a partial read (T2).
func TestUnreadableJava(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root")
	}
	before := snapshot(t, "<type name=\"Pan\"/>\n", "@NiagaraProperty(name=\"sp\", type=\"double\")\n")
	after := snapshot(t, "<type name=\"Pan\"/>\n", "class A {}\n")
	locked := filepath.Join(after, "p", "A.java")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(before, after)
	if want := "error: cannot read " + locked + ": Permission denied\n"; code != 4 || out != "" || errs != want {
		t.Errorf("exit %d out %q err %q\nwant 4 \"\" %q", code, out, errs, want)
	}
}

// TestLockedDir: a sub-directory the walk cannot enter is env (4), never fewer slots (SR-locked).
func TestLockedDir(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root")
	}
	before := snapshot(t, "<type name=\"Pan\"/>\n", "class A {}\n")
	locked := filepath.Join(before, "locked")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	code, out, errs := run(before, before)
	want := "error: cannot list every file under " + before + ": find: '" + locked + "': Permission denied\n"
	if code != 4 || out != "" || errs != want {
		t.Errorf("exit %d out %q err %q\nwant %q", code, out, errs, want)
	}
}

// TestDeclaredTypeSource: a type that module-include.xml declares must have a source that can be read on each side
// that declares it (a removed type: the before side), else there is no comparison and no verdict (exit 4).
func TestDeclaredTypeSource(t *testing.T) {
	t.Parallel()
	const xml, none = "<types><type class=\"p.BPan\" name=\"Pan\"/></types>\n", "<types/>\n"
	const src = "public class BPan {}\n"
	side := func(xml, java string) string {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "module-include.xml"), xml)
		if java != "-" {
			write(t, filepath.Join(dir, "p", "BPan.java"), java)
		}
		return dir
	}
	for name, java := range map[string]string{"missing": "-", "empty": "", "binary": "class BPan \x00", "cut": "class BPan {\n/* "} {
		for i, where := range []string{"before", "after"} {
			dirs := []string{side(xml, src), side(xml, src)}
			dirs[i] = side(xml, java)
			code, out, errs := run(dirs[0], dirs[1])
			if code != 4 || out != "" || !strings.HasPrefix(errs, "error: cannot compare type Pan: ") ||
				!strings.Contains(errs, " "+where+" ") || !strings.Contains(errs, dirs[i]) {
				t.Errorf("%s on %s: exit %d out %q err %q", name, where, code, out, errs)
			}
		}
	}
	for name, c := range map[string][2]string{
		"declared on neither side": {side(none, "-"), side(none, "-")},
		"new type only after":      {side(none, "-"), side(xml, "-")},
	} {
		if code, out, errs := run(c[0], c[1]); code != 0 || out != "verdict=SAFE\n" || errs != "" {
			t.Errorf("%s: exit %d out %q err %q", name, code, out, errs)
		}
	}
	if code, out, errs := run(side(xml, "-"), side(none, "-")); code != 4 || out != "" || !strings.Contains(errs, "type Pan") {
		t.Errorf("removed type without a source: exit %d out %q err %q", code, out, errs)
	}
}
