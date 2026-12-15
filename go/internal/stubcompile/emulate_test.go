package stubcompile

import (
	"strings"
	"testing"
)

func TestEmulateAddsWhatSlotomaticWritesForEachAnnotation(t *testing.T) {
	t.Parallel()
	src := "@NiagaraType\n@NiagaraProperty(name = \"setpoint\", type = \"double\", defaultValue = \"0d\",\n" +
		"  facets = @Facet(name = \"BFacets.MIN\", value = \"0\"))\n" +
		"@NiagaraProperty(name = \"label\", type = \"baja:String\", defaultValue = \"\")\n" +
		"@NiagaraProperty(name = \"every\", type = \"BRelTime\", defaultValue = \"null\")\n" +
		"@NiagaraAction(name = \"ack\", parameterType = \"BFoo\", returnType = \"BBoolean\")\n" +
		"@NiagaraAction(name = \"tick\")\n@NiagaraTopic(name = \"fired\", eventType = \"BFoo\")\n" +
		"public class BPan extends BComponent {\n  int x;\n}\n"
	out := Emulate(src)
	for _, want := range []string{
		"Property setpoint = null;", "public double getSetpoint() {", "public void setSetpoint(double v) {",
		"public String getLabel() {", "public void setLabel(String v) {", // baja:String is a BString is a String
		"public BRelTime getEvery() {", "public void setEvery(BRelTime v) {", // other types stay
		"Action ack = null;", "public BBoolean ack(BFoo parameter) {", // an action's types are not mapped
		"Action tick = null;", "public void tick() {", "Topic fired = null;", "public void fireFired(BFoo event) {",
		"Type TYPE = null;", "public javax.baja.sys.Type getType() {", "throw new UnsupportedOperationException()",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "public void setBFacets") || strings.Count(out, "Property setpoint") != 1 {
		t.Errorf("a nested @Facet's name was read as a slot, or a slot made twice:\n%s", out)
	}
	if got, want := strings.Count(out, "\n"), strings.Count(src, "\n"); got != want {
		t.Errorf("%d lines, want the original %d (the members go on the closing brace's line)", got, want)
	}
}

func TestEmulateLeavesAlone(t *testing.T) {
	t.Parallel()
	for name, src := range map[string]string{
		"no annotation":     "public class A { int getFoo() { return 1; } }\n",
		"a comment":         "// @NiagaraProperty(name = \"x\", type = \"int\")\npublic class A { }\n",
		"a string":          "public class A { String s = \"@NiagaraType class B { }\"; }\n",
		"an interface":      "@NiagaraType\npublic interface A { }\n",
		"an unbalanced one": "@NiagaraProperty(name = \"x\"\npublic class A {\n",
	} {
		if out := Emulate(src); out != src {
			t.Errorf("%s: source changed:\n%s", name, out)
		}
	}
}

func TestEmulateSkipsMembersTheSourceDeclares(t *testing.T) {
	t.Parallel()
	src := "@NiagaraType\n@NiagaraProperty(name = \"n\", type = \"int\", defaultValue = \"0\")\n" +
		"public class A extends BComponent {\n  public static final Property n = null;\n" +
		"  public int getN() { return 1; }\n  public static final Type TYPE = Sys.loadType(A.class);\n" +
		"  public Type getType() { return TYPE; }\n  int f() { return getN() + n; }\n}\n"
	out := Emulate(src)
	for _, once := range []string{"Property n", "getN()", "Type TYPE", "Type getType()"} {
		if n := strings.Count(out, once); n != strings.Count(src, once) {
			t.Errorf("%q: %d times, want the %d the source has", once, n, strings.Count(src, once))
		}
	}
	if !strings.Contains(out, "public void setN(int v)") {
		t.Errorf("the missing setter was not added:\n%s", out)
	}
}

func TestEmulateAnnotatesEachOfTwoClasses(t *testing.T) {
	t.Parallel()
	src := "@NiagaraType @NiagaraProperty(name = \"a\", type = \"int\", defaultValue = \"0\")\n" +
		"public class A { }\n@NiagaraType @NiagaraProperty(name = \"b\", type = \"long\", defaultValue = \"0\")\n" +
		"class B { class In { } }\n"
	out := Emulate(src)
	ia, ib := strings.Index(out, "getA()"), strings.Index(out, "getB()")
	if ia < 0 || ib < 0 || ia > strings.Index(out, "class B") || ib < strings.Index(out, "class In") {
		t.Errorf("each class takes its own slots, B's before B's closing brace:\n%s", out)
	}
}
