package stubcompile

import (
	"strings"
	"testing"
)

func TestExtractTakesJavaFencesAndCountsPseudo(t *testing.T) {
	t.Parallel()
	md := "text\n```java\nint a;\n```\n```java-pseudo\nx\n```\n```kotlin\nval x\n```\n" +
		"```java pseudo\ny\n```\n```java\n// pseudo: sketch\nz\n```\n- item\n\n  ```java\n  int b;\n  ```\n```java\n```\n"
	got, pseudo := Extract("g.md", md)
	if pseudo != 3 {
		t.Errorf("pseudo = %d, want 3 (java-pseudo, `java pseudo`, `// pseudo`)", pseudo)
	}
	if len(got) != 2 || got[0].Text != "int a;" || got[0].Line != 2 || got[1].Text != "int b;" || got[1].Line != 20 {
		t.Errorf("snippets = %+v, want `int a;` at line 2 and the dedented `int b;` at line 20 (empty fence skipped)", got)
	}
}

func TestSnippetHashFollowsTheContentNotTheLine(t *testing.T) {
	t.Parallel()
	a, _ := Extract("g.md", "```java\nint a;  \n```\n")
	b, _ := Extract("g.md", "x\n\n```java\nint a;\n```\n")
	c, _ := Extract("g.md", "```java\nint b;\n```\n")
	if a[0].Hash != b[0].Hash || a[0].Hash == c[0].Hash {
		t.Errorf("hashes %s %s %s: want trailing space and line moves ignored, an edit to differ",
			a[0].Hash, b[0].Hash, c[0].Hash)
	}
	if got := a[0].ID(); got != "snippet:g.md:"+a[0].Hash {
		t.Errorf("baseline identity = %s", got)
	}
}

func TestVariantsWrapByShape(t *testing.T) {
	t.Parallel()
	unit := Variants(Snippet{Text: "import a.B;\npublic class X {}\npublic class Y {}"}, 7, "import p.*;\n")
	if len(unit) != 1 || unit[0].Path != "stubsnip/s7/X.java" || strings.Count(unit[0].Text, "public class") != 1 ||
		!strings.Contains(unit[0].Text, "package stubsnip.s7;\nimport p.*;\nimport a.B;") {
		t.Errorf("a unit snippet: %+v", unit)
	}
	two := Variants(Snippet{Text: "int x = 1;"}, 3, "")
	if len(two) != 2 || !strings.Contains(two[0].Text, "class Snip3 {\nint x = 1;") ||
		!strings.Contains(two[1].Text, "void m()") {
		t.Errorf("a fragment is tried as members, then as statements: %+v", two)
	}
	pk := Variants(Snippet{Text: "package demo.q;\nclass Z {}"}, 1, "")
	if pk[0].Path != "demo/q/Snippet.java" || pk[0].FQNs[0] != "demo.q.Z" {
		t.Errorf("a declared package is kept: %+v", pk)
	}
}

func TestParseTakesTheSymbolLine(t *testing.T) {
	t.Parallel()
	out := "/t/A.java:3: error: cannot find symbol\n  x.y();\n   ^\n  symbol:   method y()\n  location: x\n" +
		"/t/B.java:9: error: ';' expected\n1 error\n"
	ds := parse(out)
	if len(ds) != 2 || ds[0].Msg != "cannot find symbol (method y())" || ds[0].Line != 3 || ds[1].Msg != "';' expected" {
		t.Errorf("diags = %+v", ds)
	}
}
