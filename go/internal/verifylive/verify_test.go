package verifylive

import (
	"strings"
	"testing"
)

func has(t *testing.T, name, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("%s lacks %q:\n%s", name, w, got)
		}
	}
}

// Rule: a healthy station is exit 0, every check is a PASS row, the receipt says ok, and no write reached the station.
func TestAHealthyStationIsExit0WithAnOkReceiptAndNoWrite(t *testing.T) {
	r := newRun(t)
	code, out, errs := r.verify()
	if code != ExitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q\nstdout:\n%s", code, errs, out)
	}
	has(t, "stdout", out, "  PASS connect\n", "  PASS module: MyModule-rt 1.2.0 is loaded\n",
		"  PASS types: 2 of 2 resolve\n",
		"  PASS components: /Services/MyService has its 2 slots and type MyModule:MyService\n",
		"  PASS log: no severe record for myModule in the last 30m\n", "verify-live: ok\n")
	if want := "live_verify: " + fixedNow + " Lab ok 5 checks passed"; r.receipt() != want {
		t.Errorf("receipt %q, want %q", r.receipt(), want)
	}
	if !r.onlyReads() {
		t.Errorf("a write reached the fake station: calls.log:\n%s", r.read(r.fake+"/calls.log"))
	}
}

// Rule: each failing check is exit 1, a FAIL row naming what is wrong, and a fail receipt; the others still run.
func TestEachFailureIsExit1WithItsRowAndAFailReceipt(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*run)
		row   string
		sum   string
	}{
		{"module not loaded", func(r *run) { r.put("modules", "other-rt\tTridium\t4.14.0.162\n") },
			"  FAIL module: MyModule-rt is not loaded", "fail module:"},
		{"another version loaded", func(r *run) { r.put("modules", "MyModule-rt\tAcme\t1.1.0\n") },
			"  FAIL module: MyModule-rt is loaded at 1.1.0, deployed 1.2.0 (the station loads module jars at boot",
			"fail module:"},
		{"a type missing", func(r *run) { r.put("types", "MyModule:MyService\n") },
			"  FAIL types: 1 of 2 resolve; missing: MyModule:MyPoint\n", "fail types:"},
		{"a component missing", func(r *run) { r.put("components", "") },
			"  FAIL components: /Services/MyService: component not found\n", "fail components:"},
		{"a slot missing", func(r *run) {
			r.put("components", "station:|slot:/Services/MyService\tMyModule:MyService\tenabled\n")
		}, "  FAIL components: /Services/MyService: slot status not found\n", "fail components:"},
		{"a component of another type", func(r *run) {
			r.put("components", "station:|slot:/Services/MyService\tother:Thing\tenabled,status\n")
		}, "  FAIL components: /Services/MyService: not of type MyModule:MyService\n", "fail components:"},
		{"a severe record", func(r *run) { r.put("log", "myModule\t2\t3\n") },
			"  FAIL log: 2 severe record(s) for myModule in the last 30m (logger myModule)\n", "fail log:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRun(t)
			tc.setup(r)
			code, out, errs := r.verify()
			if code != ExitFail || errs != "" {
				t.Fatalf("exit %d, stderr %q\nstdout:\n%s", code, errs, out)
			}
			has(t, "stdout", out, tc.row, "verify-live: fail\n")
			if !strings.HasPrefix(r.receipt(), "live_verify: "+fixedNow+" Lab "+tc.sum) {
				t.Errorf("receipt %q, want it to read %q", r.receipt(), "live_verify: "+fixedNow+" Lab "+tc.sum)
			}
			if !r.onlyReads() {
				t.Error("a write reached the fake station")
			}
		})
	}
}

// Rule: a log that is not readable is a SKIP row, not a failure (the issue says "where available").
func TestAnUnreadableLogIsSkippedNotFailed(t *testing.T) {
	for name, set := range map[string]string{"no service": "FAKE_NO_LOGSERVICE", "read error": "FAKE_LOG_FAIL"} {
		t.Run(name, func(t *testing.T) {
			r := newRun(t)
			t.Setenv(set, "1")
			code, out, errs := r.verify()
			if code != ExitOK || errs != "" {
				t.Fatalf("exit %d, stderr %q\nstdout:\n%s", code, errs, out)
			}
			has(t, "stdout", out, "  SKIP log: ")
			if want := "live_verify: " + fixedNow + " Lab ok 4 checks passed, 1 skipped"; r.receipt() != want {
				t.Errorf("receipt %q, want %q", r.receipt(), want)
			}
		})
	}
}
