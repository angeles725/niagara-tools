package timers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each file produces rows in all seven passes. A permissions failure happens
// inside the thread pass, after job-cancel but before jdk-thread for that file.
func TestMultiFilePassOrder(t *testing.T) {
	const src = `public class BProbe extends BSimpleJob {
  private boolean armed;
  private Clock.Ticket t;
  ExecutorService pool;
  public void run() { while (busy) work(); }
  public void changed() { armed = true; t = Clock.schedule(this, Clock.time(), tick, null); }
  public void atSteadyState() { t = Clock.schedule(this, delay, tick, null); }
  public void doTick() { armed = false; }
  public void cancelTimer() { t.cancel(); }
}
`
	const (
		ticket = "FAIL  timer-ticket  @:3  schedules a Clock ticket but has no stopped() override to cancel it\n"
		flag   = "FAIL  companion-flag  @:6  flag 'armed' set beside Clock.schedule* not cleared in stopped()/started()\n"
		job    = "WARN  job-cancel  @:5  BProbe run() loops with no isAlive() check -- cancel only interrupts the job thread; add if (!isAlive()) throw new JobCancelException(); (types/logic-authoring.md Job contract)\n"
		thread = "WARN  jdk-thread  @:4  BProbe uses a JDK thread/executor -- allowed (Tridium Lab 9); prefer Clock.schedule, an existing BWorker, a BSimpleJob or a named ExecutorUtil.newSingleThreadBackgroundExecutor; a shutdown/interrupt needs MANAGE_EXECUTION\n"
		sched  = "FAIL  changed-sched  @:6  Clock.schedule reachable from changed()/started() without isRunning()/atSteadyState() guard in scheduling body\n"
		steady = "WARN  atSteadyState-only-timer  @:7  timer armed only in atSteadyState() — add started() override with Sys.atSteadyState() guard or commissioning-time mounts will never arm the timer\n"
		orphan = "WARN  orphan-flag  @:9  cancelTimer() cancels t but never clears its companion flag armed (set true beside the schedule) -- the expiry handler that clears it will not run\n"
		wall   = `WARN  wall-clock-timer  @:6  Clock.schedule is armed to an absolute time and the class has no clockChanged override: wall-clock work belongs to a TriggerSchedule; if you keep this timer, override clockChanged to cancel and re-arm it (it is not called for a daylight-saving change or a step under 1 s, and a periodic absolute ticket is not recomputed from now) (or put "// timer-ok: <reason>" on the line above; types/logic.md § Fixed wall-clock actions)` + "\n"
	)
	for _, tt := range []struct {
		name   string
		denied bool
	}{
		{"all passes", false},
		{"unreadable permissions in middle file", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.denied && os.Geteuid() == 0 {
				t.Skip("running as root")
			}
			dir := writeTree(t, map[string]string{
				"a/BProbe.java": src, "b/BProbe.java": src, "c/BProbe.java": src,
				"module-permissions.xml":   "<permissions/>\n",
				"b/module-permissions.xml": "<permissions/>\n",
			})
			file := func(rows, subdir string) string {
				return strings.ReplaceAll(rows, "@", filepath.Join(dir, subdir, "BProbe.java"))
			}
			all := func(rows string) string { return file(rows, "a") + file(rows, "b") + file(rows, "c") }
			early := all(ticket) + all(flag)
			want := "exit 1\n" + early + all(job+thread) + all(sched) + all(steady) + all(orphan) + all(wall)
			wantErr := ""
			if tt.denied {
				p := filepath.Join(dir, "b/module-permissions.xml")
				if err := os.Chmod(p, 0); err != nil {
					t.Fatal(err)
				}
				want = "exit 3\n" + early + file(job+thread, "a") + file(job, "b")
				wantErr = "lint-timers: cannot read " + p + ": awk: fatal: cannot open file `" + p + "' for reading: Permission denied\n"
			}
			if got, stderr := runLint(t, dir); got != want || stderr != wantErr {
				t.Errorf("got\n%sstderr %q\nwant\n%sstderr %q", got, stderr, want, wantErr)
			}
		})
	}
}
