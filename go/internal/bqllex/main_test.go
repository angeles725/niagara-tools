package bqllex

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// fixture is a fake install (the three jars), a stub javac that writes the class it is asked for and a stub java
// that logs one line per start and answers FAIL for a query that holds BAD and OK for the others.
type fixture struct{ home, bin, cache, log string }

func write(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{home: t.TempDir(), bin: t.TempDir(), cache: t.TempDir(), log: filepath.Join(t.TempDir(), "log")}
	for _, j := range []string{"modules/bql-rt.jar", "modules/baja.jar", "bin/ext/nre.jar"} {
		write(t, filepath.Join(f.home, j), "", 0o644)
	}
	write(t, filepath.Join(f.bin, "javac"), "#!/bin/sh\necho javac >> '"+f.log+"'\n"+
		"while [ $# -gt 0 ]; do [ \"$1\" = -d ] && d=\"$2\"; shift; done\n: > \"$d/BqlLexHelper.class\"\n", 0o755)
	write(t, filepath.Join(f.bin, "java"), "#!/bin/sh\necho java \"$@\" >> '"+f.log+"'\n"+
		"while read l; do if printf %s \"$l\" | base64 -d | grep -q BAD; then "+
		"printf 'FAIL\\t(9): invalid.string.unterminated {x}\\n'; else echo OK; fi; done\n", 0o755)
	t.Setenv("PATH", f.bin+":/usr/bin:/bin")
	t.Setenv("JAVA_HOME", "")
	return f
}

func (f fixture) run(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	env := map[string]string{"NIAGARA_HOME": f.home, "XDG_CACHE_HOME": f.cache}
	code = Main(args, cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return env[k] }})
	return code, o.String(), e.String()
}

func (f fixture) count(word string) int {
	b, _ := os.ReadFile(f.log)
	return strings.Count(string(b), word+" ") + strings.Count(string(b), word+"\n")
}

func TestOneRowPerQueryAndOneJvmForAllOfThem(t *testing.T) {
	f := newFixture(t)
	src := filepath.Join(t.TempDir(), "A.java")
	write(t, src, "class A {\n String a = \"bql:select a from b:C\";\n"+
		" String b = \"bql:select BAD from b:C\";\n}\n", 0o644)
	code, out, errs := f.run("--query", "select q from r:S", src)
	want := "OK    <arg>:1  select q from r:S\n" +
		"OK    " + src + ":2  select a from b:C\n" +
		"FAIL  " + src + ":3  (9): invalid.string.unterminated {x}: select BAD from b:C\n" +
		"SUMMARY  bql-lex  queries=3 ok=2 fail=1 skipped=0\n"
	if code != 1 || out != want || errs != "" {
		t.Errorf("exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
	if f.count("java") != 1 {
		t.Errorf("the JVM started %d times, want 1 for the whole batch", f.count("java"))
	}
}

func TestEveryQueryOkExitsZeroAndTheHelperIsCompiledOnce(t *testing.T) {
	f := newFixture(t)
	for i := 0; i < 2; i++ {
		code, out, _ := f.run("--query", "select a from b:C")
		if code != 0 || !strings.HasSuffix(out, "SUMMARY  bql-lex  queries=1 ok=1 fail=0 skipped=0\n") {
			t.Fatalf("run %d: exit %d, out %q", i, code, out)
		}
	}
	if f.count("javac") != 1 {
		t.Errorf("javac ran %d times, want 1: the class is cached outside the repository", f.count("javac"))
	}
}

func TestNoQueryAtAllIsUsageExit2(t *testing.T) {
	code, out, errs := newFixture(t).run()
	if code != 2 || out != "" || !strings.Contains(errs, "usage: bql-lex") {
		t.Errorf("exit %d, out %q, err %q", code, out, errs)
	}
}

func TestAnUnknownOptionAndAMissingPathAreUsageExit2(t *testing.T) {
	f := newFixture(t)
	if code, _, errs := f.run("--bogus"); code != 2 || !strings.Contains(errs, "unknown option --bogus") {
		t.Errorf("unknown option: exit %d, err %q", code, errs)
	}
	code, _, errs := f.run("/no/such/path")
	if code != 2 || !strings.Contains(errs, "/no/such/path: no such file or directory") {
		t.Errorf("missing path: exit %d, err %q", code, errs)
	}
}

func TestNoInstallOrNoJarIsExit3NeverAPass(t *testing.T) {
	f := newFixture(t)
	f.home = ""
	if code, out, errs := f.run("--query", "select a from b:C"); code != 3 || out != "" ||
		!strings.Contains(errs, "no Niagara install: pass --niagara-home <dir> or set NIAGARA_HOME") {
		t.Errorf("no home: exit %d, out %q, err %q", code, out, errs)
	}
	f = newFixture(t)
	if err := os.Remove(filepath.Join(f.home, "modules/bql-rt.jar")); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := f.run("--query", "select a from b:C"); code != 3 || !strings.Contains(errs, "modules/bql-rt.jar") {
		t.Errorf("no jar: exit %d, err %q", code, errs)
	}
}

func TestNoJvmIsExit4(t *testing.T) {
	f := newFixture(t)
	t.Setenv("PATH", t.TempDir())
	code, out, errs := f.run("--query", "select a from b:C")
	if code != 4 || out != "" || !strings.Contains(errs, "no java") {
		t.Errorf("exit %d, out %q, err %q", code, out, errs)
	}
}

func TestDynamicQueriesAreCountedNotLexed(t *testing.T) {
	f := newFixture(t)
	src := filepath.Join(t.TempDir(), "A.java")
	write(t, src, "class A {\n String b = \"bql:select a from b:C where x = '\" + v;\n}\n", 0o644)
	code, out, _ := f.run(src)
	if code != 0 || out != "SUMMARY  bql-lex  queries=0 ok=0 fail=0 skipped=1\n" {
		t.Errorf("exit %d, out %q", code, out)
	}
}
