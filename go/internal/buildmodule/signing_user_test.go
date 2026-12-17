package buildmodule

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// TestSignWithUserProfile (retro client-e-dashboard-live-check Δ28): on a mirror, --sign-with-user-profile runs
// the same gradle tasks under the REAL home — no user.home isolation, no --no-daemon, no isolation directory in
// the mirror, no throwaway-key WARN — and the verify gate runs after gradle. The HOME is a fake one holding a
// dummy file: nothing of its content reaches the output.
func TestSignWithUserProfile(t *testing.T) {
	const dummy = "DUMMY-PROFILE-CONTENT-NOT-A-SECRET"
	t.Setenv("GRADLE_USER_HOME", "") // the commands inherit the process environment: the host's own is not the fixture's
	f := newFixture(t)
	f.signs()
	f.write(f.home+"/"+mirrorMarker, "")
	f.write(f.env["HOME"]+"/.dummy-profile-dir/profile.txt", dummy)
	code := f.run("--sign-with-user-profile", f.root, "Foo", f.home)
	f.wants("sign with user profile", code, ExitOK, "==> signing with your own profile: gradle runs under the real HOME")
	call := f.call("gradlew")
	for _, want := range []string{"<:Foo-rt:clean> <:Foo-rt:slotomatic> <:Foo-rt:jar>", "<-Pniagara_home=" + f.home + ">",
		"<-Porg.gradle.java.installations.paths=" + f.dir + "/j8>"} {
		if !strings.Contains(call, want) {
			t.Errorf("gradlew call %q lacks %q", call, want)
		}
	}
	if strings.Contains(call, "--no-daemon") || strings.Contains(call, "user.home") || strings.Contains(call, "maven.repo.local") {
		t.Errorf("gradlew call %q carries the mirror isolation", call)
	}
	if env := f.read(f.dir + "/env.log"); !strings.Contains(env, "gradlew cwd="+f.root+" JTO=[] GUH=[] TB=[unset]\n") {
		t.Errorf("gradlew environment:\n%s", env)
	}
	if fsutil.Exists(f.home + "/.mirror-user-home") {
		t.Error("the mirror user home was created")
	}
	if strings.Contains(f.out+f.err, "throwaway") || strings.Contains(f.out+f.err, "user.home isolated") || strings.Contains(f.out+f.err, dummy) {
		t.Errorf("output\n%s%s", f.out, f.err)
	}
	if f.call(gateScript) == "" || strings.Index(f.calls(), "gradlew") > strings.Index(f.calls(), gateScript) {
		t.Errorf("the gate did not run after gradle:\n%s", f.calls())
	}
}

// PRESERVE: without the flag a mirror build keeps isolating user.home and warning about the throwaway key,
// and says nothing of a user profile.
func TestMirrorBuildWithoutTheFlagIsUnchanged(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.write(f.home+"/"+mirrorMarker, "")
	code := f.run(f.root, "Foo", f.home)
	f.wants("plain mirror build", code, ExitOK, "user.home isolated to "+f.home+"/.mirror-user-home", "throwaway key of the mirror user home")
	if strings.Contains(f.out+f.err, "signing with your own profile") || !strings.Contains(f.call("gradlew"), "<--no-daemon>") {
		t.Errorf("output\n%s%s\ncall %s", f.out, f.err, f.call("gradlew"))
	}
}
