package mstpplan

import (
	"strings"
	"testing"
)

// Without --max-masters the plan, the check and the messages are what they were: this pins the table byte for byte (issue #1292).
func TestWithoutMaxMastersTheOutputIsUnchanged(t *testing.T) {
	code, out, errOut := run(t, "--first-mac", "11", "--count", "2", "--max-master", "60")
	want := "| Label | MAC | Switches ON | Device ID |\n|---|---|---|---|\n| Device 1 | 11 | 4, 2, 1 | 2011 |\n| Device 2 | 12 | 4, 3 | 2012 |\n"
	if code != ExitOK || out != want || errOut != "" {
		t.Errorf("exit %d out %q err %q, want the old table and nothing on stderr", code, out, errOut)
	}
	code, _, errOut = run(t, "--first-mac", "91", "--count", "1", "--max-master", "60")
	if code != ExitConflict || errOut != "mstp-plan: MAC 91 is above maxMaster 60 (raise maxMaster on the trunk or use a lower MAC)\n" {
		t.Errorf("exit %d err %q, want the old refusal", code, errOut)
	}
}

// Station at MAC 0 with Max Master 60, a field master at 62 with 127 and a device at 91: valid, covered by 62.
func TestDeviceAboveTheStationMaxMasterIsCoveredByAMasterBelowIt(t *testing.T) {
	code, out, errOut := run(t, "--first-mac", "91", "--count", "1", "--max-master", "60", "--max-masters", "62:127")
	if code != ExitOK || !strings.Contains(out, "| Label | MAC | Switches ON | Device ID | Max Master |") ||
		!strings.Contains(out, "| Device 1 | 91 | 7, 5, 4, 2, 1 | 2091 | covered by 62 |") {
		t.Errorf("exit %d out %q err %q", code, out, errOut)
	}
}

func TestDeviceWithNoMasterReachingItIsRefused(t *testing.T) {
	code, out, errOut := run(t, "--first-mac", "91", "--count", "1", "--max-master", "60", "--max-masters", "62:80")
	if code != ExitConflict || out != "" || !strings.Contains(errOut, "MAC 91 has no master with Max Master at or above 91") {
		t.Errorf("exit %d out %q err %q", code, out, errOut)
	}
	// a master above the device does not poll it, and the station at 0 with 60 does not reach it
	if code, _, errOut = run(t, "--first-mac", "70", "--count", "1", "--max-master", "60", "--max-masters", "100:127"); code != ExitConflict ||
		!strings.Contains(errOut, "MAC 70 has no master with Max Master at or above 70") {
		t.Errorf("exit %d err %q", code, errOut)
	}
}

func TestStationMacMovesTheStationInTheRing(t *testing.T) {
	code, out, _ := run(t, "--first-mac", "10", "--count", "1", "--max-master", "40", "--station-mac", "5", "--max-masters", "62:127")
	if code != ExitOK || !strings.Contains(out, "covered by 5") {
		t.Errorf("exit %d out %q", code, out)
	}
	if code, _, errOut := run(t, "--first-mac", "4", "--count", "1", "--max-master", "40", "--station-mac", "5", "--max-masters", "62:127"); code != ExitConflict ||
		!strings.Contains(errOut, "MAC 4 has no master with Max Master at or above 4") {
		t.Errorf("a device below every master is not covered: exit %d err %q", code, errOut)
	}
}

func TestHighestMasterFarAboveTheHighestMacWarns(t *testing.T) {
	code, out, errOut := run(t, "--first-mac", "58", "--count", "3", "--max-master", "127", "--max-masters", "62:127")
	if code != ExitOK || out == "" {
		t.Fatalf("a warning does not change the exit code: %d %q", code, errOut)
	}
	if want := "mstp-plan: warning: the highest-MAC master (MAC 62) has Max Master 127, 65 above the highest MAC 62 (--max-gap 10)"; !strings.Contains(errOut, want) {
		t.Errorf("stderr %q lacks %q", errOut, want)
	}
	if _, _, errOut = run(t, "--first-mac", "58", "--count", "3", "--max-masters", "62:127", "--max-gap", "65"); strings.Contains(errOut, "warning") {
		t.Errorf("--max-gap 65 accepts a gap of 65: %q", errOut)
	}
	if _, _, errOut = run(t, "--first-mac", "58", "--count", "3", "--max-masters", "62:70"); strings.Contains(errOut, "warning") {
		t.Errorf("a gap of 8 is under the default 10: %q", errOut)
	}
}

func TestOtherChecksStillApplyWithMaxMasters(t *testing.T) {
	if code, _, errOut := run(t, "--first-mac", "2", "--count", "1", "--max-masters", "62:127"); code != ExitConflict || !strings.Contains(errOut, "MAC 2 is reserved") {
		t.Errorf("exit %d err %q", code, errOut)
	}
	for _, bad := range []string{"62", "62:", ":127", "x:127", "62:200", "200:127", "62:127,"} {
		if code, _, errOut := run(t, "--first-mac", "10", "--count", "1", "--max-masters", bad); code != ExitUsage || !strings.Contains(errOut, "--max-masters") {
			t.Errorf("%q: exit %d err %q", bad, code, errOut)
		}
	}
}

func TestCsvAddsTheCoverageField(t *testing.T) {
	_, out, _ := run(t, "--first-mac", "91", "--count", "1", "--max-master", "60", "--max-masters", "62:127", "--format", "csv")
	if want := "label,mac,switches_on,device_id,max_master\nDevice 1,91,7 5 4 2 1,2091,covered by 62\n"; out != want {
		t.Errorf("csv %q, want %q", out, want)
	}
}
