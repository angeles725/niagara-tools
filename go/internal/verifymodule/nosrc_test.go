package verifymodule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nosrcChecks = "typecount, facets, facets-req, ord-literal, phantom-dep, moduletest, cross-module-type, " +
	"transient-operator, compact3-import, subscription-leak, slot-wall, station-save"

// TestNoSrcCollapsesTheSkippedSourceChecks (#1490): without --src the twelve source checks print ONE SKIP row
// that names them, and a run that passes says so in its verdict, so "ALL PASS" cannot read as a full pass.
// The exit code stays 0. Declared difference from the bash tool: it printed one "no --src" row per check
// and the verdict "ALL PASS".
func TestNoSrcCollapsesTheSkippedSourceChecks(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"Foo-rt.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA")})
	code, out, stderr := runMain(dir, "@DIR@/Foo-rt.jar")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q, want 0 and none", code, stderr)
	}
	if n := strings.Count(out, "no --src"); n != 0 {
		t.Errorf("%d per-check \"no --src\" rows, want none:\n%s", n, out)
	}
	row := "SKIP  src-checks  @DIR@/Foo-rt.jar  --src not given: 12 checks not run (" + nosrcChecks + ")\n"
	if strings.Count(out, row) != 1 {
		t.Errorf("want exactly one row %q in\n%s", row, out)
	}
	want := "verify-module: 3 passed, 0 failed, 5 skipped, 0 warned -> ALL PASS (source checks not run)\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("want the summary %q at the end of\n%s", want, out)
	}
}

// TestNoSrcOnANonRtJar: moduletest answers "not an -rt jar" on its own and is not one of the
// checks the missing --src skipped, so the row names eleven.
func TestNoSrcOnANonRtJar(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"Foo-ux.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA")})
	_, out, _ := runMain(dir, "@DIR@/Foo-ux.jar")
	if !strings.Contains(out, "--src not given: 11 checks not run (typecount, facets, facets-req, ord-literal, phantom-dep, cross-module-type,") {
		t.Errorf("a -ux jar: want 11 checks, moduletest not among them, in\n%s", out)
	}
	if !strings.Contains(out, "not an -rt jar") {
		t.Errorf("a -ux jar: moduletest row lost in\n%s", out)
	}
}

// TestRequireSrc: --require-src fails a run whose source checks read nothing, without --src or without the
// jar's <part>/src (#1817), exit 1; a part with its src, or one declared empty, passes.
func TestRequireSrc(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"Foo-rt.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA"), "mod/keep.txt": "",
		"good/Foo-rt/src/A.java": "class A {}\n", "Foo-ux.jar": emptyMx,
		"empty/MODULE-MAP.md": emptyPartMap("empty-part: ux — kept")})
	for _, tc := range []struct {
		name    string
		args    []string
		code    int
		verdict string
	}{
		{"no --src", []string{"@DIR@/Foo-rt.jar"}, 1, "FAILED (--require-src: --src not given)"},
		{"no part src", []string{"--src", "@DIR@/mod", "@DIR@/Foo-rt.jar"}, 1, "FAILED (--require-src: no @DIR@/mod/Foo-rt/src)"},
		{"one jar of two without", []string{"--src", "@DIR@/good", "@DIR@/Foo-ux.jar", "@DIR@/Foo-rt.jar"}, 1, "FAILED"},
		{"part src", []string{"--src", "@DIR@/good", "@DIR@/Foo-rt.jar"}, 0, "ALL PASS"},
		{"declared empty", []string{"--src", "@DIR@/empty", "@DIR@/Foo-ux.jar"}, 0, "ALL PASS"},
	} {
		code, out, _ := runMain(dir, append([]string{"--require-src"}, tc.args...)...)
		if code != tc.code || !strings.HasSuffix(out, "-> "+tc.verdict+"\n") {
			t.Errorf("%s: exit %d, want %d and verdict %q:\n%s", tc.name, code, tc.code, tc.verdict, out)
		}
	}
	if code, out, _ := runMain(dir, "--src", "@DIR@/mod", "@DIR@/Foo-rt.jar"); code != 0 {
		t.Errorf("without --require-src: exit %d, want 0:\n%s", code, out)
	}
}

// TestSrcAtTheWrongLevelPrintsTheLayoutOnce: --src is <src>/<jar basename>/src; the first profile dir that
// is missing names that layout on stderr, once for the run however many checks and jars skip on it.
func TestSrcAtTheWrongLevelPrintsTheLayoutOnce(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"Foo-rt.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA"), "Bar-rt.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA"), "mod/keep.txt": ""})
	code, out, stderr := runMain(dir, "--src", "@DIR@/mod", "@DIR@/Foo-rt.jar", "@DIR@/Bar-rt.jar")
	want := "verify-module: --src @DIR@/mod has no @DIR@/mod/Foo-rt/src: expected <src>/<jar basename>/src, where <src> is the dir that holds the profile dirs, not a gradle root\n"
	if code != 0 || stderr != want {
		t.Errorf("exit %d stderr %q, want 0 and %q", code, stderr, want)
	}
	if !strings.Contains(out, "SKIP  facets") || !strings.Contains(out, "no @DIR@/mod/Foo-rt/src") {
		t.Errorf("the per-check rows must stay when --src is given:\n%s", out)
	}
}

// TestLinkedSourceFolder (#1817): a folder of sources linked into src/ from outside it is not a clean run:
// the verdict is INCOMPLETE and names the link.
func TestLinkedSourceFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"Foo-rt.jar": signedJar("ACMESIGN.SF", "ACMESIGN.RSA"),
		"mod/Foo-rt/src/A.java": "class A {}\n", "common/B.java": "class B {}\n"})
	if err := os.Symlink("../../../common", filepath.Join(dir, "mod/Foo-rt/src/linked")); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := runMain(dir, "--require-src", "--src", "@DIR@/mod", "@DIR@/Foo-rt.jar")
	if code != 3 || !strings.Contains(out, "INCOMPLETE") || !strings.Contains(stderr, "@DIR@/mod/Foo-rt/src/linked") {
		t.Errorf("exit %d, want 3, INCOMPLETE and the link named:\n%s%s", code, out, stderr)
	}
}
