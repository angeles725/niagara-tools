package writeops

import "testing"

// #1180: the refusal of backup without a station home names the scripted route first
// (station-pull.sh, every file CRC-checked) and keeps Workbench for a station the platform
// daemon does not manage.
func TestBackupRefusalNamesStationPullThenWorkbench(t *testing.T) {
	r := newSRig(t, "")
	text, isErr, _ := r.call(t, "n4_save_station", obj("backup", true))
	want := "backup needs --station-home FakeStation=<station directory>: the backup zips that directory after the save; " +
		"without it, copy a station the platform daemon manages with build-n4-module-kit/toolbelt/station-pull.sh " +
		"--station FakeStation --dest <empty dir> (every file CRC-checked), or use Workbench's Backup Station " +
		"(platform or Fox) for a station the daemon does not manage"
	if !isErr || text != want || r.st.saves != 0 {
		t.Fatalf("%v (%d saves)\n got: %s\nwant: %s", isErr, r.st.saves, text, want)
	}
}
