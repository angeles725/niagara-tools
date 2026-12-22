package blackbox

// n4_station_health drivers=true poll=true: the poll scheduler statistics of each driver network
// (#1188). The fake station answers the two selects; the statistics are the strings
// BPollScheduler writes ("80% (8000ms/10000ms)", "average = 900ms", "-" before a first poll).

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	pollHeader = "Slot Path,Busy Time,Average Poll,Total Polls,Fast Cycle Time,Normal Cycle Time,Slow Cycle Time," +
		"Fast Rate,Normal Rate,Slow Rate,Statistics Start,Fast Count,Normal Count,Slow Count\n"
	pollModbusOK = "slot:/Drivers/ModbusNetwork/pollScheduler,40% (4000ms/10000ms),12ms,350 over 4000ms," +
		"average = 900ms,average = 4000ms,average = 20000ms,1s,5s,30s,12-Nov-26 3:04 PM CST," +
		"current=12 average=12,current=30 average=30,current=8 average=8\n"
	pollBacnetOK = "slot:/Drivers/BacnetNetwork/poll,10% (1000ms/10000ms),8ms,90 over 1000ms," +
		"average = 1000ms,average = 5000ms,-,1s,5s,30s,12-Nov-26 3:05 PM CST," +
		"current=4 average=4,current=9 average=9,-\n"
	guideBusy  = "you may need to adjust the poll rates such that a steady-state busy time is below 75%"
	guideCycle = "longer than the configured time, the objects in the poll list are being polled as quickly as the driver can"
)

func pollRig(t *testing.T, scheduler, bacnetPoll string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := shxHealthRig(t)
	routeOrds(sv, boxstation.OrdRoute{Needle: "bacnet:BacnetPoll", Body: []byte(bacnetPoll)},
		boxstation.OrdRoute{Needle: "driver:PollScheduler", Body: []byte(scheduler)},
		boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(drvNetworksCSV)},
		boxstation.OrdRoute{Needle: "driver:Device", Body: []byte(drvDevicesCSV)},
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte(drvPointsCSV)})
	return r, sv
}

// pollOf is the poll entries of network i (0 Bacnet, 1 Modbus) of a poll=true call.
func pollOf(t *testing.T, r *Rig, i int) (map[string]any, []map[string]any) {
	t.Helper()
	net := objects(shxSection(t, r0(r, Args{"drivers": true, "poll": true}), "drivers")["networks"])[i]
	return net, objects(net["poll"])
}

func pollWarnings(entry map[string]any) string {
	list, _ := entry["warnings"].([]any)
	out := make([]string, 0, len(list))
	for _, w := range list {
		out = append(out, w.(string))
	}
	return strings.Join(out, " | ")
}

func TestStationHealthPollReportsBusyCyclesAndRates(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	want := map[string]any{"scheduler": "slot:/Drivers/ModbusNetwork/pollScheduler", "source": "driver:PollScheduler",
		"measured": true, "busy_percent": 40.0, "busy": "40% (4000ms/10000ms)", "average_poll": "12ms",
		"total_polls": "350 over 4000ms",
		"cycles": map[string]any{
			"fast":   map[string]any{"cycle_ms": 900.0, "rate_ms": 1000.0, "cycle": "average = 900ms", "rate": "1s", "current_count": 12.0},
			"normal": map[string]any{"cycle_ms": 4000.0, "rate_ms": 5000.0, "cycle": "average = 4000ms", "rate": "5s", "current_count": 30.0},
			"slow":   map[string]any{"cycle_ms": 20000.0, "rate_ms": 30000.0, "cycle": "average = 20000ms", "rate": "30s", "current_count": 8.0}},
		"statistics_start": "12-Nov-26 3:04 PM CST", "warnings": []any{}}
	if len(polls) != 1 || !reflect.DeepEqual(polls[0], want) {
		t.Errorf("poll =\n%v\nwant\n%v", polls, want)
	}
}

func TestStationHealthPollWarnsAtEightyPercentBusyWithTheGuideSentence(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, pollHeader+strings.Replace(pollModbusOK, "40% (4000ms", "80% (8000ms", 1), pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	if w := pollWarnings(polls[0]); polls[0]["busy_percent"] != 80.0 || !strings.Contains(w, guideBusy) ||
		strings.Contains(w, "longer than its rate") {
		t.Errorf("busy %v, warnings %q", polls[0]["busy_percent"], w)
	}
	// 75 is the threshold and warns; 74 does not.
	for pct, warns := range map[string]bool{"75": true, "74": false} {
		r, _ := pollRig(t, pollHeader+strings.Replace(pollModbusOK, "40%", pct+"%", 1), pollHeader+pollBacnetOK)
		_, polls := pollOf(t, r, 1)
		if got := pollWarnings(polls[0]) != ""; got != warns {
			t.Errorf("busy %s%%: warns %v", pct, got)
		}
	}
}

func TestStationHealthPollWarnsWhenACycleTimeExceedsItsRate(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, pollHeader+strings.Replace(pollModbusOK, "average = 4000ms", "average = 7000ms", 1), pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	w := pollWarnings(polls[0])
	if !strings.Contains(w, "normal cycle time 7000ms") || !strings.Contains(w, "rate 5000ms") ||
		!strings.Contains(w, guideCycle) || strings.Contains(w, "busy time") || strings.Contains(w, "fast cycle") {
		t.Errorf("warnings = %q", w)
	}
}

func TestStationHealthPollReadsDashStatisticsAsNotMeasured(t *testing.T) {
	t.Parallel()
	dash := "slot:/Drivers/ModbusNetwork/pollScheduler,-,-,-,-,-,-,1s,5s,30s,null,-,-,-\n"
	r, _ := pollRig(t, pollHeader+dash, pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	p := polls[0]
	fast := p["cycles"].(map[string]any)["fast"].(map[string]any)
	if p["measured"] != false || p["busy_percent"] != nil || p["busy"] != nil || p["statistics_start"] != nil ||
		len(p["warnings"].([]any)) != 0 || fast["cycle_ms"] != nil || fast["rate_ms"] != 1000.0 {
		t.Errorf("poll = %v", p)
	}
}

func TestStationHealthPollFeedsABacnetNetworkFromBacnetPoll(t *testing.T) {
	t.Parallel()
	r, sv := pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	net, polls := pollOf(t, r, 0)
	if net["network"] != "slot:/Drivers/BacnetNetwork" || len(polls) != 1 || polls[0]["source"] != "bacnet:BacnetPoll" ||
		polls[0]["scheduler"] != "slot:/Drivers/BacnetNetwork/poll" || polls[0]["busy_percent"] != 10.0 {
		t.Errorf("network %v poll %v", net["network"], polls)
	}
	sel := "select slotPath, busyTime, averagePoll, totalPolls, fastCycleTime, normalCycleTime, slowCycleTime, " +
		"fastRate, normalRate, slowRate, statisticsStart, fastCount, normalCount, slowCount from "
	for _, from := range []string{"driver:PollScheduler", "bacnet:BacnetPoll"} {
		n := 0
		for _, req := range ordRequests(sv) {
			if strings.Contains(req, sel+from) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s selects sent = %d", from, n)
		}
	}
}

// A failed select leaves poll null with a note on the networks it feeds; the rest of the drivers
// reply, and the network the other select feeds, are unchanged.
func TestStationHealthPollIsNullWithANoteWhenASelectFails(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, "", pollHeader+pollBacnetOK)
	want := r0(drvRig(t), Args{"drivers": true})["drivers"].(map[string]any)
	got := shxSection(t, r0(r, Args{"drivers": true, "poll": true}), "drivers")
	nets := objects(got["networks"])
	if nets[0]["poll"] == nil || nets[1]["poll"] != nil {
		t.Fatalf("polls = %v / %v", nets[0]["poll"], nets[1]["poll"])
	}
	if note, _ := nets[1]["poll_note"].(string); !strings.Contains(note, "driver:PollScheduler") {
		t.Errorf("poll_note = %q", note)
	}
	for i, n := range nets {
		delete(n, "poll")
		delete(n, "poll_note")
		if !reflect.DeepEqual(n, objects(want["networks"])[i]) || !reflect.DeepEqual(got["totals"], want["totals"]) {
			t.Errorf("network %d changed: %v", i, n)
		}
	}
}

func TestStationHealthPollNamesANetworkWithNoScheduler(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, pollHeader, pollHeader+pollBacnetOK)
	net, _ := pollOf(t, r, 1)
	if note, _ := net["poll_note"].(string); net["poll"] != nil || !strings.Contains(note, "no poll scheduler") {
		t.Errorf("poll %v, note %q", net["poll"], note)
	}
}

// Without poll=true nothing is sent and the reply is the one of before; poll needs drivers.
func TestStationHealthPollIsOffByDefaultAndNeedsDrivers(t *testing.T) {
	t.Parallel()
	r, sv := pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	want := r0(drvRig(t), Args{"drivers": true})["drivers"]
	if got := r0(r, Args{"drivers": true, "poll": false})["drivers"]; !reflect.DeepEqual(got, want) {
		t.Errorf("drivers = %v", got)
	}
	for _, req := range ordRequests(sv) {
		if strings.Contains(req, "PollScheduler") || strings.Contains(req, "BacnetPoll") {
			t.Errorf("a poll select was sent without poll=true: %s", req)
		}
	}
	r, sv = pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	if text := r.Srv.Err("n4_station_health", Args{"poll": true}); !strings.Contains(text, "poll=true needs drivers=true") {
		t.Errorf("error = %q", text)
	}
	if n := len(ordRequests(sv)); n != 0 {
		t.Errorf("a refused call sent %d ORD request(s)", n)
	}
}

// poll=true sends the two selects and nothing else beyond the three status queries.
func TestStationHealthPollSendsTwoMoreRequests(t *testing.T) {
	t.Parallel()
	r, base := pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	r0(r, Args{"drivers": true})
	r, sv := pollRig(t, pollHeader+pollModbusOK, pollHeader+pollBacnetOK)
	r0(r, Args{"drivers": true, "poll": true})
	if got, want := len(ordRequests(sv)), len(ordRequests(base))+2; got != want {
		t.Errorf("requests = %d, want %d", got, want)
	}
}
