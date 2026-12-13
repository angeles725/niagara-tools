package reportmodule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBash returns a PATH directory whose `bash` only appends its arguments to log and exits 0: every wrapper
// (#!/usr/bin/env bash) a run starts is recorded there and does nothing.
func fakeBash(t *testing.T) (pathDir, log string) {
	t.Helper()
	pathDir, log = t.TempDir(), filepath.Join(t.TempDir(), "spawned")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + log + "\nexit 0\n"
	must(t, os.WriteFile(filepath.Join(pathDir, "bash"), []byte(script), 0o755))
	return pathDir, log
}

func kitToolbelt(t *testing.T) string {
	t.Helper()
	tb, err := filepath.Abs("../../../build-n4-module-kit/toolbelt")
	must(t, err)
	return tb
}

func spawned(t *testing.T, log string) string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return ""
	}
	must(t, err)
	return string(b)
}

// #1503: a lint member of the kit's own toolbelt runs in this process: no bash wrapper, no n4lint to build, the
// same rows and exit code the wrapper gave.
func TestKitLintMembersSpawnNoBash(t *testing.T) {
	bin, log := fakeBash(t)
	x := runner{tb: kitToolbelt(t), env: []string{"PATH=" + bin}}
	empty := t.TempDir()
	out, code, ok := x.member("lint-timers", empty)
	want := "ERROR  lint-timers  " + empty + "  no *.java sources found (wrong path or empty source tree)"
	if out != want || code != 3 || !ok {
		t.Errorf("lint-timers = %q, %d, %v; want %q, 3, true", out, code, ok, want)
	}
	if s := spawned(t, log); s != "" {
		t.Errorf("a process was started for a lint member:\n%s", s)
	}
}

// A member that is not a plain n4lint wrapper still runs as its script: lint-vendor-floor passes its own flags, and
// lint-ntpl-manifest-deps reads the process environment.
func TestOtherMembersStillRunAsScripts(t *testing.T) {
	for _, script := range []string{"lint-vendor-floor", "lint-ntpl-manifest-deps", "verify-module"} {
		bin, log := fakeBash(t)
		x := runner{tb: kitToolbelt(t), env: []string{"PATH=" + bin}}
		x.member(script, t.TempDir())
		if !strings.Contains(spawned(t, log), script+".sh") {
			t.Errorf("%s: no script was started, got %q", script, spawned(t, log))
		}
	}
}

// A stubbed toolbelt (tests/helpers/stub-toolbelt.bash: links to every entry, one replaced by a script) runs its
// stub: the replaced member is no sibling of the kit's report-module.sh.
func TestAStubbedMemberRunsItsStub(t *testing.T) {
	tb, stub := kitToolbelt(t), t.TempDir()
	entries, err := os.ReadDir(tb)
	must(t, err)
	for _, e := range entries {
		if e.Name() != "lint-timers.sh" {
			must(t, os.Symlink(filepath.Join(tb, e.Name()), filepath.Join(stub, e.Name())))
		}
	}
	must(t, os.WriteFile(filepath.Join(stub, "lint-timers.sh"), []byte("#!/usr/bin/env bash\necho STUBBED\nexit 1\n"), 0o755))
	x := runner{tb: stub, env: []string{"PATH=/usr/bin:/bin"}}
	if out, code, _ := x.member("lint-timers", t.TempDir()); out != "STUBBED" || code != 1 {
		t.Errorf("stubbed member = %q, %d; want STUBBED, 1", out, code)
	}
}

// A toolbelt with no report-module.sh beside its members is not the kit's: its wrappers run as scripts.
func TestAToolbeltWithoutReportModuleRunsScripts(t *testing.T) {
	bin, log := fakeBash(t)
	tb := t.TempDir()
	must(t, os.Symlink(filepath.Join(kitToolbelt(t), "lint-timers.sh"), filepath.Join(tb, "lint-timers.sh")))
	x := runner{tb: tb, env: []string{"PATH=" + bin}}
	x.member("lint-timers", t.TempDir())
	if !strings.Contains(spawned(t, log), "lint-timers.sh") {
		t.Errorf("the wrapper was not started, got %q", spawned(t, log))
	}
}
