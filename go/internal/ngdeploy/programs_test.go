package ngdeploy

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// newVersions makes the built jars a newer version than the deployed ones, so a run with every program deploys.
func newVersions(t *testing.T) {
	t.Setenv("FAKE_OLD_VERSION", "1.0")
	t.Setenv("FAKE_NEW_VERSION", "1.1")
}

// noPrograms takes the stubs of the named programs off PATH.
func noPrograms(f *fixture, names ...string) {
	for _, name := range names {
		f.remove(f.bin + "/" + name)
	}
}

// refusedUnwritten is the whole effect of a run refused for a missing program: exit 10, one line naming it,
// no command run, the station jars as they were, and no lock or backup left or made.
func refusedUnwritten(f *fixture, code int, missing string) {
	f.t.Helper()
	wantErr := "[ng-deploy] ERROR required program not found on PATH: " + missing + " (install it and run again; nothing was written)\n"
	if code != ExitEnv || f.err != wantErr || f.out != "" {
		f.t.Errorf("exit %d, want %d\nstdout: %q\nstderr: %q, want %q", code, ExitEnv, f.out, f.err, wantErr)
	}
	if calls := f.calls(); calls != "" {
		f.t.Errorf("commands ran:\n%s", calls)
	}
	entries, err := os.ReadDir(f.modules)
	if err != nil {
		f.t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"demo-rt.jar", "demo-ux.jar"}) || f.read(f.deployedJar("rt")) != "old-rt" {
		f.t.Errorf("the station changed: %v", names)
	}
	if f.exists(f.src+"/_backups") || f.exists(f.work+"/.last-deploy-sha") {
		f.t.Error("the run wrote a backup directory or a record")
	}
}

func TestAMissingProgramIsNamedBeforeAnythingIsWritten(t *testing.T) {
	cases := []struct {
		name    string
		gone    []string
		args    []string
		missing string
	}{
		{"unzip", []string{"unzip"}, nil, "unzip"},
		{"tar", []string{"tar"}, nil, "tar"},
		{"both", []string{"tar", "unzip"}, nil, "tar, unzip"},
		{"unzip without a backup", []string{"unzip", "tar"}, []string{"--no-backup"}, "unzip"},
		{"tar of a full backup", []string{"tar"}, []string{"--full-backup"}, "tar"},
		{"tar of a no-deploy backup", []string{"tar", "unzip"}, []string{"--no-deploy"}, "tar"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			newVersions(t)
			f.deployed()
			noPrograms(f, c.gone...)
			refusedUnwritten(f, f.run(c.args...), c.missing)
		})
	}
}

// A run is not refused for a program it does not run. No mode runs zip, which the fixture never has.
func TestARunNeedsOnlyTheProgramsItRuns(t *testing.T) {
	cases := []struct {
		name     string
		deployed bool
		gone     []string
		args     []string
	}{
		{"no-backup needs no tar", true, []string{"tar"}, []string{"--no-backup"}},
		{"a first deploy has nothing to archive", false, []string{"tar"}, nil},
		{"no-deploy runs no unzip", true, []string{"unzip"}, []string{"--no-deploy"}},
		{"no-deploy without a backup needs neither", true, []string{"unzip", "tar"}, []string{"--no-deploy", "--no-backup"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			newVersions(t)
			if c.deployed {
				f.deployed()
			}
			noPrograms(f, c.gone...)
			f.want(f.run(c.args...), ExitOK)
			if strings.Contains(f.err, "not found on PATH") {
				t.Errorf("stderr:\n%s", f.err)
			}
		})
	}
}
