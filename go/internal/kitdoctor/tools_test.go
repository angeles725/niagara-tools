package kitdoctor

import (
	"strings"
	"testing"
)

func joined(a []string) string { return strings.Join(a, " ") }

func rowOf(t *testing.T, rows []Row, id string) Row {
	t.Helper()
	for _, r := range rows {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no row %q in %v", id, rows)
	return Row{}
}

func TestJavaUsesOnlyTheJdk8RowOfPreflight(t *testing.T) {
	f := &fake{res: allGood()}
	h := hostWith(f)
	h.JvmDir = "/opt/jvms"
	r := checkJava(h)
	if r.Status != Pass || !has(r.Detail, "JDK 8 found: /usr/lib/jvm/jdk8") {
		t.Errorf("row = %+v, want PASS naming the JDK", r)
	}
	c, ok := f.callOf("preflight.sh")
	if !ok || !has(joined(c.argv), "/kit/build-n4-module-kit/toolbelt/preflight.sh", "--jvm-dir /opt/jvms") {
		t.Errorf("preflight call = %v", c.argv)
	}
}

func TestJavaFailsWithTheFixWhenNoJdk8(t *testing.T) {
	f := &fake{res: map[string]Result{"preflight.sh": {Exit: 1, Out: "FAIL  jdk8  JDK 8 not found under /usr/lib/jvm\n"}}}
	r := checkJava(hostWith(f))
	if r.Status != Fail || !has(r.Detail, "JDK 8 not found") || !has(r.Fix, "JAVA_HOME", "--jvm-dir") {
		t.Errorf("row = %+v", r)
	}
}

func TestJavaFailsWhenPreflightCannotRun(t *testing.T) {
	f := &fake{res: map[string]Result{"preflight.sh": {Exit: 3, Out: "preflight: no Go toolchain\n"}}}
	r := checkJava(hostWith(f))
	if r.Status != Fail || !has(r.Detail, "could not run", "exit 3") {
		t.Errorf("row = %+v", r)
	}
}

func TestDiskMapsHostBudgetExitAndRows(t *testing.T) {
	warn := "PASS disk:/ ok\nWARN gocache 26.5GB/20.0GB (/c) hint: scripts/gocache-trim.sh\n"
	cases := []struct {
		name string
		res  Result
		want Status
		sub  string
	}{
		{"pass", Result{Out: "PASS threads 1/2\n"}, Pass, "1 host-budget rows PASS"},
		{"warn", Result{Out: warn}, Warn, "gocache 26.5GB/20.0GB"},
		{"fail", Result{Exit: 1, Out: "FAIL disk:/ 99% used\n"}, Fail, "disk:/ 99% used"},
		{"timeout", Result{Exit: -1, Err: errTimeout}, Fail, "timed out"},
	}
	for _, c := range cases {
		f := &fake{res: map[string]Result{"host-budget.sh": c.res}}
		r := checkDisk(hostWith(f))
		if r.Status != c.want || !has(r.Detail, c.sub) {
			t.Errorf("%s: row = %+v, want %s naming %q", c.name, r, c.want, c.sub)
		}
		if c.want != Pass && !has(r.Fix, "gocache-trim.sh") {
			t.Errorf("%s: fix = %q, want the trim script", c.name, r.Fix)
		}
	}
}

func TestHooksMapInstallHooksCheck(t *testing.T) {
	cases := []struct {
		res  Result
		want Status
	}{
		{Result{}, Pass},
		{Result{Exit: 1, Out: "core.hooksPath unset: run scripts/install-hooks.sh\nsecond\n"}, Fail},
		{Result{Exit: 2, Out: "not a git repository\n"}, Warn},
	}
	for _, c := range cases {
		f := &fake{res: map[string]Result{"install-hooks.sh": c.res}}
		r := checkHooks(hostWith(f))
		if r.Status != c.want {
			t.Errorf("exit %d: row = %+v, want %s", c.res.Exit, r, c.want)
		}
		if c.want == Fail && !has(r.Detail, "core.hooksPath unset") || c.want != Pass && !has(r.Fix, "install-hooks.sh") {
			t.Errorf("exit %d: row = %+v", c.res.Exit, r)
		}
	}
	f := &fake{}
	checkHooks(hostWith(f))
	if c, ok := f.callOf("install-hooks.sh"); !ok || !has(joined(c.argv), "/kit/scripts/install-hooks.sh --check") {
		t.Errorf("hooks call = %v", c.argv)
	}
}

func TestSkillsMapSkillDrift(t *testing.T) {
	two := "PASS  skill-drift  a[claude]  ok\nPASS  skill-drift  a[pi]  ok\nSKIP  skill-drift  a[x]  absent\n"
	cases := []struct {
		res  Result
		want Status
		sub  string
	}{
		{Result{Out: two}, Pass, "2 installed copies match"},
		{Result{Exit: 1, Out: "FAIL  skill-drift  a[claude]  not installed\n"}, Fail, "not installed"},
		{Result{Out: "SKIP  skill-drift  a[claude]  absent\n"}, Warn, "no installed skill"},
	}
	for _, c := range cases {
		f := &fake{res: map[string]Result{"check-skill-drift.sh": c.res}}
		r := checkSkills(hostWith(f))
		if r.Status != c.want || !has(r.Detail, c.sub) {
			t.Errorf("row = %+v, want %s naming %q", r, c.want, c.sub)
		}
		if c.want != Pass && !has(r.Fix, "install-skill.sh --force") {
			t.Errorf("fix = %q", r.Fix)
		}
	}
	f := &fake{}
	checkSkills(hostWith(f))
	if c, ok := f.callOf("check-skill-drift.sh"); !ok || !has(joined(c.argv), "/kit/scripts/check-skill-drift.sh --all") {
		t.Errorf("skills call = %v", c.argv)
	}
}
