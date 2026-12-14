package readtools

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_restart_forensics (#1309): was the last stop clean, and how large is the loss window. Read-only:
// the sysInfo page (uptime), the SystemService clock, the stationManager spy page (the last
// successful save), the AuditHistory (its last record before the boot), on 4.15 the Startup and
// Shutdown events of SecurityHistory, and the last record before the boot of the busiest histories.
// No plan, no token, nothing journaled. 4.14.0.162 has no clean-stop marker, so there it never says clean.

const (
	rfLayout     = "2006-01-02T15:04:05.000Z07:00"
	rfSlack      = 30 * time.Second // the uncertainty of a boot time told from a clock and an uptime
	rfEventLimit = 20
	rfDefaultTop = 10

	verdictUnclean   = "unclean_stop_recorded"
	verdictClean     = "clean_stop_recorded"
	verdictProbable  = "probable_unclean_stop"
	verdictNoSign    = "no_evidence_of_unclean_stop"
	verdictUndecided = "not_determined"
)

const (
	rfLimitNote = "this version has no clean-stop marker (a search of the niagarad and nre decompiles of 4.14.0.162 for one gives " +
		"no hit), so the strongest statement is no_evidence_of_unclean_stop: a station that stopped cleanly and one that lost " +
		"power between two records look alike"
	rfNonCritical = "a history flagged Non-Critical, and the log history, were not recorded by the DataRecoveryService: such a " +
		"history can be empty or short after a cut even when nothing else shows a gap, and this tool cannot tell that from a clean stop"
)

// rfAt is a time with the offset the station wrote.
func rfAt(at time.Time) string { return at.Format(rfLayout) }

// RestartForensics is n4_restart_forensics.
func (t *Tools) RestartForensics(args *pyjson.Object) (*pyjson.Object, error) {
	timeout, top := intArg(args, "timeout_s", 60), intArg(args, "top", rfDefaultTop)
	start := t.Ctx.Clock()
	version := t.Ctx.Session.Version
	out := obj("station", t.Ctx.Session.StationName, "version", nilIfEmpty(version))
	uptime, secs, upKnown, err := t.runtimeUptime(timeout)
	if err != nil {
		return nil, err
	}
	out.Set("uptime", uptime)
	run := &haRun{t: t, scope: bql.StationSlot + "/", maxHistories: 500, timeout: timeout, notes: []any{}}
	now, why, err := run.stationTime()
	if err != nil {
		return nil, err
	}
	var boot time.Time
	switch {
	case !upKnown:
		setItem(out, "boot", nil, "the uptime is not known (the sysInfo page did not give its ticks)")
	case why != "":
		setItem(out, "boot", nil, why)
	default:
		boot = now.Add(-time.Duration(secs * float64(time.Second)))
		out.Set("boot", obj("time", rfAt(boot), "basis", "the station's systemTime minus the uptime from the sysInfo ticks"))
	}
	var zone *time.Location
	if !now.IsZero() {
		zone = now.Location()
	}
	save, err := t.rfLastSave(timeout, zone)
	if err != nil {
		return nil, err
	}
	out.Set("last_save", save.section)
	audit, err := t.rfLastAudit(boot, timeout)
	if err != nil {
		return nil, err
	}
	out.Set("last_audit_before_boot", audit.section)
	rfLossWindow(out, save, audit)
	events, err := t.rfEvents(version, timeout)
	if err != nil {
		return nil, err
	}
	out.Set("audit_events", events.section)
	var gaps *rfGaps
	if events.decision != verdictClean {
		if gaps, err = t.rfHistories(run, boot, top); err != nil {
			return nil, err
		}
		out.Set("histories", gaps.section)
	} else {
		out.Set("histories", obj("status", notChecked, "reason", "not read: a Shutdown event precedes the Startup"))
	}
	verdict, flag := rfVerdict(events, gaps)
	out.Set("verdict", verdict)
	out.Set("probable_unclean_stop", flag)
	evidence := append(append([]string{}, events.evidence...), rfGapEvidence(gaps)...)
	out.Set("evidence", strs(evidence))
	if events.decision == "" {
		out.Set("limit_note", rfLimitNote)
	}
	out.Set("non_critical_note", rfNonCritical)
	out.Set("elapsed_ms", int(math.RoundToEven((t.Ctx.Clock()-start)*1000)))
	t.recordRead("n4_restart_forensics", "", args, 0)
	return out, nil
}

// rfVerdict is the verdict and the probable_unclean_stop flag: the events decide on 4.15; else the
// history gaps (a gap makes it probable; no gap, with some history checked, is only no evidence).
func rfVerdict(ev *rfEvents, gaps *rfGaps) (string, any) {
	switch {
	case ev.decision == verdictClean:
		return verdictClean, false
	case ev.decision == verdictUnclean:
		return verdictUnclean, true
	case gaps != nil && len(gaps.found) > 0:
		return verdictProbable, true
	case gaps != nil && gaps.checked > 0:
		return verdictNoSign, false
	}
	return verdictUndecided, nil
}

// rfGapEvidence is one line per history with a gap, the longest gap first.
func rfGapEvidence(g *rfGaps) []string {
	if g == nil {
		return nil
	}
	sort.SliceStable(g.found, func(i, j int) bool { return g.found[i].gap > g.found[j].gap })
	var out []string
	for _, x := range g.found {
		out = append(out, fmt.Sprintf("history %s: last record before the boot %s, %s before it (interval %s)", x.id, rfAt(x.last),
			spanText(x.gap), spanText(x.interval)))
	}
	return out
}
