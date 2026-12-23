package buildmodule

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestProfileSelection: which profiles gradle builds.
func TestProfileSelection(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(f *fixture)
		flags    []string
		profiles string // the profiles gradle builds, space separated; "" when the chain stops with exit 10
		output   string
	}{
		{"sources decide; a scaffold is skipped", nil, nil, "rt ux", "==> skipping Foo-wb: scaffold without sources (pass --profiles to force)\n"},
		{"--profiles replaces detection, in its order", nil, []string{"--profiles", "wb,rt"}, "wb rt", ""},
		{"a trailing comma adds no profile", nil, []string{"--profiles", "rt,"}, "rt", ""},
		{"a profile dir that does not exist", nil, []string{"--profiles", "rt,se"}, "", "build.sh: profile dir missing: "},
		{"build.gradle counts as a gradle file", func(f *fixture) {
			os.Remove(f.root + "/Foo/Foo-rt/Foo-rt.gradle.kts")
			f.write(f.root+"/Foo/Foo-rt/build.gradle", "")
		}, nil, "rt ux", ""},
		{"sources without a gradle file are a scaffold", func(f *fixture) { os.Remove(f.root + "/Foo/Foo-rt/Foo-rt.gradle.kts") }, nil, "ux", "==> skipping Foo-rt: scaffold"},
		{"an html file is a source", func(f *fixture) { f.write(f.root+"/Foo/Foo-wb/src/rc/v.html", "") }, nil, "rt ux wb", ""},
		// Δ1 (retro wymx-planta3-module): the help part of a --with-doc scaffold gets its jar.
		{"a -doc part with help pages is built, last", func(f *fixture) {
			f.write(f.root+"/Foo/Foo-doc/Foo-doc.gradle.kts", "")
			f.write(f.root+"/Foo/Foo-doc/src/doc/index.html", "")
		}, nil, "rt ux doc", ""},
		{"a -doc part with no help pages is a scaffold", func(f *fixture) {
			f.write(f.root+"/Foo/Foo-doc/Foo-doc.gradle.kts", "")
		}, nil, "rt ux", "==> skipping Foo-doc: scaffold without sources (pass --profiles to force)\n"},
		{"no profile has sources", func(f *fixture) {
			os.RemoveAll(f.root + "/Foo/Foo-rt/src/com")
			os.RemoveAll(f.root + "/Foo/Foo-ux/src/rc")
		}, nil, "", "build.sh: no buildable profile under "},
		{"an empty --profiles auto-detects", nil, []string{"--profiles", ""}, "rt ux", "==> skipping Foo-wb: scaffold"},
		{"a --profiles with an empty first line names none", nil, []string{"--profiles", "\nrt"}, "", "build.sh: no buildable profile under "},
		{"unrelated siblings change nothing", (*fixture).siblings, nil, "rt ux", "==> skipping Foo-wb: scaffold"},
		{"a part --profiles names outside rt/ux/wb/doc is built", (*fixture).siblings, []string{"--profiles", "se"}, "se", ""},
	}
	for _, c := range cases {
		f := newFixture(t)
		if c.setup != nil {
			c.setup(f)
		}
		code := f.build(c.flags...)
		var built []string
		for _, arg := range strings.Split(f.call("gradlew"), " ") {
			if p, ok := strings.CutSuffix(arg, ":jar>"); ok {
				built = append(built, strings.TrimPrefix(p, "<:Foo-"))
			}
		}
		wantCode := ExitOK
		if c.profiles == "" {
			wantCode = ExitEnv
		}
		f.wants(c.name, code, wantCode, c.output)
		if got := strings.Join(built, " "); got != c.profiles {
			t.Errorf("%s: gradle built %q, want %q", c.name, got, c.profiles)
		}
	}
}

// TestRejectedProfilesLeaveTheTreeUnchanged: a selection that ends the chain prints one row, runs no gradle and
// writes nothing to the module, the home or the temporary directory (prior jars included).
func TestRejectedProfilesLeaveTheTreeUnchanged(t *testing.T) {
	for _, c := range []struct{ name, profiles, stderr string }{
		{"the first missing part is named", "rt,se,xx", "build.sh: profile dir missing: %s/Foo/Foo-se\n"},
		{"an empty list names none", "\n", "build.sh: no buildable profile under %s/Foo/Foo-{rt,ux,wb,doc}\n"},
	} {
		f := newFixture(t)
		f.signs()
		f.jar(f.built("rt"), "1.0.0", "prior")
		f.jar(f.deployed("rt"), "1.0.0", "deployed")
		before := f.treeDigest(f.root) + f.treeDigest(f.home) + f.treeDigest(f.dir+"/tmp")
		code := f.build("--profiles", c.profiles)
		if want := fmt.Sprintf(c.stderr, f.root); code != ExitEnv || f.err != want {
			t.Errorf("%s: exit %d, stderr %q; want %d, %q", c.name, code, f.err, ExitEnv, want)
		}
		if strings.Contains(f.out, "skipping") || f.call("gradlew") != "" || f.call(gateScript) != "" || f.call(reportScript) != "" {
			t.Errorf("%s: the chain went on:\nstdout: %s\ncalls: %s", c.name, f.out, f.calls())
		}
		if after := f.treeDigest(f.root) + f.treeDigest(f.home) + f.treeDigest(f.dir+"/tmp"); after != before {
			t.Errorf("%s: the run changed the module, the home or the temporary directory", c.name)
		}
	}
}

// TestDocPartTasks (retro wymx-planta3-module Δ1): a -doc part registers no type, so gradle gets its clean and jar
// tasks and no slotomatic; the code parts keep clean, slotomatic and jar.
func TestDocPartTasks(t *testing.T) {
	f := newFixture(t)
	f.write(f.root+"/Foo/Foo-doc/Foo-doc.gradle.kts", "")
	f.write(f.root+"/Foo/Foo-doc/src/doc/index.html", "")
	f.wants("build", f.build(), ExitOK, "==> build (Java 8 + slotomatic): :Foo-rt:clean :Foo-rt:slotomatic :Foo-rt:jar :Foo-ux:clean :Foo-ux:slotomatic :Foo-ux:jar :Foo-doc:clean :Foo-doc:jar\n")
	if got := f.call("gradlew"); strings.Contains(got, ":Foo-doc:slotomatic") {
		t.Errorf("gradle was asked for slotomatic on the doc part: %s", got)
	}
}

// A part that cannot be read stops the build naming it: it is not skipped as a scaffold nor called missing
// (issue 1822, case 15).
func TestAPartThatCannotBeReadStopsTheBuild(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	for _, c := range []struct{ rel, named, profiles string }{
		{"/Foo", "/Foo/Foo-rt", ""},
		{"/Foo", "/Foo/Foo-rt", "rt,ux"},
		{"/Foo/Foo-ux", "/Foo/Foo-ux", ""},
		{"/Foo/Foo-ux/src/rc", "/Foo/Foo-ux/src/rc", ""},
	} {
		f := newFixture(t)
		if err := os.Chmod(f.root+c.rel, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(f.root+c.rel, 0o755) })
		var flags []string
		if c.profiles != "" {
			flags = []string{"--profiles", c.profiles}
		}
		f.wants(c.rel+" "+c.profiles, f.build(flags...), ExitEnv, "build.sh: profile dir cannot be read: "+f.root+c.named+"\n")
		if out := f.out + f.err; strings.Contains(out, "scaffold") || strings.Contains(out, "missing") || f.call("gradlew") != "" {
			t.Errorf("%s %q: output %q, gradle %q", c.rel, c.profiles, out, f.call("gradlew"))
		}
		if err := os.Chmod(f.root+c.rel, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}
