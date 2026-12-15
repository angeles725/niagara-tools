package stubcompile

import (
	"path/filepath"
	"strings"
	"testing"
)

// A snippet that declares its own type has one shape to compile as; when that fails the snippet fails, as one with a
// wrapped shape does after both are tried (it once passed, its failure dropped with the second round).
func TestSnippetThatDeclaresATypeFailsOnAnInventedApi(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("public class Mine extends BComponent { String f() { return getNom(); } }"))
	code, out, _ := r.run(nil)
	if code != ExitFailed || !contains(out, "getNom", "snippets: 0 compile (1 failed") {
		t.Errorf("exit = %d, want 1 on getNom\n%s", code, out)
	}
}

func contains(s string, subs ...string) bool {
	for _, w := range subs {
		if !strings.Contains(s, w) {
			return false
		}
	}
	return true
}

// A name the JDK supplies is never imported from a stub library that declares one of its own: a guide's IOException
// is java.io's, not that of a bundled library, and its `throws IOException` compiles.
func TestJDKNameIsNotShadowedByAStubLibraryClass(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(filepath.Join(r.stubs, "src/com/lib/IOException.java"), "package com.lib;\npublic class IOException { }\n")
	r.write(filepath.Join(r.stubs, "src/com/lib/Sole.java"), "package com.lib;\npublic class Sole { }\n")
	r.guide("a.md", fence("void f() throws IOException { throw new java.io.IOException(); }")+
		fence("Sole s = new Sole();"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "snippets: 2 compile") {
		t.Errorf("exit = %d, want 0 (IOException is java.io's, Sole imported from its only package)\n%s%s", code, out, errOut)
	}
}
