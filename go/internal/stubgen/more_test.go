package stubgen

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func TestSupportStubsCoverTheTestNgApiTheTemplatesUse(t *testing.T) {
	src := gen(t)
	ok, out := clientCompiles(t, src, `import org.testng.Assert;
import org.testng.annotations.*;
public class C {
  @BeforeClass(alwaysRun = true) public void up() { }
  @AfterMethod public void down() { }
  @DataProvider(name = "d") public Object[][] d() { return null; }
  @Test(groups = {"g"}, priority = 2, dataProvider = "d", expectedExceptions = IllegalStateException.class)
  public void t() { Assert.assertEquals(1, 1); Assert.assertTrue(true, "m"); Assert.assertEquals("a", "b", "m");
    Assert.assertNotNull(this); Assert.assertEquals(1.0, 1.0, 0.1); Assert.fail("x"); }
}`)
	if !ok {
		t.Fatalf("TestNG usage does not compile against the support stubs:\n%s", out)
	}
	invented := "import org.testng.Assert;\npublic class C { void f() { Assert.assertEqualz(1, 1); } }"
	if ok, _ := clientCompiles(t, src, invented); ok {
		t.Error("an invented Assert method compiled")
	}
}

func TestFirstJarInNameOrderWinsADuplicate(t *testing.T) {
	t.Parallel()
	install := fakeInstall(t, map[string]map[string]string{
		"a-rt": {"d/Dup.java": "package d;\npublic class Dup { public void fromA() {} }"},
		"b-rt": {"d/Dup.java": "package d;\npublic class Dup { public void fromB() {} }"},
	})
	out := t.TempDir()
	res, err := Generate(Options{Install: install, Out: out})
	if err != nil || res.Duplicates != 1 || res.Written < 1 {
		t.Fatalf("result = %+v, err = %v; want one duplicate", res, err)
	}
	text := read(t, filepath.Join(out, "src/d/Dup.java"))
	if !strings.Contains(text, "fromA") || strings.Contains(text, "fromB") {
		t.Errorf("Dup.java = %s, want the class of a-rt.jar", text)
	}
}

func TestRerunReplacesItsOwnOutputButRefusesAForeignSrc(t *testing.T) {
	t.Parallel()
	install := fakeInstall(t, map[string]map[string]string{"a-rt": {"d/Dup.java": "package d;\npublic class Dup { }"}})
	out := t.TempDir()
	for i := 0; i < 2; i++ {
		if _, err := Generate(Options{Install: install, Out: out}); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	writeTree(t, out, map[string]string{"src/stale/Old.java": "package stale; class Old {}"})
	if _, err := Generate(Options{Install: install, Out: out}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "src/stale/Old.java")); err == nil {
		t.Error("a file of an earlier run survived the rerun")
	}
	foreign := t.TempDir()
	writeTree(t, foreign, map[string]string{"src/mine.txt": "keep"})
	_, err := Generate(Options{Install: install, Out: foreign})
	if err == nil || !strings.Contains(err.Error(), "did not write") {
		t.Errorf("err = %v, want a refusal to touch a src stub-gen did not write", err)
	}
	if read(t, filepath.Join(foreign, "src/mine.txt")) != "keep" {
		t.Error("the foreign src was changed")
	}
}

func TestInstallLibrariesLandInClasspathAndCompileMakesAJar(t *testing.T) {
	t.Parallel()
	install := fakeInstall(t, map[string]map[string]string{"a-rt": {"d/Dup.java": "package d;\npublic class Dup { }"}})
	writeJar(t, filepath.Join(install, "bin/ext/javax.servlet-api-3.1.0.jar"), t.TempDir())
	out := t.TempDir()
	if _, err := Generate(Options{Install: install, Out: out, Compile: true}); err != nil {
		t.Fatal(err)
	}
	if cp := read(t, filepath.Join(out, "classpath.txt")); !strings.Contains(cp, "javax.servlet-api-3.1.0.jar") {
		t.Errorf("classpath.txt = %q", cp)
	}
	if st, err := os.Stat(filepath.Join(out, "stubs.jar")); err != nil || st.Size() == 0 {
		t.Errorf("stubs.jar: %v", err)
	}
}

func TestTridiumJarsOfBinExtAreStubbedAndTheOthersAreLibraries(t *testing.T) {
	t.Parallel()
	install := fakeInstall(t, map[string]map[string]string{"a-rt": {"d/Dup.java": "package d;\npublic class Dup { }"}})
	sourceJar(t, filepath.Join(install, "bin/ext/nre.jar"), map[string]string{
		"javax/baja/nre/annotations/Tag.java": "package javax.baja.nre.annotations;\npublic @interface Tag { }"})
	sourceJar(t, filepath.Join(install, "bin/ext/thirdparty.jar"),
		map[string]string{"org/lib/Thing.java": "package org.lib;\npublic class Thing { }"})
	out := t.TempDir()
	if _, err := Generate(Options{Install: install, Out: out}); err != nil {
		t.Fatal(err)
	}
	read(t, filepath.Join(out, "src/javax/baja/nre/annotations/Tag.java"))
	if _, err := os.Stat(filepath.Join(out, "src/org/lib/Thing.java")); err == nil {
		t.Error("a third-party library was stubbed")
	}
	cp := read(t, filepath.Join(out, "classpath.txt"))
	if !strings.Contains(cp, "thirdparty.jar") || strings.Contains(cp, "nre.jar") {
		t.Errorf("classpath.txt = %q, want the library and not nre.jar", cp)
	}
}

func TestMainReportsCountsAndExitCodes(t *testing.T) {
	t.Parallel()
	install := fakeInstall(t, map[string]map[string]string{"demo-rt": demoSources})
	root := t.TempDir()
	run := func(args ...string) (int, string, string) {
		var o, e bytes.Buffer
		env := map[string]string{"KIT_STUBS_ROOT": root}
		s := cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string { return env[k] }}
		return Main(args, s), o.String(), e.String()
	}
	code, out, errOut := run("--install", install, "--version", "9.9.9.9")
	if code != ExitOK || !strings.Contains(out, "stub types written to "+filepath.Join(root, "9.9.9.9")) {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "9.9.9.9/src/demo/Base.java")); err != nil {
		t.Error(err)
	}
	code, _, errOut = run("--install", t.TempDir(), "--out", t.TempDir())
	if code != ExitFailed || !strings.Contains(errOut, "no modules/*.jar") {
		t.Errorf("an install without modules: exit = %d, %q", code, errOut)
	}
	if code, _, _ := run(); code != ExitUsage {
		t.Errorf("no --install: exit = %d, want %d", code, ExitUsage)
	}
	if code, _, errOut := run("--install", install); code != ExitUsage || !strings.Contains(errOut, "version") {
		t.Errorf("no version to name the output: exit = %d, %q", code, errOut)
	}
}

func TestParseRejectsGarbageAndTruncatedClasses(t *testing.T) {
	t.Parallel()
	if _, err := Parse([]byte("not a class")); err == nil {
		t.Error("garbage parsed")
	}
	dup := map[string]string{"d/Dup.java": "package d;\npublic class Dup { void f() {} }"}
	install := fakeInstall(t, map[string]map[string]string{"a-rt": dup})
	jar := filepath.Join(install, "modules", "a-rt.jar")
	cs, err := loadJar(jar)
	if err != nil || len(cs) != 1 || cs[0].Name != "d/Dup" {
		t.Fatalf("loadJar = %v, %v", cs, err)
	}
	if _, err := Parse([]byte{0xCA, 0xFE, 0xBA, 0xBE, 0, 0, 0, 52, 0, 40}); err == nil {
		t.Error("a class cut inside its constant pool parsed")
	}
}
