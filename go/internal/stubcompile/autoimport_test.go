package stubcompile

import (
	"path/filepath"
	"strings"
	"testing"
)

// addStubs writes extra stub classes (path -> text) under the repo's stubs directory.
func (r *repo) addStubs(files map[string]string) {
	for p, text := range files {
		r.write(filepath.Join(r.stubs, "src", p), text)
	}
}

func stubClass(pkg, name string) string {
	return "package " + pkg + ";\npublic class " + name + " { public int size() { return 0; } }\n"
}

// TestSnippetsGetTheImportsTheGuidesOmit (#1571): a guide shows `BITable t;` without its import. The stubs know where
// BITable lives, so the snippet compiles; a class no stub has (an invented one) still fails.
func TestSnippetsGetTheImportsTheGuidesOmit(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.addStubs(map[string]string{
		"javax/baja/collection/BITable.java":  stubClass("javax.baja.collection", "BITable"),
		"javax/baja/alarm/BAlarmService.java": stubClass("javax.baja.alarm", "BAlarmService"),
	})
	r.guide("a.md", fence("BITable t = null;\nint n = t.size();")+fence("int n = BAlarmService.class.getName().length();"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "snippets: 2 compile (0 failed") {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
	r.guide("b.md", fence("BHistoryExport e = null;"))
	code, out, _ = r.run(nil)
	if code != ExitFailed || !strings.Contains(out, "cannot find symbol (class BHistoryExport)") {
		t.Errorf("an invented class: exit = %d\n%s", code, out)
	}
}

func TestAutoImportSkipsNamesTheSnippetDeclaresAndAmbiguousOnes(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.addStubs(map[string]string{
		"javax/baja/collection/BITable.java": stubClass("javax.baja.collection", "BITable"),
		"com/a/Twin.java":                    stubClass("com.a", "Twin"),
		"com/b/Twin.java":                    stubClass("com.b", "Twin"),
		"javax/baja/x/Pick.java":             stubClass("javax.baja.x", "Pick"),
		"org/z/Pick.java":                    stubClass("org.z", "Pick"),
	})
	own := "class BITable { int size() { return 1; } }\nclass User { int f(BITable t) { return t.size(); } }"
	r.guide("a.md", fence(own)+fence("Pick p = null;\nint n = p.size();"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "snippets: 2 compile (0 failed") {
		t.Fatalf("a snippet's own class, and a name with one javax.baja candidate: exit = %d\n%s%s", code, out, errOut)
	}
	r.guide("b.md", fence("Twin t = null;"))
	code, out, _ = r.run(nil)
	if code != ExitFailed || !strings.Contains(out, "cannot find symbol (class Twin)") {
		t.Errorf("an ambiguous name must not be guessed: exit = %d\n%s", code, out)
	}
}

func TestImportsLeavesTheSnippetsOwnImportsAlone(t *testing.T) {
	t.Parallel()
	ix := NameIndex{"Level": {"javax.baja.log"}, "BFoo": {"javax.baja.sys"}, "Both": {"a.b", "c.d"}}
	got := ix.Imports("import java.util.logging.Level;\nclass X { Level l; BFoo f; Both b; static import_ x; }")
	if got != "import javax.baja.sys.BFoo;\n" {
		t.Errorf("imports = %q, want only BFoo (Level is imported by the snippet, Both is ambiguous)", got)
	}
}
