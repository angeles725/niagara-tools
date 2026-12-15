package buildmodule

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

// A signal passed to gradle's own pid does not reach what gradle started (retro p1-build-deploy-safety Δ10): a
// single-use daemon it forked can install its jar after the restore. The fake gradle leaves a background job
// that copies the new jar 0.6 s later and then ends on the signal; the handler ends the job with it, so the
// jar stays the pre-build one. Gradle stays in the terminal's foreground process group, so Ctrl-C still reaches
// it the way it did.
func TestAGrandchildOfGradleIsStoppedBeforeTheRestore(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.jar(f.deployed("rt"), "1.0.0", "old")
	f.jar(f.built("rt"), "1.0.1", "new")
	before := f.read(f.deployed("rt"))
	code := -1
	exitProcess = func(c int) { code = c }
	t.Cleanup(func() { exitProcess = os.Exit })
	jobPid := filepath.Join(t.TempDir(), "job.pid")
	f.does("gradlew", "trap 'exit 1' INT TERM HUP\n"+
		`( sleep 0.6; cp "`+f.built("rt")+`" "`+f.deployed("rt")+`" ) >/dev/null 2>&1 &`+"\n"+
		`echo $! > "`+jobPid+`"`+"\n"+
		"sleep 0.1\nkill -TERM $PPID\nwait\n")
	f.build()
	if code != 143 {
		t.Errorf("exit %d, want 143\nstderr: %s", code, f.err)
	}
	// The job's moment, had it been left running, is the end of its own sleep: wait for the job itself to be gone
	// (stopped by the handler, or finished after its copy) instead of a fixed pause past 0.6 s (#1550).
	job, _ := strconv.Atoi(strings.TrimSpace(f.read(jobPid)))
	if job == 0 {
		t.Fatalf("the fake gradle recorded no background job pid in %s", jobPid)
	}
	testutil.Eventually(t, 10*time.Second, "gradle's background job to end", func() bool {
		_, _, state, ok := procStat(job)
		return !ok || state == 'Z'
	})
	if f.read(f.deployed("rt")) != before {
		t.Errorf("modules/Foo-rt.jar is the jar gradle's background job installed after the restore\nstderr: %s", f.err)
	}
}

// procComm is the command name of a process, "" when it is gone.
func procComm(pid int) string {
	b, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm")
	return strings.TrimSpace(string(b))
}

// descendants lists every live process below a pid, the children's children too, and survivors ends them.
func TestDescendantsFindsGrandchildrenAndKillStopsThem(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 30 & wait")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	// Wait until the shell's one child is the sleep itself: a child seen between its fork and its exec is still
	// named sh (the flake under load, #1550).
	var kin []procRef
	testutil.Eventually(t, 10*time.Second, "the shell's child to be the sleep", func() bool {
		kin = descendants(cmd.Process.Pid)
		return len(kin) == 1 && strings.Contains(procComm(kin[0].pid), "sleep")
	})
	if len(kin) != 1 {
		t.Fatalf("descendants of the shell: %v, want its one sleep", kin)
	}
	if !strings.Contains(procComm(kin[0].pid), "sleep") {
		t.Errorf("the descendant is %q, want sleep", procComm(kin[0].pid))
	}
	killAll(kin)
	testutil.Eventually(t, 10*time.Second, "the descendant to end after killAll", func() bool { return !alive(kin[0]) })
}

// A pid that now belongs to another process (another start time) is never killed.
func TestKillAllLeavesAReusedPidAlone(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	killAll([]procRef{{pid: cmd.Process.Pid, start: "1"}})
	// A sleep that is the behaviour under test (#1550): the process must stay alive, and an event that does not
	// happen cannot be waited for, so a short fixed window gives a wrongly sent SIGKILL time to land.
	time.Sleep(100 * time.Millisecond)
	if err := cmd.Process.Signal(syscall.Signal(0)); err != nil {
		t.Errorf("a process with another start time was killed: %v", err)
	}
}
