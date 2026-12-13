package buildmodule

import (
	"os"
	"strings"
	"testing"
)

// during is what a directory held while the stub gradlew ran ("-" when it never ran).
func (f *fixture) during(dir string) string {
	got := f.read(f.dir + "/during-" + strings.ReplaceAll(dir, "/", "_"))
	if got == "" {
		return "-"
	}
	return strings.TrimSpace(got)
}

func (f *fixture) watch(dirs ...string) {
	var body string
	for _, d := range dirs {
		body += "ls -A '" + d + "' > '" + f.dir + "/during-" + strings.ReplaceAll(d, "/", "_") + "'\n"
		f.mkdir(d)
	}
	f.does("gradlew", body)
}

// --scratch <dir> (#1493): the run's temporary files (the baseline snapshot of the deployed jars) are made in a
// subdirectory of the caller's dir, not in $TMPDIR; the run removes that subdirectory and nothing else.
func TestScratchHoldsTheBaselineSnapshot(t *testing.T) {
	f := newFixture(t)
	f.signs()
	scratch, tmp := f.dir+"/scratch", f.dir+"/tmpdir"
	f.watch(scratch, tmp)
	f.env["TMPDIR"] = tmp
	f.write(scratch+"/mine.txt", "keep")
	f.jar(f.home+"/modules/Foo-rt.jar", "1.0", "x", "NIAGARA4")
	code := f.build("--scratch", scratch, "--no-report", "--no-drift-check")
	f.wants("scratch", code, ExitOK)
	f.mkdir(f.dir)
	if got := f.during(scratch); !strings.HasPrefix(got, "mine.txt") {
		t.Errorf("during the build the scratch dir held %q, want the caller's file", got)
	}
	if got := f.during(tmp); got != "" && got != "-" {
		t.Errorf("during the build $TMPDIR held %q, want nothing", got)
	}
	if entries, _ := os.ReadDir(scratch); len(entries) != 1 || entries[0].Name() != "mine.txt" {
		t.Errorf("after the run the scratch dir holds %v, want only the caller's mine.txt", entries)
	}
}

// The scratch dir the build names must be there: exit 1 with the dir named, as for any temporary it cannot make.
func TestScratchThatIsMissingFailsNamingIt(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.jar(f.home+"/modules/Foo-rt.jar", "1.0", "x", "NIAGARA4")
	f.wants("missing scratch", f.build("--scratch", f.dir+"/nope", "--no-report"), ExitFault, "cannot make a temporary directory in "+f.dir+"/nope")
	if f.call("gradlew") != "" {
		t.Error("gradle ran")
	}
}

func TestScratchWithoutAValueIsUsage(t *testing.T) {
	f := newFixture(t)
	f.wants("no value", f.run("--scratch"), ExitUsage)
	f.wants("empty value", f.run("--scratch", "", f.root, "Foo", f.home), ExitUsage)
}

// Without the option the temporaries go to $TMPDIR, as before.
func TestWithoutScratchTheTemporariesGoToTMPDIR(t *testing.T) {
	f := newFixture(t)
	f.signs()
	tmp := f.dir + "/tmpdir"
	f.watch(tmp)
	f.env["TMPDIR"] = tmp
	f.jar(f.home+"/modules/Foo-rt.jar", "1.0", "x", "NIAGARA4")
	f.wants("TMPDIR", f.build("--no-report", "--no-drift-check"), ExitOK)
	if got := f.during(tmp); !strings.HasPrefix(got, "tmp.") {
		t.Errorf("during the build $TMPDIR held %q, want the run's tmp.* subdirectory", got)
	}
}
