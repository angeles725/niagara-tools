package n4kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerbsPassArgumentsUnchanged(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	for verb, tool := range map[string]string{
		"new": "scaffold-module.sh", "build": "build.sh", "deploy": "ng-deploy.sh",
		"lint": "report-module.sh", "state": "kit-state.sh",
	} {
		code, out, errs := run(t, kit, verb, "a b", "--flag=1", "")
		want := "ran " + tool + " [a b --flag=1 ]\n"
		if code != 0 || out != want || errs != "" {
			t.Errorf("%s: code %d out %q err %q, want 0 %q and no stderr", verb, code, out, errs, want)
		}
	}
}

func TestVerbsKeepTheToolExitCode(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	for _, verb := range []string{"new", "build", "deploy", "lint", "state"} {
		if code, out, errs := run(t, kit, verb, "--exit=50"); code != 50 {
			t.Errorf("%s: exit %d out %q err %q, want the tool's 50", verb, code, out, errs)
		}
	}
}

func TestSharedExitMapsThroughTheTable(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	for _, c := range []struct {
		verb string
		tool int
		want int
	}{
		{"build", 50, 5}, {"deploy", 50, 5}, {"build", 53, 4}, {"deploy", 53, 5}, {"build", 30, 6},
		{"deploy", 40, 7}, {"lint", 4, 4}, {"new", 3, 3}, {"deploy", 143, 130}, {"build", 77, 1},
		{"state", 0, 0},
	} {
		code, out, errs := run(t, kit, "--shared-exit", c.verb, "--exit="+itoa(c.tool))
		if code != c.want || !strings.HasPrefix(out, "ran ") {
			t.Errorf("%s %d: exit %d out %q err %q, want %d", c.verb, c.tool, code, out, errs, c.want)
		}
	}
}

func TestUnknownVerbAndNoVerbAreUsage(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	code, out, errs := run(t, kit, "frobnicate")
	if code != 2 || out != "" || !strings.Contains(errs, `unknown verb "frobnicate"`) ||
		!strings.Contains(errs, "n4kit --help") {
		t.Errorf("unknown verb: %d %q %q", code, out, errs)
	}
	code, out, errs = run(t, kit)
	if code != 2 || out != "" || !strings.Contains(errs, "usage: n4kit") {
		t.Errorf("no verb: %d %q %q", code, out, errs)
	}
}

func TestHelpListsVerbsAndPointsToToolHelp(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	for _, args := range [][]string{{"--help"}, {"help"}, {"-h"}} {
		code, out, errs := run(t, kit, args...)
		if code != 0 || errs != "" {
			t.Fatalf("%v: %d %q", args, code, errs)
		}
		for _, v := range []string{"new", "build", "deploy", "lint", "state", "doctor", "verify", "exit-codes"} {
			if !strings.Contains(out, "\n  "+v+" ") {
				t.Errorf("%v: help has no row for %s:\n%s", args, v, out)
			}
		}
		if !strings.Contains(out, "n4kit <verb> --help") {
			t.Errorf("%v: help does not point to the tool's own --help", args)
		}
	}
	code, out, _ := run(t, kit, "help", "build")
	if code != 0 || !strings.Contains(out, "toolbelt/build.sh") || !strings.Contains(out, "--help") {
		t.Errorf("help build: %d %q", code, out)
	}
	if code, _, errs := run(t, kit, "help", "nope"); code != 2 || !strings.Contains(errs, `unknown verb "nope"`) {
		t.Errorf("help nope: %d %q", code, errs)
	}
}

func TestDoctorRunsTheCommandWhenItExists(t *testing.T) {
	_, kit := fakeRepo(t, "scripts/doctor.sh")
	t.Parallel()
	code, out, _ := run(t, kit, "doctor", "--exit=9", "--json")
	if code != 9 || out != "ran doctor.sh [--exit=9 --json]\n" {
		t.Errorf("doctor: %d %q", code, out)
	}
}

func TestDoctorIsNotYetAvailable(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	code, out, errs := run(t, kit, "doctor", "--x")
	if code != 69 || out != "" || errs != "n4kit: doctor: not yet available (#1552)\n" {
		t.Errorf("doctor: %d %q %q", code, out, errs)
	}
}

// Rule (#1573): verify runs toolbelt/verify-live.sh with the arguments unchanged and keeps its exit code; under
// --shared-exit the codes of that tool map through the table: 1 failed, 2 usage, 3 prerequisite, 4 incomplete.
func TestVerifyRunsVerifyLive(t *testing.T) {
	_, kit := fakeRepo(t, "build-n4-module-kit/toolbelt/verify-live.sh")
	t.Parallel()
	code, out, _ := run(t, kit, "verify", "--exit=4", "--module", "MyModule")
	if code != 4 || out != "ran verify-live.sh [--exit=4 --module MyModule]\n" {
		t.Errorf("verify: %d %q", code, out)
	}
	for tool, want := range map[int]int{0: 0, 1: 1, 2: 2, 3: 3, 4: 4} {
		if got := Shared("verify", tool); got != want {
			t.Errorf("Shared(verify, %d) = %d, want %d", tool, got, want)
		}
	}
	if !strings.Contains(Markdown(), "| `verify` | `verify-live.sh` | 4 | incomplete | ") {
		t.Errorf("the markdown table has no row for verify-live.sh exit 4")
	}
}

func TestMissingToolAndMissingRootArePrerequisites(t *testing.T) {
	t.Parallel()
	code, out, errs := run(t, t.TempDir()+"/build-n4-module-kit", "build")
	if code != 3 || out != "" || !strings.Contains(errs, "n4kit: build: tool not found: ") {
		t.Errorf("missing tool: %d %q %q", code, out, errs)
	}
	code, _, errs = run(t, "", "build")
	if code != 3 || !strings.Contains(errs, RootEnv) {
		t.Errorf("no root: %d %q", code, errs)
	}
}

// signalScript is build.sh for the signal cases: --signal kills the child with SIGTERM, --exit=<n> exits normally.
const signalScript = "#!/usr/bin/env bash\n" +
	"case \"${1:-}\" in --signal) kill -TERM $$; sleep 5 ;; --exit=*) exit \"${1#--exit=}\" ;; esac\n"

// The same raw code keeps its verb: build 53 is incomplete (4), deploy 53 a refusal (5); deploy 40 (copy undone)
// and 41 (copied, record failed) share the deploy class but stay distinct raw codes and table rows.
func TestSameRawCodeStaysDistinctPerVerb(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	for _, c := range []struct {
		verb        string
		raw, shared int
		meaning     string
	}{
		{"build", 53, 4, "report-module INCOMPLETE"}, {"deploy", 53, 5, "schema-risk precheck"},
		{"deploy", 40, 7, "(all-or-nothing, undone)"}, {"deploy", 41, 7, "jars copied, the deployed commit"},
	} {
		if code, _, errs := run(t, kit, c.verb, "--exit="+itoa(c.raw)); code != c.raw || errs != "" {
			t.Errorf("%s %d raw: %d %q", c.verb, c.raw, code, errs)
		}
		if code, _, _ := run(t, kit, "--shared-exit", c.verb, "--exit="+itoa(c.raw)); code != c.shared {
			t.Errorf("%s %d shared: %d, want %d", c.verb, c.raw, code, c.shared)
		}
		found := false
		for _, r := range Rows {
			found = found || (r.Verb == c.verb && r.Code == c.raw && strings.Contains(r.Meaning, c.meaning))
		}
		if !found {
			t.Errorf("no row %s %d %q", c.verb, c.raw, c.meaning)
		}
	}
}

// A child killed by SIGTERM is observed as a signal (stderr names it, n4kit's 3, shared 1); a child that exits 143
// normally is passed through with no signal reported (build 143 shared 1, deploy 143 shared 130).
func TestChildSignalIsObservedApartFromExit143(t *testing.T) {
	repo, kit := fakeRepo(t)
	for _, rel := range []string{"build-n4-module-kit/toolbelt/build.sh", "scripts/ng-deploy.sh"} {
		if err := os.WriteFile(filepath.Join(repo, rel), []byte(signalScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Parallel()
	for _, c := range []struct {
		args       []string
		code       int
		wantStderr string
	}{
		{[]string{"build", "--signal"}, 3, "n4kit: build.sh: signal: terminated\n"},
		{[]string{"--shared-exit", "build", "--signal"}, 1, "n4kit: build.sh: signal: terminated\n"},
		{[]string{"build", "--exit=143"}, 143, ""},
		{[]string{"--shared-exit", "build", "--exit=143"}, 1, ""},
		{[]string{"deploy", "--exit=143"}, 143, ""},
		{[]string{"--shared-exit", "deploy", "--exit=143"}, 130, ""},
	} {
		if code, out, errs := run(t, kit, c.args...); code != c.code || out != "" || errs != c.wantStderr {
			t.Errorf("%q: %d %q %q, want %d %q", c.args, code, out, errs, c.code, c.wantStderr)
		}
	}
}
