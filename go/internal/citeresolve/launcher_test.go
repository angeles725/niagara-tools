package citeresolve

import "testing"

// A `file:line` cite into a shell launcher (a script that execs a Go tool through go_tool_bin) resolves to a line
// that says nothing about the logic that moved to Go: STALE_LAUNCHER, naming the Go tool to cite instead (#1500).
func TestALineCiteIntoALauncherIsStale(t *testing.T) {
	t.Parallel()
	check(t, []struct {
		name, text string
		want       []want
	}{
		{"a backticked path with a line", "see `toolbelt/launcher.sh:6` there", []want{{StaleLauncher, "go/cmd/build-module"}}},
		{"an evidence tag with a line", "[ev: toolbelt/launcher.sh:2]", []want{{StaleLauncher, "launcher"}}},
		{"a line range", "see `toolbelt/launcher.sh:2-4` there", []want{{StaleLauncher, "line cite"}}},
		{"a launcher cited with no line still resolves", "see `toolbelt/launcher.sh` there", []want{{Resolved, ""}}},
		{"a script with its own logic keeps its line cite", "see `toolbelt/real.sh:4` there", []want{{Resolved, "echo hello"}}},
		{"a line past the end of a real script is still out of range", "see `toolbelt/real.sh:40` there", []want{{LineOutOfRange, "file has"}}},
	})
}

// On a history card a moved target is drift, not a finding: STALE_LAUNCHER becomes HISTORICAL_DRIFT like a line
// that moved; on live doctrine it is not a passing status, so --strict reports it.
func TestStaleLauncherIsDriftOnHistoryAndAFindingOnLiveDoctrine(t *testing.T) {
	t.Parallel()
	res := Result{Status: StaleLauncher, Detail: "x"}
	if got := scoped(res, History, "retros"); got.Status != HistoricalDrift {
		t.Errorf("history card: %s, want HISTORICAL_DRIFT", got.Status)
	}
	if got := scoped(res, Live, ""); got.Status != StaleLauncher || passing[got.Status] {
		t.Errorf("live card: %s passing=%v, want a finding", got.Status, passing[got.Status])
	}
}
