package blackbox

import (
	"encoding/json"
	"strings"
	"sync/atomic"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// pfThreadTable is the "JMX Thread Info" table of UtilSpy.JmxInfo (peak, current and total
// started thread counts), a pool table of the page is pfJmxPage's.
func pfThreadTable(current, peak, started string) string {
	return "<table><tr><th colspan='2'>JMX Thread Info</th></tr><tr><td>peak thread count</td><td>" + peak +
		"</td></tr><tr><td>current thread count</td><td>" + current + "</td></tr><tr><td>total started thread count</td><td>" +
		started + "</td></tr></table>"
}

func pfPoolTable(name, used, committed, max string) string {
	return "<table><tr><th colspan='5'>" + name + " (KB)</th></tr><tr><th>Type</th><th>init</th><th>used</th><th>committed</th><th>max</th></tr>" +
		"<tr><td>current</td><td>1</td><td>" + used + "</td><td>" + committed + "</td><td>" + max + "</td></tr>" +
		"<tr><td>peak</td><td>1</td><td>99</td><td>99</td><td>" + max + "</td></tr></table>"
}

// pfJmxFull is a JMX Info page: threads, a G1 heap whose old generation maximum is oldMax KB,
// and the non-heap pools Metaspace (no maximum: printed 0) and a code heap.
func pfJmxFull(threads, oldMax string) []byte {
	return []byte("<html><body>" + threads + pfPoolTable("G1 Eden Space", "5", "6", "0") + pfPoolTable("G1 Old Gen", "7", "8", oldMax) +
		pfPoolTable("Metaspace", "90210", "95000", "0") + pfPoolTable("CodeHeap 'non-nmethods'", "1300", "2496", "5836") + "</body></html>")
}

// pfSeriesCPU makes the n-th load of the SystemService (from 1) find currentCpuUsage at values[n-1]
// (the last value from then on) and counts the loads.
func pfSeriesCPU(st *boxstation.Station, values ...string) *int32 {
	var loads int32
	st.SetHook(func(frame map[string]any) (int, []byte) {
		raw, _ := json.Marshal(frame)
		if strings.Contains(string(raw), `"loadSlots"`) && strings.Contains(string(raw), "PlatformServices/SystemService") {
			n := int(atomic.AddInt32(&loads, 1))
			value := values[min(n, len(values))-1]
			st.Do(func(st *boxstation.Station) {
				svc := st.Root().Child("Services").Child("PlatformServices").Child("SystemService")
				svc.Child("currentCpuUsage").Value = value
			})
		}
		return 0, nil
	})
	return &loads
}

// pfJmxRequests is how many times the JMX Info page was requested.
func pfJmxRequests(sv *boxstation.Servlets) int {
	n := 0
	for _, req := range shxSpyRequests(sv) {
		if strings.Contains(req, "JMX") {
			n++
		}
	}
	return n
}
