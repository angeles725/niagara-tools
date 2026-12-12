package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// The two spy pages n4_station_health engine=true reads, in the layout of their 4.14.0.162 source
// (EngineManager.SummaryPage and HogsPage, block 1474). UNVERIFIED: they are not captures. The
// summary page was not read on a station; the hogs address (child page "hogs") was fetched on
// 4.14.0.162 per the README, but its table is the source's layout. The names are neutral.
const (
	engSummaryPath = "sysManagers/engineManager"
	engHogsPath    = "sysManagers/engineManager/hogs"
)

func engProp(name, value string) string {
	return "<tr class='spy-prop'><td class='spy-prop-name'>" + name + "</td><td class='spy-prop-value'>" + value + "</td></tr>\n"
}

func engTitle(title string) string {
	return "<tr><th class='spy-prop-title' nowrap='true' colspan='2'>" + title + "</th></tr>\n"
}

func engLink(href, label, value string) string {
	return "<tr class='spy-prop'><td class='spy-prop-name'><a href='" + href + "'>" + label + "</a></td><td class='spy-prop-value'>" +
		value + "</td></tr>\n"
}

// engQueue is the summary rows of one timer queue; size is the text of its Queue row.
func engQueue(title, href, size string) string {
	return engTitle(title) + engProp("scanCount", "812") + engProp("totalTicksInsideScan", "40ms [40ms]") +
		engLink("/ord?spy:/sysManagers/engineManager/"+href, "Queue", size) + engProp("nextScan", "next cycle") +
		engProp("scanBounds", "0ms - 100ms")
}

// engSummary is the summary page; drop names rows (by their name cell) to leave out.
func engSummary(drop ...string) []byte {
	page := "<html><body><table class='spy-nav'><tr><td><a href='/ord?spy:/'>Index</a></td></tr></table><table class='spy-props'>\n" +
		engProp("atSteadyState", "true") + engProp("suspended", "false") + engProp("scanCount", "123456") +
		engProp("runtime", "3600000ms [1 hour]") + engProp("totalTicksInsideScan", "6480ms [6s 480ms]") +
		engProp("averageTime/scan", "0.0525ms") + engProp("averageTimeLast10Scan", "0.1ms") +
		engTitle("Peak Scan Stats (time in scan)") +
		engProp("engine.scan.peak[0]", "42ms [42ms] @ 15-Nov-26 3:04:05.678 PM CST") +
		engProp("engine.scan.peak[1]", "30ms [30ms] @ 15-Nov-26 2:00:00.000 PM CST") +
		engProp("engine.scan.peak[2]", "-1ms [-1ms] @ null") +
		engTitle("Peak Interscan Stats (time in between scans)") +
		engProp("engine.scan.peakInterscan[0]", "95ms [95ms] @ 15-Nov-26 3:10:00.000 PM CST") +
		engProp("engine.scan.peakInterscan[1]", "-1ms [-1ms] @ null") +
		engTitle("Actions") + engProp("currentComponent", "null") + engProp("currentAction", "null") +
		engLink("/ord?spy:/sysManagers/engineManager/asyncQueue", "Async ActionQueue", "0 (Peak 8)") +
		engLink("/ord?spy:/sysManagers/engineManager/hogs", "Engine Hogs", "") +
		engLink("/ord?spy:/sysManagers/engineManager/resetHogs$3ftoken$3dabc123", "Reset Engine Hogs", "") +
		engLink("/ord?spy:/sysManagers/engineManager/resetPeakScanTime$3ftoken$3dabc123", "Reset Peak Scan Time", "") +
		engQueue("Short Timers (100ms or less)", "shortTimers", "0 (Peak 0)") +
		engQueue("Medium Timers (100ms to 1000ms)", "mediumTimers", "3 (Peak 3)") +
		engQueue("Long Timers (1000ms or greater)", "longTimers", "26 (Peak 27)") + "</table></body></html>"
	for _, name := range drop {
		var kept []string
		for _, line := range strings.Split(page, "\n") {
			if !strings.Contains(line, ">"+name+"<") {
				kept = append(kept, line)
			}
		}
		page = strings.Join(kept, "\n")
	}
	return []byte(page)
}

// engHogsPage is the hogs page with the given rows (rank, path, type, total ms, count, average us).
func engHogsPage(rows ...[6]string) []byte {
	page := "<html><body><table><tr><th colspan='4'>Engine Hogs</th></tr><tr><th>Rank</th><th>Component</th><th>Type</th>" +
		"<th>Total Time</th><th>Total Count</th><th>Avg time</th></tr>\n"
	for _, r := range rows {
		page += "<tr><td>" + r[0] + "</td><td>" + r[1] + "</td><td>" + r[2] + "</td><td>" + r[3] + "ms [" + r[3] + "ms]</td><td>" +
			r[4] + "</td><td>" + r[5] + " us</td></tr>\n"
	}
	return []byte(page + "</table></body></html>")
}

var engHogRows = [][6]string{
	{"0", "slot:/Logic/Loop1", "kitControl:LoopPoint", "5400", "9000", "600"},
	{"1", "slot:/Drivers/Net1/Dev1", "bacnet:BacnetDevice", "2500", "50000", "50"},
	{"2", "slot:/Logic/Sched1", "schedule:BooleanSchedule", "900", "300", "3000"},
}

// engRig is the health rig with the engine pages served.
func engRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: engSummary()})
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: engHogsPage(engHogRows...)})
	return r, sv
}

func engSection(t *testing.T, r *Rig, args Args) map[string]any {
	t.Helper()
	args["engine"] = true
	return shxSection(t, r.Srv.OK("n4_station_health", args), "engine")
}

// engRequests are the spy requests of the call, the metrics page of the capacity section aside.
func engRequests(sv *boxstation.Servlets) []string {
	var out []string
	for _, req := range shxSpyRequests(sv) {
		if strings.Contains(req, "engineManager") {
			out = append(out, req)
		}
	}
	return out
}
