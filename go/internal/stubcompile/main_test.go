package stubcompile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const kit = "build-n4-module-kit"

// repo is a throwaway kit tree plus a stubs directory with one hand-written Baja class.
type repo struct {
	t           *testing.T
	root, stubs string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	r := &repo{t: t, root: t.TempDir(), stubs: t.TempDir()}
	r.write(filepath.Join(r.stubs, "src/javax/baja/sys/BComponent.java"),
		"package javax.baja.sys;\npublic class BComponent {\n"+
			"  public String getName() { throw new UnsupportedOperationException(); }\n}\n")
	return r
}

func (r *repo) write(path, text string) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) guide(name, md string)   { r.write(filepath.Join(r.root, kit, "types", name), md) }
func (r *repo) source(rel, text string) { r.write(filepath.Join(r.root, kit, rel), text) }

// run executes Main with the repo's stubs and a fake junit path; env adds or overrides variables.
func (r *repo) run(env map[string]string, args ...string) (code int, out, errOut string) {
	var o, e bytes.Buffer
	vars := map[string]string{"KIT_JUNIT_JAR": "/none/junit.jar", "HOME": r.root, "XDG_CACHE_HOME": r.root + "/nocache"}
	for k, v := range env {
		vars[k] = v
	}
	s := cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return vars[k] }}
	args = append([]string{"--root", r.root}, args...)
	if _, set := vars["NO_STUBS_FLAG"]; !set {
		args = append([]string{"--stubs", r.stubs}, args...)
	}
	return Main(args, s), o.String(), e.String()
}

func fence(body string) string { return "# Guide\n\n```java\n" + body + "\n```\n" }

func TestMissingStubsIsItsOwnExitCodeNeverAPass(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c = null;"))
	code, out, errOut := r.run(map[string]string{"NO_STUBS_FLAG": "1", "KIT_STUBS_ROOT": r.root + "/empty"})
	if code != ExitNoStubs {
		t.Fatalf("exit = %d, want %d (stubs not available)\n%s%s", code, ExitNoStubs, out, errOut)
	}
	if !strings.Contains(errOut, "stubs not available, run stub-gen") || strings.Contains(out+errOut, "PASS") {
		t.Errorf("message = %q, want `stubs not available, run stub-gen` and no PASS", out+errOut)
	}
}

func TestMissingJunitIsNotAvailableToo(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	code, _, errOut := r.run(map[string]string{"KIT_JUNIT_JAR": "", "GRADLE_USER_HOME": r.root + "/nogradle"})
	if code != ExitNoStubs || !strings.Contains(errOut, "junit-4.13.2.jar") {
		t.Errorf("exit = %d, stderr = %q; want %d naming junit-4.13.2.jar", code, errOut, ExitNoStubs)
	}
}

func TestRealApiPasses(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c = new BComponent();\nString n = c.getName();"))
	r.source("templates/t/src/com/x/A.java", "package com.x;\nimport javax.baja.sys.BComponent;\n"+
		"public class A { String f(BComponent c) { return c.getName(); } }\n")
	code, out, errOut := r.run(nil)
	if code != ExitOK {
		t.Fatalf("exit = %d, want 0\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"files: 1 compile", "snippets: 1 compile", "PASS"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestWrongApiNameInASnippetFailsTheGate(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c = new BComponent();\nc.postAsync();"))
	code, out, _ := r.run(nil)
	if code != ExitFailed {
		t.Fatalf("exit = %d, want 1\n%s", code, out)
	}
	for _, want := range []string{"FAIL snippet:" + kit + "/types/a.md:", "a.md:3", "cannot find symbol", "postAsync"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestWrongApiNameInATemplateOrFixtureFailsTheGate(t *testing.T) {
	t.Parallel()
	for _, rel := range []string{"templates/t/src/A.java", "fixtures/F/F-rt/src/A.java"} {
		r := newRepo(t)
		r.source(rel, "import javax.baja.sys.BComponent;\npublic class A { Object f(BComponent c) { return c.getNom(); } }\n")
		code, out, _ := r.run(nil)
		if code != ExitFailed || !strings.Contains(out, "FAIL file:"+kit+"/"+rel) || !strings.Contains(out, "getNom") {
			t.Errorf("%s: exit = %d, output:\n%s", rel, code, out)
		}
	}
}

func TestSnippetShapesAreWrapped(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("import javax.baja.sys.BComponent;\npublic class Mine extends BComponent {\n}")+
		fence("public String name(BComponent c) { return c.getName(); }")+
		fence("BComponent c = new BComponent();\nc.getName();")+
		fence("package demo;\npublic class Mine { }")+
		fence("public class Mine { int x; }"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "snippets: 5 compile") {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
}

func TestAParseErrorDoesNotHideAnotherSnippetsTypeError(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c = ;")+fence("BComponent c = new BComponent();\nc.nope();")+
		fence("public class Same { }")+fence("public class Same { int y; }"))
	code, out, _ := r.run(nil)
	if code != ExitFailed || strings.Count(out, "FAIL snippet:") != 2 || !strings.Contains(out, "nope") ||
		!strings.Contains(out, "snippets: 2 compile (2 failed") {
		t.Errorf("exit = %d, want 2 failures (the syntax error and nope), two same-named classes compiled\n%s", code, out)
	}
}

func TestPseudoFencesAreSkippedAndCounted(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", "```java-pseudo\nnot java at all\n```\n\n```java\n// pseudo\nwhile (more...) { }\n```\n\n"+
		fence("BComponent c;"))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "2 pseudo skipped") || !strings.Contains(out, "snippets: 1 compile") {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
}

func TestMissingJavacAndBadUsage(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	code, _, errOut := r.run(nil, "--javac", "/no/such/javac")
	if code != ExitNoJavac || !strings.Contains(errOut, "javac") {
		t.Errorf("exit = %d, stderr = %q; want %d", code, errOut, ExitNoJavac)
	}
	if code, _, _ := r.run(nil, "--bogus"); code != ExitUsage {
		t.Errorf("exit = %d, want %d", code, ExitUsage)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
