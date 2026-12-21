package buildmodule

import (
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// installedJar is a jar of a real install that the fixture's mirror links as modules/Foo-rt.jar.
type installedJar struct {
	t     *testing.T
	path  string
	bytes string
	info  os.FileInfo
}

func (f *fixture) installedJar(payload string) installedJar {
	f.t.Helper()
	real := installedJar{t: f.t, path: f.dir + "/install/modules/Foo-rt.jar"}
	f.write(f.home+"/"+mirrorMarker, "")
	f.jar(real.path, "1.0.0", payload)
	past := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(real.path, past, past); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Symlink(real.path, f.deployed("rt")); err != nil {
		f.t.Fatal(err)
	}
	info, err := os.Stat(real.path)
	if err != nil {
		f.t.Fatal(err)
	}
	real.bytes, real.info = f.read(real.path), info
	return real
}

// untouched fails the test unless the real install's jar has the same bytes, inode and mtime.
func (j installedJar) untouched(name string) {
	j.t.Helper()
	now, err := os.Stat(j.path)
	if err != nil {
		j.t.Errorf("%s: the real install's jar is gone: %v", name, err)
		return
	}
	data, _ := os.ReadFile(j.path)
	if string(data) != j.bytes {
		j.t.Errorf("%s: the real install's jar holds %d bytes that are not its %d", name, len(data), len(j.bytes))
	}
	if !os.SameFile(now, j.info) || !now.ModTime().Equal(j.info.ModTime()) {
		j.t.Errorf("%s: the real install's jar changed inode or mtime (%s -> %s)", name, j.info.ModTime(), now.ModTime())
	}
}

// linked fails the test unless the mirror's entry is the symlink to the real install's jar.
func (j installedJar) linked(name, entry string) {
	j.t.Helper()
	if target, err := os.Readlink(entry); err != nil || target != j.path {
		j.t.Errorf("%s: %s is not the symlink to %s (target %q, %v)", name, entry, j.path, target, err)
	}
}

// installs is a gradlew body that replaces the mirror entry with the built jar, as a plugin that does not
// write through a link does.
func installs(f *fixture) string {
	return `rm -f "` + f.deployed("rt") + `"; cp "` + f.built("rt") + `" "` + f.deployed("rt") + `"`
}

// TestOneBuildAtATimeOwnsAMirror pins B4: while a build owns a mirror's modules/, a second build and a
// --restore-mirror on it are refused naming the owner and change nothing; another mirror is not affected, and
// what a finished build leaves behind blocks nobody.
func TestOneBuildAtATimeOwnsAMirror(t *testing.T) {
	a, b, other := newFixture(t), newFixture(t), newFixture(t)
	install := a.installedJar("old payload")
	b.home = a.home
	other.write(other.home+"/"+mirrorMarker, "")
	for i, f := range []*fixture{a, b, other} {
		f.signs()
		f.jar(f.built("rt"), fmt.Sprintf("1.0.%d", i+1), fmt.Sprintf("payload %d", i))
		f.does("gradlew", installs(f))
	}
	a.does("gradlew", installs(a)+"\n"+`touch "`+a.dir+`/started"; for _ in $(seq 500); do [ -f "`+a.dir+`/release" ] && break; sleep 0.02; done`)
	a.does(gateScript, "exit 1")
	a.write(a.dir+"/kept.jar", "kept")
	kept := a.home + "/.mirror-replaced/Foo-rt.jar." + sha12(t, a.dir+"/kept.jar")
	a.write(kept, "kept")

	done := make(chan int, 1)
	go func() { done <- a.run(a.root, "Foo", a.home) }()
	for deadline := time.Now().Add(20 * time.Second); !exists(a.dir + "/started"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the first build never reached gradle")
		}
	}

	refusal := fmt.Sprintf("build.sh: the mirror %s is in use by another build (pid %d, Foo from %s, since ", a.home, os.Getpid(), a.root)
	b.wants("second build", b.run(b.root, "Foo", b.home), ExitEnv, refusal)
	if b.call("gradlew") != "" {
		t.Errorf("the second build ran gradle")
	}
	b.wants("restore during a build", b.run("--restore-mirror", kept), ExitEnv, refusal)
	if a.read(a.deployed("rt")) != a.read(a.built("rt")) {
		t.Errorf("a refused run changed modules/ under the first build")
	}
	install.untouched("refused runs")
	other.wants("another mirror", other.run(other.root, "Foo", other.home), ExitOK)

	a.write(a.dir+"/release", "")
	a.wants("first build", <-done, ExitGate)
	install.untouched("first build")
	install.linked("first build", a.deployed("rt"))

	b.wants("build after the owner ended", b.run(b.root, "Foo", b.home), ExitOK)
	install.untouched("build after")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// bigPayload is incompressible, so that a jar holding it is larger than fileLimit.
func bigPayload(t *testing.T) string {
	data := make([]byte, 2*fileLimit)
	if _, err := rand.Read(data); err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// fileLimit is the file size past which a write of this process fails midway while limited.
const fileLimit = 1 << 20

// restoreFileLimit puts the process file size limit back when the test ends.
func restoreFileLimit(t *testing.T) syscall.Rlimit {
	var was syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &was); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Setrlimit(syscall.RLIMIT_FSIZE, &was) })
	return was
}

// TestARestoreNeverWritesThroughAMirrorLink pins B5 for a build's restore: whatever gradle left at the mirror
// entry, the real install's jar is never opened for writing.
func TestARestoreNeverWritesThroughAMirrorLink(t *testing.T) {
	restored := func(f *fixture) string {
		return "  Restored the previously-deployed Foo-rt.jar into " + f.home + "/modules.\n"
	}
	t.Run("link left alone, writes fail midway", func(t *testing.T) {
		if _, err := exec.LookPath("prlimit"); err != nil {
			t.Skip("no prlimit")
		}
		f := newFixture(t)
		f.signs()
		install := f.installedJar(bigPayload(t))
		f.jar(f.built("rt"), "1.0.1", "new")
		restoreFileLimit(t)
		f.does("gradlew", fmt.Sprintf(`prlimit --pid $PPID --fsize=%d:`, fileLimit))
		f.does(gateScript, "exit 1")
		f.wants("gate FAIL", f.run(f.root, "Foo", f.home), ExitGate, restored(f))
		install.untouched("gate FAIL")
		install.linked("gate FAIL", f.deployed("rt"))
	})
	t.Run("link replaced by the new jar", func(t *testing.T) {
		f := newFixture(t)
		f.signs()
		install := f.installedJar("old")
		f.jar(f.built("rt"), "1.0.1", "new")
		f.does("gradlew", installs(f))
		f.does(gateScript, "exit 1")
		f.wants("gate FAIL", f.run(f.root, "Foo", f.home), ExitGate, restored(f))
		install.untouched("gate FAIL")
		install.linked("gate FAIL", f.deployed("rt"))
		if left, _ := os.ReadDir(f.home + "/modules"); len(left) != 1 {
			t.Errorf("modules/ holds %v", left)
		}
	})
	t.Run("gradle wrote through the link", func(t *testing.T) {
		f := newFixture(t)
		f.signs()
		install := f.installedJar("old")
		f.jar(f.built("rt"), "1.0.1", "new")
		f.does("gradlew", `cp "`+f.built("rt")+`" "`+f.deployed("rt")+`"`)
		f.does(gateScript, "exit 1")
		f.wants("gate FAIL", f.run(f.root, "Foo", f.home), ExitGate, "  FAILED TO RESTORE the previously-deployed Foo-rt.jar (",
			"the file it links to was changed during the build", "restore it manually before retrying.\n")
		if f.read(install.path) != f.read(f.built("rt")) {
			t.Errorf("the restore wrote into the real install")
		}
		install.linked("gate FAIL", f.deployed("rt"))
	})
}

// TestRestoreMirrorNeverWritesThroughAMirrorLink pins B5 for --restore-mirror: a write that fails leaves the
// real install and the link as they were, and one that succeeds replaces the link, not what it points at.
func TestRestoreMirrorNeverWritesThroughAMirrorLink(t *testing.T) {
	f := newFixture(t)
	install := f.installedJar(bigPayload(t))
	f.jar(f.dir+"/kept.jar", "0.9.0", bigPayload(t))
	kept := f.home + "/.mirror-replaced/Foo-rt.jar." + sha12(t, f.dir+"/kept.jar")
	f.write(kept, f.read(f.dir+"/kept.jar"))

	was := restoreFileLimit(t)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: fileLimit, Max: was.Max}); err != nil {
		t.Fatal(err)
	}
	code := f.run("--restore-mirror", kept)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &was); err != nil {
		t.Fatal(err)
	}
	f.wants("write fails midway", code, ExitFault, "build.sh: --restore-mirror: could not write "+f.deployed("rt")+" (", "File too large")
	install.untouched("write fails midway")
	install.linked("write fails midway", f.deployed("rt"))
	if left, _ := os.ReadDir(f.home + "/modules"); len(left) != 1 {
		t.Errorf("a failed restore left %v in modules/", left)
	}

	f.wants("restore", f.run("--restore-mirror", kept), ExitOK, "==> mirror: restored "+f.deployed("rt"))
	install.untouched("restore")
	if info, err := os.Lstat(f.deployed("rt")); err != nil || !info.Mode().IsRegular() {
		t.Errorf("modules/Foo-rt.jar is not a regular file after the restore: %v", err)
	}
	if f.read(f.deployed("rt")) != f.read(kept) {
		t.Errorf("modules/Foo-rt.jar does not hold the kept jar")
	}
}
