package kitdoctor

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func runMain(h Host, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Command(h)(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(string) string { return "" }})
	return code, out.String(), errb.String()
}

func TestMainPrintsOneRowPerCheckAndExitsZero(t *testing.T) {
	h, _ := goodHost(t)
	code, out, errs := runMain(h)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if n := strings.Count(out, "PASS  "); n != 7 {
		t.Errorf("%d PASS rows, want 7:\n%s", n, out)
	}
}

func TestMainWarnIsOnlyAFailureUnderStrict(t *testing.T) {
	h, f := goodHost(t)
	f.res["gh"] = Result{Exit: 1}
	if code, _, _ := runMain(h); code != 0 {
		t.Errorf("WARN without --strict: exit %d, want 0", code)
	}
	if code, _, _ := runMain(h, "--strict"); code != 1 {
		t.Errorf("WARN with --strict: exit %d, want 1", code)
	}
}

func TestMainFailExitsOne(t *testing.T) {
	h, f := goodHost(t)
	f.res["install-hooks.sh"] = Result{Exit: 1, Out: "hooksPath differs\n"}
	code, out, _ := runMain(h)
	if code != 1 || !strings.Contains(out, "FAIL  Git hooks") {
		t.Errorf("exit %d:\n%s", code, out)
	}
}

func TestMainJSON(t *testing.T) {
	h, _ := goodHost(t)
	code, out, _ := runMain(h, "--json")
	var got struct{ Rows []Row }
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || len(got.Rows) != 7 {
		t.Errorf("exit %d, output %q", code, out)
	}
}

func TestMainUsageErrorsExitTwo(t *testing.T) {
	h, _ := goodHost(t)
	for _, args := range [][]string{{"--nope"}, {"extra"}, {"--timeout", "0s"}, {"--kit", ""}, {"--niagara-home", ""}} {
		code, out, errs := runMain(h, args...)
		if code != 2 || out != "" || !strings.Contains(errs, "usage: kit-doctor") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
}

func TestMainHelpExitsZero(t *testing.T) {
	h, _ := goodHost(t)
	code, out, _ := runMain(h, "-h")
	if code != 0 || !strings.Contains(out, "usage: kit-doctor") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

func TestMainFlagsOverrideTheHost(t *testing.T) {
	h, f := goodHost(t)
	home := install(t, t.TempDir()+"/other", "4.14.0.1")
	_, out, _ := runMain(h, "--kit", "/other-kit", "--jvm-dir", "/j", "--niagara-home", home)
	c, _ := f.callOf("preflight.sh")
	want := "/other-kit/build-n4-module-kit/toolbelt/preflight.sh"
	if !has(joined(c.argv), want, "--jvm-dir /j") || !strings.Contains(out, "4.14.0.1") {
		t.Errorf("call %v\n%s", c.argv, out)
	}
}
