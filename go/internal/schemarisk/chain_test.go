package schemarisk

import (
	"path/filepath"
	"strings"
	"testing"
)

type tree map[string]string // path below the snapshot -> Java source

// module writes a snapshot; types is "Name=class ..." for its module-include.xml.
func module(t *testing.T, types string, files tree) string {
	t.Helper()
	dir, xml := t.TempDir(), "<types>"
	for _, pair := range strings.Fields(types) {
		name, class, _ := strings.Cut(pair, "=")
		xml += `<type name="` + name + `" class="` + class + `"/>`
	}
	write(t, filepath.Join(dir, "module-include.xml"), xml+"</types>\n")
	for path, java := range files {
		write(t, filepath.Join(dir, path), java)
	}
	return dir
}

const sys = "package p;\nimport javax.baja.sys.*;\n"

func prop(name, typ string) string {
	return `@NiagaraProperty(name = "` + name + `", type = "` + typ + "\")\n"
}

func class(annotations, name, super string) string {
	return sys + annotations + "public class " + name + " extends " + super + " {}\n"
}

// pan is the module of type Pan (class p.BPan extends super) over base, each with its annotations.
func pan(t *testing.T, own, super, base, inBase string) string {
	t.Helper()
	files := tree{"p/BPan.java": class(own, "BPan", super)}
	if base != "" {
		files["p/"+base+".java"] = class(inBase, base, "BComponent")
	}
	return module(t, "Pan=p.BPan", files)
}

// check wants the exit code, no stderr and exactly the rows that start with the given prefixes.
func check(t *testing.T, name, before, after string, want int, rows ...string) {
	t.Helper()
	code, out, errs := run(before, after)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	ok := code == want && errs == "" && len(lines) == len(rows)+1
	for i := 0; ok && i < len(rows); i++ {
		ok = strings.HasPrefix(lines[i], rows[i])
	}
	if !ok {
		t.Errorf("%s: exit %d out %q err %q\nwant %d %q", name, code, out, errs, want, rows)
	}
}

func TestInheritedSlots(t *testing.T) {
	t.Parallel()
	d, i := prop("sp", "double"), prop("sp", "int")
	was := pan(t, "", "BBase", "BBase", d)
	retype := "OUTAGE  retype_simple  Pan.sp: "
	check(t, "1 retyped and renamed base", was, pan(t, "", "BRoot", "BRoot", i), ExitOutage, retype)
	own := pan(t, d, "BBase", "BBase", "")
	check(t, "2 moved to the base and retyped", own, pan(t, "", "BBase", "BBase", i), ExitOutage, retype)
	check(t, "2 moved to the base", own, was, ExitSafe)
	check(t, "3 slash after before", was+"/", was, ExitSafe)
	check(t, "3 slash after after", was, was+"/", ExitSafe)
	check(t, "6 base renamed", was, pan(t, "", "BRoot", "BRoot", d), ExitSafe)
	moved := module(t, "Pan=p.BPan", tree{"p/BPan.java": sys + "import q.BBase;\npublic class BPan extends BBase {}\n",
		"q/BBase.java": "package q;\n" + d + "public class BBase {}\n"})
	check(t, "6 base moved", was, moved, ExitSafe)
	two := func(super string) string {
		return module(t, "Fan=p.BFan Pan=p.BPan", tree{"p/BBase.java": class(d, "BBase", "BComponent"),
			"p/BFan.java": class("", "BFan", "BBase"), "p/BPan.java": class("", "BPan", super)})
	}
	check(t, "5 stops extending", two("BBase"), two("BComponent"), ExitLossy, "LOSSY  remove_slot_simple  Pan.sp: ")
}

func TestNestedAndSecondClasses(t *testing.T) {
	t.Parallel()
	nested := func(types, b, more string) string {
		return module(t, types, tree{"p/BA.java": sys + "public class BA {\n" + b + "public static class B {}\n" +
			prop("sp", "double") + "public static class C {}\n" + more + "}\n"})
	}
	const two = "B=p.BA$B C=p.BA$C"
	was := nested(two, prop("sp", "double"), "")
	check(t, "4 one nested type loses it", was, nested(two, "", ""), ExitLossy, "LOSSY  remove_slot_simple  B.sp: ")
	added := nested(two+" D=p.BA$D", prop("sp", "double"), prop("sp", "int")+"public static class D {}\n")
	check(t, "4 new nested type", was, added, ExitSafe, "SAFE  add_slot  D.sp: ")
	second := module(t, "Pan=p.BPan Other=p.BOther", tree{"p/BPan.java": sys + "public class BPan {}\n" +
		prop("sp", "double") + "class BOther {}\n"})
	check(t, "second top-level class", second, second, ExitSafe)
}

func TestSlotDeclarations(t *testing.T) {
	t.Parallel()
	body := func(annotations, members string) string {
		return module(t, "Pan=p.BPan", tree{"p/BPan.java": sys + annotations + "public class BPan {\n" + members + "}\n"})
	}
	none := body("", "")
	for _, k := range []string{"Property", "Action", "Topic"} {
		field := body("", "public static final "+k+" x = new"+k+"(0, null);\n")
		kind := "remove_slot_unknown"
		if k != "Property" {
			kind = "remove_action_or_topic"
		}
		check(t, "7 field only "+k, field, none, ExitLossy, "LOSSY  "+kind+"  Pan.x: ")
	}
	field := body("", "public static final Property x = newProperty(0, 1.0, null);\n")
	annotated := body(prop("x", "double"), "")
	check(t, "7 annotation to field", annotated, field, ExitSafe)
	check(t, "7 field to annotation", field, annotated, ExitSafe)
	pair := body("", "public static final Property a = newProperty(0, 1, null), b = newProperty(0, 2, null);\n")
	one := body("", "public static final Property a = newProperty(0, 1, null);\n")
	check(t, "7 second declarator", pair, one, ExitLossy, "LOSSY  remove_slot_unknown  Pan.b: ")
	for name, form := range map[string]string{
		"8 qualified": "@javax.baja.nre.annotations.NiagaraProperty(name = \"sp\", type = \"%\")\n",
		"8 same line": "@NiagaraType @NiagaraProperty(name = \"sp\", type = \"%\")\n",
	} {
		check(t, name, body(strings.Replace(form, "%", "double", 1), ""), body(strings.Replace(form, "%", "int", 1), ""),
			ExitOutage, "OUTAGE  retype_simple  Pan.sp: ")
	}
	facets := "@NiagaraProperty(facets = {@Facet(name = \"BFacets.MIN\", value = \"0\")}, name = \"sp\", type = \"double\")\n"
	check(t, "9 name of the annotation", body(facets, ""), none, ExitLossy, "LOSSY  remove_slot_simple  Pan.sp: ")
}

func TestWhatIsRead(t *testing.T) {
	t.Parallel()
	d := prop("sp", "double")
	src := class(d, "BPan", "BComponent")
	with := func(files tree) string {
		files["p/BPan.java"] = src
		return module(t, "Pan=p.BPan", files)
	}
	check(t, "10 srcTest", with(tree{"srcTest/p/BPan.java": src}), with(tree{}), ExitSafe)
	twice := with(tree{"old/BPan.java": src})
	code, out, errs := run(twice, with(tree{}))
	if code != 4 || out != "" || !strings.Contains(errs, twice+"/old/BPan.java") || !strings.Contains(errs, twice+"/p/BPan.java") {
		t.Errorf("10 the same class twice: exit %d out %q err %q", code, out, errs)
	}
	cut := module(t, "Pan=p.BPan", tree{"p/BPan.java": sys + d})
	if code, out, errs := run(cut, cut); code != 4 || out != "" || !strings.Contains(errs, "does not declare p.BPan") {
		t.Errorf("annotations with no class: exit %d out %q err %q", code, out, errs)
	}
	// a member type of the class itself is not in scope of its extends clause
	shadow := module(t, "Pan=p.BPan", tree{"p/BPan.java": sys + "public class BPan extends BComponent {\n" +
		d + "static class BComponent {}\n}\n"})
	check(t, "own member type", shadow, module(t, "Pan=p.BPan", tree{"p/BPan.java": class("", "BPan", "BComponent")}), ExitSafe)
	// a superclass that the snapshot does not hold (one of another part) ends the chain
	ends := pan(t, "", "BBase", "", "")
	check(t, "11 not in the snapshot", ends, ends, ExitSafe)
	check(t, "11 on one side", pan(t, "", "BBase", "BBase", d), ends, ExitLossy, "LOSSY  remove_slot_simple  Pan.sp: ")
	// an import from outside is not the class of the same name in the own package
	other := module(t, "Pan=p.BPan", tree{"p/BPan.java": sys + "import q.BBase;\npublic class BPan extends BBase {}\n",
		"p/BBase.java": class(d, "BBase", "BComponent")})
	check(t, "11 imported from outside", other, ends, ExitSafe)
}
