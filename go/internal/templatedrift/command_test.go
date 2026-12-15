package templatedrift

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// fixtures is the package's own copy of tests/fixtures/template-drift (tests/template-drift.bats TD9 keeps them equal):
// the Go test reads no file outside its package.
const fixtures = "testdata"

type result struct {
	code     int
	out, err string
}

func run(args ...string) result {
	var out, errb bytes.Buffer
	code := Main(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(string) string { return "" }})
	return result{code, out.String(), errb.String()}
}

// copyTree copies the regular files of src into dst (a test composes a module root from the fixtures).
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dst, rel)), 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOldShapesAreDriftAndNamedNeutrally(t *testing.T) {
	r := run(fixtures + "/old/Acme")
	if r.code != 1 || r.err != "" {
		t.Fatalf("code=%d err=%q out=%q", r.code, r.err, r.out)
	}
	for _, want := range []string{
		"dashboard-login  old  kit-common=no",
		"service-job  old  kit-common=no",
		"missing  login-first-screen  LoginRequest.java: the first screen is chosen from the station's schemes",
		"missing  login-no-session-per-hit  LoginRequest.java: an anonymous hit on the login page creates no web session",
		"missing  login-asset-paths  LoginAssets.java: asset paths are normalised before lookup",
		"missing  export-formula-safe-cells  AcmeExport.java: export cells are formula-safe",
		"missing  export-streamed-rows  BAcmeExportJob.java: export rows stream through a writer",
		"missing  export-log-every-nth-row  BAcmeExportJob.java: the job logs one message per N rows",
		"template-drift: roots=1 drift=1 dashboard-login-old=1 service-job-old=1\n",
	} {
		if !strings.Contains(r.out, want) {
			t.Errorf("output lacks %q:\n%s", want, r.out)
		}
	}
	if strings.Contains(r.out, "login-redirect-target") {
		t.Errorf("the redirect rule shipped with the first template; it is no drift:\n%s", r.out)
	}
	for _, word := range []string{"vulnerab", "exploit", "attack", "injection"} {
		if strings.Contains(strings.ToLower(r.out), word) {
			t.Errorf("output names %q: %s", word, r.out)
		}
	}
}

func TestCurrentCopyIsNotDrift(t *testing.T) {
	r := run(fixtures + "/current/Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q out=%q", r.code, r.err, r.out)
	}
	for _, want := range []string{"dashboard-login  current  kit-common=no", "service-job  current  kit-common=no",
		"template-drift: roots=1 drift=0 dashboard-login-old=0 service-job-old=0\n"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("output lacks %q:\n%s", want, r.out)
		}
	}
	if strings.Contains(r.out, "missing") {
		t.Errorf("a current copy lacks no fix:\n%s", r.out)
	}
}

func TestSharedCoresAreCurrentAndSayKitCommon(t *testing.T) {
	r := run(fixtures + "/shared/Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q out=%q", r.code, r.err, r.out)
	}
	for _, want := range []string{"dashboard-login  current  kit-common=yes", "service-job  current  kit-common=yes"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("output lacks %q:\n%s", want, r.out)
		}
	}
}

func TestSummaryPrintsCountsOnlyAndNoPath(t *testing.T) {
	group := t.TempDir()
	copyTree(t, fixtures+"/old/Acme", filepath.Join(group, "one"))
	copyTree(t, fixtures+"/current/Acme", filepath.Join(group, "two"))
	r := run("--summary", group)
	if r.code != 1 || r.out != "template-drift: roots=2 drift=1 dashboard-login-old=1 service-job-old=1\n" {
		t.Fatalf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}

func TestOneRootCanBeOldForOneTemplateOnly(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixtures+"/current/Acme", root)
	copyTree(t, fixtures+"/old/Acme/Acme-rt/src/com/example/Acme/login", root+"/Acme-rt/src/com/example/Acme/login")
	r := run("--summary", root)
	if r.code != 1 || !strings.Contains(r.out, "dashboard-login-old=1 service-job-old=0") {
		t.Fatalf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}

func TestNoTemplateCodeIsClean(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(root+"/Plain-rt/src/com/x", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/Plain-rt/src/com/x/A.java", []byte("package com.x; class A {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(root)
	if r.code != 0 || !strings.Contains(r.out, "no template code") || !strings.Contains(r.out, "roots=1 drift=0") {
		t.Fatalf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}

func TestOldPatternInACommentOrStringIsNotDrift(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixtures+"/current/Acme", root)
	f := root + "/Acme-rt/src/com/example/Acme/login/LoginRequest.java"
	data, _ := os.ReadFile(f)
	extra := "// .digest(scheme == null || x)\n/* getSession(req, true) */\n" +
		"class Z { String s = \"getSession(req, true)\"; }\n"
	if err := os.WriteFile(f, append(data, extra...), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := run(root); r.code != 0 {
		t.Fatalf("code=%d out=%q", r.code, r.out)
	}
}

func TestUsageAndNoSource(t *testing.T) {
	for _, args := range [][]string{{}, {"--nope", "x"}} {
		if r := run(args...); r.code != 2 || !strings.Contains(r.err, "usage: template-drift.sh") || r.out != "" {
			t.Errorf("%v: code=%d err=%q out=%q", args, r.code, r.err, r.out)
		}
	}
	empty := t.TempDir()
	for _, arg := range []string{empty, empty + "/missing"} {
		if r := run(arg); r.code != 3 || !strings.Contains(r.err, "no module root") || r.out != "" {
			t.Errorf("%s: code=%d err=%q out=%q", arg, r.code, r.err, r.out)
		}
	}
}
