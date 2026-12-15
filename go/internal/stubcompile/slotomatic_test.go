package stubcompile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// slotRepo is newRepo plus the stubs a slot-annotated class needs: the annotations (as the install's nre.jar has them)
// and Property, Action and Type of javax.baja.sys.
func slotRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	w := func(pkg, name, body string) {
		path := filepath.Join(r.stubs, "src", strings.ReplaceAll(pkg, ".", "/"), name+".java")
		r.write(path, "package "+pkg+";\n"+body+"\n")
	}
	w("javax.baja.nre.annotations", "NiagaraType", "public @interface NiagaraType { }")
	w("javax.baja.nre.annotations", "NiagaraProperties",
		"public @interface NiagaraProperties { NiagaraProperty[] value(); }")
	w("javax.baja.nre.annotations", "NiagaraProperty", "@java.lang.annotation.Repeatable(NiagaraProperties.class)\n"+
		"public @interface NiagaraProperty { String name(); String type(); String defaultValue(); int flags() default 0; }")
	w("javax.baja.nre.annotations", "NiagaraActions", "public @interface NiagaraActions { NiagaraAction[] value(); }")
	w("javax.baja.nre.annotations", "NiagaraAction", "@java.lang.annotation.Repeatable(NiagaraActions.class)\n"+
		"public @interface NiagaraAction { String name(); String parameterType() default \"\";\n"+
		"  String returnType() default \"\"; }")
	for _, c := range []string{"Property", "Action", "Type", "BRelTime", "BStatusNumeric", "BString"} {
		w("javax.baja.sys", c, "public class "+c+" { }")
	}
	return r
}

const slotHead = "package com.x;\nimport javax.baja.nre.annotations.*;\nimport javax.baja.sys.*;\n"

// A template written before slotomatic ran compiles: the accessors, the slot constants and TYPE its annotations make
// are emulated on a copy, with slotomatic's types (BString is a String, a primitive stays one, other types stay).
func TestSlotomaticOutputIsEmulatedForATemplate(t *testing.T) {
	t.Parallel()
	r := slotRepo(t)
	r.source("templates/t/src/com/x/BPan.java", slotHead+
		"@NiagaraType\n@NiagaraProperty(name = \"setpoint\", type = \"double\", defaultValue = \"0d\")\n"+
		"@NiagaraProperty(name = \"label\", type = \"BString\", defaultValue = \"BString.DEFAULT\")\n"+
		"@NiagaraProperty(name = \"every\", type = \"baja:RelTime\", defaultValue = \"null\")\n"+
		"@NiagaraProperty(name = \"out\", type = \"BStatusNumeric\", defaultValue = \"null\")\n"+
		"@NiagaraAction(name = \"tick\")\n"+
		"@NiagaraAction(name = \"ack\", parameterType = \"BStatusNumeric\", returnType = \"BRelTime\")\n"+
		"public class BPan extends BComponent {\n"+
		"  double f() { setSetpoint(getSetpoint() + 1); setLabel(getLabel() + \"x\"); tick(); return 0; }\n"+
		"  BRelTime g(BStatusNumeric n) { Property p = setpoint; Action a = ack; Type t = TYPE;\n"+
		"    setEvery(getEvery()); setOut(getOut()); return ack(n); }\n"+
		"  Type h() { return getType(); }\n}\n")
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "files: 1 compile") {
		t.Fatalf("exit = %d, want 0 (accessors, constants, TYPE emulated)\n%s%s", code, out, errOut)
	}
}

// The emulation adds only what slotomatic adds: a wrong accessor name, or a wrong type for a slot, still fails, with
// the line of the original file; and the kit tree is not written to.
func TestSlotomaticEmulationStillCatchesWrongNamesAndTypes(t *testing.T) {
	t.Parallel()
	r := slotRepo(t)
	const rel = "templates/t/src/com/x/BPan.java"
	r.source(rel, slotHead+
		"@NiagaraType\n@NiagaraProperty(name = \"setpoint\", type = \"double\", defaultValue = \"0d\")\n"+
		"@NiagaraProperty(name = \"label\", type = \"BString\", defaultValue = \"null\")\n"+
		"public class BPan extends BComponent {\n"+
		"  void f() { getSetpint(); }\n"+
		"  void g() { BString s = getLabel(); }\n}\n")
	before := tree(t, r.root)
	code, out, _ := r.run(nil)
	if code != ExitFailed || !strings.Contains(out, "BPan.java:8") || !strings.Contains(out, "getSetpint") ||
		!strings.Contains(out, "String cannot be converted to BString") || strings.Contains(out, "getSetpoint") {
		t.Errorf("exit = %d, want 1 on getSetpint (line 8) and on BString s = getLabel()\n%s", code, out)
	}
	if after := tree(t, r.root); after != before {
		t.Errorf("the kit tree changed:\nbefore %s\nafter  %s", before, after)
	}
}

// A fixture test in another file of the group calls the accessors of the fixture's component, and a snippet that
// declares a slot-annotated class gets them too; members the source writes by hand are not added twice.
func TestSlotomaticEmulationAcrossFilesSnippetsAndHandWrittenMembers(t *testing.T) {
	t.Parallel()
	r := slotRepo(t)
	r.source("fixtures/F/F-rt/src/com/x/BPan.java", slotHead+
		"@NiagaraType\n@NiagaraProperty(name = \"count\", type = \"int\", defaultValue = \"0\")\n"+
		"public class BPan extends BComponent {\n"+
		"  public int getCount() { return 1; }\n  public static final Type TYPE = null;\n"+
		"  public Type getType() { return TYPE; }\n}\n")
	r.source("fixtures/F/F-rt/srcTest/com/x/BPanTest.java",
		"package com.x;\npublic class BPanTest { int f(BPan p) { p.setCount(2); return p.getCount(); } }\n")
	r.guide("a.md", fence("import javax.baja.nre.annotations.*;\nimport javax.baja.sys.*;\n@NiagaraType\n"+
		"@NiagaraProperty(name = \"on\", type = \"BBoolean\", defaultValue = \"false\")\n"+
		"public class BSn extends BComponent { boolean f() { setOn(getOn()); return getOn(); } }"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "files: 2 compile") || !strings.Contains(out, "snippets: 1 compile") {
		t.Fatalf("exit = %d, want 0\n%s%s", code, out, errOut)
	}
}

// tree lists every file under root with its size, to see that a run wrote nothing there.
func tree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, _ error) error {
		if info, err := d.Info(); err == nil && !d.IsDir() {
			b.WriteString(p + ":" + info.ModTime().String() + ";")
		}
		return nil
	})
	return b.String()
}
