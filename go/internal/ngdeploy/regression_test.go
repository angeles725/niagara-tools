package ngdeploy

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// old writes a file dated 2026-01-<day>.
func (f *fixture) old(path, content string, day int) {
	f.t.Helper()
	f.write(path, content)
	when := time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, when, when); err != nil {
		f.t.Fatal(err)
	}
}

// noLocks fails when a run left a lock in one of the directories.
func noLocks(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		if _, err := os.Lstat(dir + "/" + lockName); err == nil {
			t.Errorf("the lock of %s was left", dir)
		}
	}
}

// B1: a SIGHUP (the terminal is closed) puts the home back as a SIGTERM does, releases the locks and exits 129.
func TestASIGHUPDuringTheBuildRestoresTheHomeAndReleasesTheLock(t *testing.T) {
	if hupIgnored {
		t.Skip("the tests were started with SIGHUP ignored")
	}
	f := newFixture(t)
	modules := withHome(t, f, true)
	before := tree(t, modules)
	f.write(f.dir+"/do/gradlew", installing(f.dir+"/home", "exit 129", "rt", "ux"))
	signalAfterBuildEnded(t, f, syscall.SIGHUP)
	code := f.run("--no-backup")
	want := warnNoBackup + "[ng-deploy] ERROR build failed (gradlew exited non-zero)\n[ng-deploy] ERROR interrupted (SIGHUP) before the copy; nothing was copied to the station\n" + strings.ReplaceAll(homeRestored, "{modules}", modules)
	if code != 129 || f.err != want || f.exists(f.deployedJar("rt")) || tree(t, modules) != before {
		t.Errorf("exit %d, stderr:\n%s", code, f.err)
	}
	noLocks(t, modules, f.modules)
}

// B1: the same during the copy, which is undone.
func TestASIGHUPDuringTheCopyUndoesItAndExits129(t *testing.T) {
	if hupIgnored {
		t.Skip("the tests were started with SIGHUP ignored")
	}
	f := newFixture(t)
	upgrade(t, f)
	signalDuring(t, syscall.SIGHUP, "/demo-rt.jar")
	code := f.run("--no-backup")
	want := warnNoBackup + "[ng-deploy] ERROR copy interrupted (SIGHUP); " + copyUndone
	if code != 129 || f.err != want || strings.Contains(f.out, "copy ok") || f.exists(f.work+"/.last-deploy-sha") {
		t.Errorf("exit %d, stdout:\n%sstderr %q", code, f.out, f.err)
	}
	f.station("old-rt", "old-ux", 0o640)
	noLocks(t, f.modules)
}

// A run started with SIGHUP ignored (nohup) still ignores it.
func TestARunStartedUnderNohupIgnoresSIGHUP(t *testing.T) {
	const child = "NGDEPLOY_NOHUP_CHILD"
	if os.Getenv(child) == "" {
		cmd := exec.Command("bash", "-c", `trap '' HUP; exec "$0" "$@"`, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	f := newFixture(t)
	upgrade(t, f)
	f.write(f.dir+"/do/gradlew", "kill -HUP $PPID; /bin/sleep 0.2\nexit 0\n")
	f.want(f.run("--no-backup"), ExitOK, "copy ok")
	f.station("rtjar", "uxjar", 0o640)
}

// B3: an archive tar did not finish is removed, so the next rotation does not count it against the good ones.
func TestAFailedArchiveIsRemovedAndRotationKeepsTheGoodBackup(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	t.Setenv("KEEP_N", "2")
	dir := f.src + "/" + backupDir
	good := dir + "/demo-pre-20260101-000000.tar.gz"
	f.old(good, "good backup", 1)
	f.write(f.dir+"/do/tar", `printf partial > "$2"; echo "tar: boom" >&2; exit 2`)
	code := f.run("--no-deploy")
	left, _ := filepath.Glob(dir + "/*")
	if code != ExitBackup || !strings.Contains(f.err, "[ng-deploy] ERROR backup failed: "+dir+"/demo-pre-") || len(left) != 1 || f.read(good) != "good backup" {
		t.Errorf("exit %d, left %v, stderr:\n%s", code, left, f.err)
	}
	f.station("old-rt", "old-ux", 0o644)
	f.write(f.dir+"/do/tar", stubDo["tar"])
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup ok: "+dir+"/demo-pre-")
	if left, _ = filepath.Glob(dir + "/*"); len(left) != 2 || f.read(good) != "good backup" {
		t.Errorf("after the next backup: %v", left)
	}
}

// B3: one that cannot be removed is named, so the operator does not take it for a backup.
func TestAnUnfinishedArchiveThatCannotBeRemovedIsNamed(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	f.write(f.dir+"/do/tar", `mkdir -p "$2/inside"; exit 2`)
	code := f.run("--no-deploy")
	name := f.src + "/" + backupDir + "/demo-pre-"
	if code != ExitBackup || !strings.Contains(f.err, "[ng-deploy] WARN the unfinished archive "+name) || !strings.Contains(f.err, "could not be removed (Directory not empty); delete it") {
		t.Errorf("exit %d, stderr:\n%s", code, f.err)
	}
	f.station("old-rt", "old-ux", 0o644)
}

// B11: glob characters in the module path are literal: the purge takes this module's backups, not a sibling's.
func TestGlobCharactersInTheModulePathAreLiteralInThePurge(t *testing.T) {
	f := newFixture(t)
	gradlew := f.read(f.src + "/gradlew")
	f.src = f.dir + "/repo-[a]"
	stampRoot = f.src
	f.write(f.src+"/gradlew", gradlew)
	f.chmod(f.src+"/gradlew", 0o755)
	f.write(f.src+"/gradle.properties", "niagaraSigningAlias=acmesigner\n")
	f.write(f.builtJar("rt"), "rtjar")
	f.write(f.builtJar("ux"), "uxjar")
	f.set("GRADLEW_PATH", f.src+"/gradlew")
	f.deployed()
	t.Setenv("KEEP_N", "1")
	own, sibling := f.src+"/"+backupDir, f.dir+"/repo-a/"+backupDir
	for _, dir := range []string{own, sibling} {
		f.old(dir+"/demo-pre-20260101-000000.tar.gz", "one", 1)
		f.old(dir+"/demo-pre-20260102-000000.tar.gz", "two", 2)
	}
	before := tree(t, sibling)
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup ok: "+own+"/demo-pre-")
	if got := tree(t, sibling); got != before {
		t.Errorf("the sibling's backups changed:\n%s", got)
	}
	if f.exists(own+"/demo-pre-20260101-000000.tar.gz") || f.exists(own+"/demo-pre-20260102-000000.tar.gz") {
		t.Errorf("the module's own older backups were kept:\n%s", tree(t, own))
	}
}

// B11: the same for the sweep of old lock files in the station directory.
func TestGlobCharactersInTheStationPathAreLiteralInTheLockSweep(t *testing.T) {
	f := newFixture(t)
	f.modules = f.dir + "/st[a]/modules"
	f.mkdir(f.modules)
	f.set("STATION_MODULES_DIR", f.modules)
	own, sibling := f.modules+"/"+lockName+".1.tmp", f.dir+"/sta/modules/"+lockName+".1.tmp"
	f.old(own, "mine", 1)
	f.old(sibling, "theirs", 1)
	f.want(f.run("--no-backup"), ExitOK, "copy ok")
	if f.exists(own) || f.read(sibling) != "theirs" {
		t.Errorf("own temp kept %v, sibling temp %q, stderr:\n%s", f.exists(own), f.read(sibling), f.err)
	}
}
