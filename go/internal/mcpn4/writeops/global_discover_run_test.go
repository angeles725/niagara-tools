package writeops_test

// n4_global_discover_run (#1201): the plan names every network and its traffic, one op per network
// that runs, never two discovery jobs at once, and the rows of each job read against the database.
// Slot names (BLearnStation stationName, scheme, hostAddress; BNiagaraStation address) are from the
// 4.14.0.162 sources and the fake station.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

const (
	gdrBase    = "station:|slot:/Drivers"
	gdrNiagara = gdrBase + "/NiagaraNetwork"
	gdrJob     = "station:|slot:/Services/JobService/StationDiscoveryJob1"
)

func gdrNetwork(h, typ string, kids ...any) *pyjson.Object {
	return obj(append([]any{"", obj("h", h, "t", typ)}, kids...)...)
}

// gdrStation is a station whose Drivers folder holds a BACnet, a Niagara, a Modbus, a LON and an NRIO
// network; the Niagara network has two registered stations; its finished job has three rows: Sup
// announced on fox and foxs, NewStn announced on fox, and Moved at another address than registered.
func gdrStation(jobState string) *loads {
	str := func(v string) *pyjson.Object { return obj("t", "baja:String", "v", v) }
	row := func(name, station, scheme, host string) []any {
		return []any{name, obj("t", "fox:LearnStation"), name + "/stationName", str(station), name + "/scheme", str(scheme),
			name + "/hostAddress", str(host)}
	}
	job := []any{"", obj("h", "9", "t", "niagaraDriver:StationDiscoveryJob"), "jobState", obj("t", "baja:JobState", "v", jobState)}
	for _, r := range [][4]string{{"Row1", "Sup", "fox", "10.0.0.9"}, {"Row2", "Sup", "foxs", "10.0.0.9"},
		{"Row3", "NewStn", "fox", "10.0.0.11"}, {"Row4", "Moved", "fox", "10.0.0.51"}} {
		job = append(job, row(r[0], r[1], r[2], r[3])...)
	}
	station := func(name, addr string) []any {
		return []any{name, obj("h", "s"+name, "t", "niagaraDriver:NiagaraStation"), name + "/address", str(addr)}
	}
	nia := append([]any{"", obj("h", "4a", "t", "niagaraDriver:NiagaraNetwork")}, station("Sup", "ip:10.0.0.9")...)
	nia = append(nia, station("Gone", "ip:10.0.0.10")...)
	nia = append(nia, station("Moved", "ip:10.0.0.50")...)
	return &loads{nodes: obj(gdrBase, obj("", obj("h", "1", "t", "baja:Folder"),
		"BacnetNetwork", obj("h", "3a", "t", "bacnet:BacnetNetwork"), "NiagaraNetwork", obj("h", "4a", "t", "niagaraDriver:NiagaraNetwork"),
		"ModbusNetwork", obj("h", "5a", "t", "modbusAsync:ModbusAsyncNetwork"), "LonNetwork", obj("h", "6a", "t", "lonworks:LonNetwork"),
		"NrioNetwork", obj("h", "7a", "t", "nrio:NrioNetwork")),
		bacnetNet, gdrNetwork("3a", "bacnet:BacnetNetwork"), gdrNiagara, obj(nia...),
		gdrBase+"/ModbusNetwork", gdrNetwork("5a", "modbusAsync:ModbusAsyncNetwork"),
		gdrBase+"/LonNetwork", gdrNetwork("6a", "lonworks:LonNetwork"), gdrBase+"/NrioNetwork", gdrNetwork("7a", "nrio:NrioNetwork"),
		gdrJob, obj(job...))}
}

func gdrPlan(t *testing.T, c *loads, networks ...any) (*pyjson.Object, *plan.Planned) {
	t.Helper()
	args := obj("base", gdrBase, "networks", networks)
	p, err := writeops.GlobalDiscoverRun.PlanWith(c, args, clock(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return args, p
}

// Niagara: the two scheme rows of one station are one entry; a registered station that did not
// announce is not_answering; a station at another host address is address_differs.
func TestGlobalRunNiagaraRowsMergeSchemesAndMatchByNameAndHost(t *testing.T) {
	c := gdrStation("success")
	args, p := gdrPlan(t, c, gdrNiagara)
	if got := js(t, p.Ops[0]); !strings.Contains(got, `"a": "submitStationDiscoveryJob"`) || !strings.Contains(got, `"h": "4a"`) {
		t.Errorf("op = %s", got)
	}
	_, _, observed, verdict, err := writeops.GlobalDiscoverRun.Readback(c, args, p, []any{obj("t", "baja:Ord", "v", "slot:/Services/JobService/StationDiscoveryJob1")}, nil)
	if err != nil || verdict != "verified" {
		t.Fatalf("verdict %s, err %v", verdict, err)
	}
	got := js(t, observed)
	for _, part := range []string{
		`"stations": [{"name": "Sup", "host_address": "10.0.0.9", "schemes": ["fox", "foxs"], "in_database": "Sup", "status": "registered"}`,
		`{"name": "NewStn", "host_address": "10.0.0.11", "schemes": ["fox"], "in_database": null, "status": "new"}`,
		`"status": "address_differs", "database_address": "ip:10.0.0.50"`,
		`"not_answering": [{"name": "Gone", "address": "ip:10.0.0.10"}]`,
		`"found": 3`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("observed misses %s:\n%s", part, got)
		}
	}
}

// Never two discovery jobs at once: after a job's op the batch waits for the job; one that does not
// finish stops the batch before the next network.
func TestGlobalRunHaltsWhileTheLastJobRuns(t *testing.T) {
	for state, wantStop := range map[string]bool{"success": false, "failed": false, "running": true} {
		c := gdrStation(state)
		_, p := gdrPlan(t, c, gdrNiagara, gdrBase+"/ModbusNetwork")
		why := writeops.GlobalDiscoverRun.Halt(p, []any{obj("t", "baja:Ord", "v", "slot:/Services/JobService/StationDiscoveryJob1")})
		if (why != "") != wantStop || (wantStop && !strings.Contains(why, "NiagaraNetwork")) {
			t.Errorf("job %s: halt = %q, want stop %v", state, why, wantStop)
		}
	}
}

func TestGlobalRunRefusals(t *testing.T) {
	for _, tc := range []struct {
		networks any
		want     string
	}{
		{[]any{gdrBase + "/LonNetwork"}, "acknowledge_network_changes"},
		{[]any{gdrBase + "/NrioNetwork"}, "acknowledge_network_changes"},
		{[]any{gdrBase + "/Nowhere"}, "not a driver network"},
		{[]any{}, "networks"},
		{"all", "networks"},
		{[]any{gdrNiagara, gdrNiagara}, "twice"},
		{[]any{3}, "networks"},
	} {
		args := obj("base", gdrBase, "networks", tc.networks)
		_, err := writeops.GlobalDiscoverRun.PlanWith(gdrStation("success"), args, clock(), nil)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want one naming %s", js(t, tc.networks), err, tc.want)
		}
	}
}
