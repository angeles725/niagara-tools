package stubcompile

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBaselineAllowsKnownFailuresAndRejectsNewOnes(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("c.invented();"))
	_, out, _ := r.run(nil)
	key := strings.Fields(strings.TrimPrefix(out[strings.Index(out, "FAIL snippet:"):], "FAIL "))[0]
	r.source("stub-compile-baseline.txt", key+" | cannot find symbol (variable c)\n")
	if code, out, _ := r.run(nil); code != ExitOK || !strings.Contains(out, "1 baselined") {
		t.Errorf("a baselined failure: exit = %d\n%s", code, out)
	}
	r.guide("b.md", fence("BComponent.nothing();"))
	if code, out, _ := r.run(nil); code != ExitFailed || !strings.Contains(out, "FAIL snippet:"+kit+"/types/b.md") {
		t.Errorf("a new failure beyond the baseline: exit = %d\n%s", code, out)
	}
}

func TestStaleBaselineEntryIsReportedNotFailed(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c;"))
	r.source("stub-compile-baseline.txt", "snippet:"+kit+"/types/gone.md:deadbeef | cannot find symbol\n")
	code, out, _ := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "STALE snippet:"+kit+"/types/gone.md:deadbeef") {
		t.Errorf("exit = %d\n%s", code, out)
	}
}

func TestUpdateBaselineRecordsEachFailureWithItsReason(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.guide("a.md", fence("BComponent c = new BComponent();\nc.postAsync();"))
	if code, out, errOut := r.run(nil, "--update-baseline"); code != ExitOK {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
	b := read(t, filepath.Join(r.root, kit, "stub-compile-baseline.txt"))
	wantReason := " | cannot find symbol (method postAsync())"
	if !strings.Contains(b, "snippet:"+kit+"/types/a.md:") || !strings.Contains(b, wantReason) {
		t.Errorf("baseline = %q", b)
	}
	if code, out, _ := r.run(nil); code != ExitOK || !strings.Contains(out, "1 baselined") {
		t.Errorf("rerun: exit = %d\n%s", code, out)
	}
}

func TestANewErrorInABaselinedUnitFailsTheGate(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.source("templates/t/src/A.java", "import javax.baja.sys.BComponent;\n"+
		"public class A { Object f(BComponent c) { return c.getOld(); } }\n")
	if code, out, errOut := r.run(nil, "--update-baseline"); code != ExitOK {
		t.Fatalf("exit = %d\n%s%s", code, out, errOut)
	}
	code, out, _ := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "files: 0 compile in 1 groups (1 failed: 1 baselined") {
		t.Fatalf("the baselined file must pass: exit = %d\n%s", code, out)
	}
	r.source("templates/t/src/A.java", "import javax.baja.sys.BComponent;\n"+
		"public class A { Object f(BComponent c) { return c.getOld() + c.getInvented(); } }\n")
	code, out, _ = r.run(nil)
	want := "new error in a baselined unit: cannot find symbol (method getInvented())"
	if code != ExitFailed || !strings.Contains(out, want) || strings.Contains(out, "getOld") {
		t.Errorf("exit = %d, want the new error named and the known one not repeated\n%s", code, out)
	}
}
