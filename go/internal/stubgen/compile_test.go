package stubgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// clientCompiles compiles one client source against the generated stubs and returns javac's verdict.
func clientCompiles(t *testing.T, src, client string) (bool, string) {
	t.Helper()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"client/C.java": "package client;\n" + client})
	out := javac(t, "-proc:none", "-sourcepath", src, "-d", t.TempDir(), filepath.Join(dir, "client/C.java"))
	return !strings.HasPrefix(out, "FAILED"), out
}

func TestRealApiCompilesAgainstTheStubs(t *testing.T) {
	src := gen(t)
	ok, out := clientCompiles(t, src, `import demo.*;
public class C extends Sub {
  int f() throws Exception {
    Impl i = new Impl(); Base.Mode m = Base.Mode.A; Base<String>.Inner in = i.new Inner(1);
    new SubThrower(); Shape<String> u = Shape.unit();
    return Base.MAX + Base.count(new int[0], null) + in.get() + m.label().length() + i.value().length();
  }
  @Marker void g() { run(null, "a", "b"); }
}`)
	if !ok {
		t.Fatalf("a client using only real API does not compile:\n%s", out)
	}
}

func TestInventedApiFailsAgainstTheStubs(t *testing.T) {
	src := gen(t)
	for name, client := range map[string]string{
		"missing method":    "public class C { Object o = new demo.Impl().valueAsync(); }",
		"missing class":     "public class C { Object o = new demo.BJobs(); }",
		"private member":    "public class C { Object o = new demo.Impl().hidden; }",
		"missing enum":      "public class C { Object o = demo.Base.Mode.C; }",
		"abstract no-new":   "public class C { Object o = new demo.Base<String>(\"a\", 1); }",
		"wrong arguments":   "public class C { Object o = new demo.Impl(1); }",
		"unhandled checked": "public class C { void f() { new demo.SubThrower(); } }",
	} {
		if ok, _ := clientCompiles(t, src, client); ok {
			t.Errorf("%s: compiled, but the stubs should reject it", name)
		}
	}
}
