package buildmodule

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// javac makes the fixture's JDK 8 directory hold a stub javac that logs its arguments (and the list of sources
// its @file names) and then runs body. Asked its version it answers a JDK 8's and logs nothing.
func (f *fixture) javac(body string) { f.javacVersion("javac 1.8.0_402", body) }

// javacVersion is javac with the banner that -version prints: stderr for a 1.x one, as JDK 8, else stdout.
func (f *fixture) javacVersion(banner, body string) {
	f.t.Helper()
	path := f.dir + "/j8/bin/javac"
	redirect := ""
	if strings.HasPrefix(banner, "javac 1.") {
		redirect = " >&2"
	}
	shebang := "#!/usr/bin/env bash\n"
	answer := shebang + `if [ "${1-}" = -version ]; then echo "` + banner + `"` + redirect + "; exit 0; fi\n"
	f.write(path, answer+strings.TrimPrefix(strings.ReplaceAll(stub, "LOGDIR", f.dir), shebang))
	f.write(path+".do", `for a in "$@"; do case "$a" in @*) cp "${a#@}" "`+f.dir+`/javac.sources";; esac; done`+"\n"+body+"\n")
	if err := os.Chmod(path, 0o755); err != nil {
		f.t.Fatal(err)
	}
}

// TestCompileOnlyRunsJavacAndNothingElse (retro client-e-dashboard-live-check Δ30): javac gets the module's
// sources and the home's jars; no gradle, preflight, gate or report runs, no jar or build/ appears, and the
// run ends exit 0.
func TestCompileOnlyRunsJavacAndNothingElse(t *testing.T) {
	f := newFixture(t)
	f.javac("")
	f.write(f.home+"/modules/baja.jar", "x")
	f.write(f.root+"/Foo/Foo-ux/src/com/x/BUx.java", "")
	f.write(f.root+"/Foo/Foo-ux/src/rc/readme.txt", "")
	code := f.run("--compile-only", f.root, "Foo", f.home)
	f.wants("compile-only", code, ExitOK, "==> compile-only: 2 source file(s) of rt,ux against "+f.home+"/modules/*.jar and "+f.home+"/bin/ext/*.jar",
		"==> compile-only: 2 source file(s) compile")
	call := f.call("javac")
	for _, want := range []string{"<-source> <8> <-target> <8>", "<-proc:none>", "<-cp> <" + f.home + "/modules/*:" + f.home + "/bin/ext/*>"} {
		if !strings.Contains(call, want) {
			t.Errorf("javac call %q lacks %q", call, want)
		}
	}
	if got := f.read(f.dir + "/javac.sources"); got != f.root+"/Foo/Foo-rt/src/com/x/BFoo.java\n"+f.root+"/Foo/Foo-ux/src/com/x/BUx.java\n" {
		t.Errorf("sources handed to javac: %q", got)
	}
	for _, other := range []string{"gradlew", gateScript, preflightScript, reportScript} {
		if f.call(other) != "" {
			t.Errorf("%s ran: %s", other, f.calls())
		}
	}
	if _, err := os.Stat(f.root + "/Foo/Foo-rt/build"); err == nil {
		t.Error("a build/ directory was written")
	}
	if entries, _ := os.ReadDir(f.home + "/modules"); len(entries) != 1 {
		t.Errorf("modules/ changed: %v", entries)
	}
}

// A javac failure is its output on stderr, exit 30, and a message saying gradle was not run; the -d directory
// is gone afterwards.
func TestCompileOnlyJavacFailure(t *testing.T) {
	f := newFixture(t)
	f.javac(`echo "Foo-rt/src/com/x/BFoo.java:3: error: cannot find symbol" >&2; exit 1`)
	f.write(f.home+"/modules/baja.jar", "x")
	code := f.run("--compile-only", f.root, "Foo", f.home)
	f.wants("javac fails", code, ExitGradle, "BFoo.java:3: error: cannot find symbol", "javac failed (exit 1)", "gradle was not run")
	if strings.Contains(f.out, "source file(s) compile") {
		t.Errorf("success line after a failure: %s", f.out)
	}
	if !strings.Contains(f.err, "error: cannot find symbol") {
		t.Errorf("javac's diagnostic is not on stderr: %q", f.err)
	}
	if out := dArg(f.call("javac")); out == "" || fsutil.Exists(out) {
		t.Errorf("class directory %q left behind", out)
	}
}

// dArg is the value after -d in a logged call.
func dArg(call string) string {
	_, rest, ok := strings.Cut(call, "<-d> <")
	if !ok {
		return ""
	}
	v, _, _ := strings.Cut(rest, ">")
	return v
}

// --profiles picks the parts; a missing or sourceless selection, a home with no jar and no javac are exit 10
// before javac runs.
func TestCompileOnlyRefusals(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		setup func(f *fixture)
		code  int
		want  string
	}{
		{"profiles pick the part", []string{"--profiles", "ux"}, func(f *fixture) { f.write(f.root+"/Foo/Foo-ux/src/B.java", "") }, ExitOK,
			"1 source file(s) of ux against"},
		{"a missing profile dir", []string{"--profiles", "doc"}, nil, ExitEnv, "build.sh: profile dir missing: "},
		{"a profile with no Java", []string{"--profiles", "wb"}, nil, ExitEnv, "build.sh: --compile-only: no .java source under "},
		{"a home without jars", nil, func(f *fixture) { f.env["niagara_home"] = ""; _ = os.Remove(f.home + "/modules/baja.jar") }, ExitEnv,
			"whose modules/ holds jars"},
		{"no javac", nil, func(f *fixture) {
			_ = os.Remove(f.dir + "/j8/bin/javac")
			f.env["PATH"] = f.dir + "/nopath"
			t.Setenv("PATH", f.dir+"/nopath")
		}, ExitEnv,
			"no javac in "},
		{"a missing module root", nil, func(f *fixture) { f.root = f.dir + "/nowhere" }, ExitEnv, "build.sh: module root not found: "},
	}
	for _, c := range cases {
		f := newFixture(t)
		f.javac("")
		f.write(f.home+"/modules/baja.jar", "x")
		if c.setup != nil {
			c.setup(f)
		}
		code := f.run(append(append([]string{"--compile-only"}, c.args...), f.root, "Foo", f.home)...)
		f.wants(c.name, code, c.code, c.want)
		if c.code != ExitOK && f.call("javac") != "" {
			t.Errorf("%s: javac ran", c.name)
		}
	}
}

// --compile-only excludes --sign-with-user-profile (usage error, nothing runs).
func TestCompileOnlyExcludesUserProfile(t *testing.T) {
	f := newFixture(t)
	f.javac("")
	code := f.run("--compile-only", "--sign-with-user-profile", f.root, "Foo", f.home)
	f.wants("exclusive", code, ExitUsage, "--compile-only and --sign-with-user-profile cannot be combined")
	if f.calls() != "" {
		t.Errorf("ran %q", f.calls())
	}
}
