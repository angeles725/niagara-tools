package blackbox

// The page of a BACnet proxy extension, read on a 4.15.6.20 station: the tuning rows are in the table "ProxyExt", and
// the rows only a BACnet proxy prints (asnType, dataSize, lastReadError, ticket, prioritizedPV, lastWriteLevel, subState,
// pollService) are in a second table of their own, "BacnetProxyExt", after the Properties table (#1281). The reader took
// the rows of the first table only, so bacnet was always null on a real page.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// ptsBacnetPage is the page of a BACnet boolean output of a device that is down: the ProxyExt table of the capture,
// the Properties table, and the BacnetProxyExt table.
func ptsBacnetPage() []byte {
	table := func(title string, rows ...string) string {
		var b strings.Builder
		b.WriteString("<table><tr><th colspan='2'>" + title + "</th></tr>")
		for i := 0; i+1 < len(rows); i += 2 {
			b.WriteString("<tr><td>" + rows[i] + "</td><td>" + rows[i+1] + "</td></tr>")
		}
		return b.String() + "</table>"
	}
	return []byte("<html><body>" +
		table("ProxyExt", "fatalFault", "false", "stale", "true", "readFault", "null", "writeFault", "null", "lastWorking", "true {ok} @ def",
			"tuning.subscribed", "false", "tuning.readTicks", "null", "tuning.writeTicks", "null", "tuning.wrieDesiredTicks", "null",
			"tuning.writePending", "false", "tuning.state", "{down}", "tuning.processId", "15") +
		table("Properties", "status {rt}", "{down,stale}", "tuningPolicyName{0}", "defaultPolicy", "objectId{0}", "binaryOutput:74") +
		table("BacnetProxyExt", "asnType", "9", "dataSize", "3", "lastReadError", "null", "ticket", "null", "prioritizedPV", "true",
			"lastWriteLevel", "0", "subState", "0", "pollService", "null") + "</body></html>")
}

func TestPointTuningStateReadsTheBacnetTableOfARealBacnetPage(t *testing.T) {
	t.Parallel()
	r, sv := servletRig(t, nil)
	shxServeSpy(sv, ptsPage, boxstation.SpyPage{Body: ptsBacnetPage()})
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if got := jsonOf(t, out["bacnet"]); got != `{"last_read_error":null,"last_write_level":"0","prioritized_pv":"true","sub_state":"0"}` {
		t.Errorf("bacnet %s", got)
	}
	if out["status"] != "ok" || out["state"] != "{down}" || out["stale"] != true || out["process_id"] != float64(15) {
		t.Errorf("reply %s", jsonOf(t, out))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "lastWorking prints") {
		t.Errorf("notes %s", notes)
	}
}

func TestPointTuningStateAModbusPageStillHasNoBacnetRows(t *testing.T) {
	t.Parallel()
	r, _ := ptsRig(t, ptsModbus()...)
	if out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint}); out["bacnet"] != nil {
		t.Errorf("bacnet %s", jsonOf(t, out["bacnet"]))
	}
}
