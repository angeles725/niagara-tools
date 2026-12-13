package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// gdrRig is a verified writes-allowed rig whose Folder holds a BACnet (Bac), a Niagara (Nia), a
// Modbus (Mod), a LonWorks (Lon) and an NRIO (Nrio) network. The discovery actions answer with a
// finished job under Services/JobService; every accepted action is recorded as "action@network".
type gdrRig struct {
	*Rig
	sv      *boxstation.Servlets
	invoked []string
	handles map[string]string
}

const gdrPingHeader = "Slot Path,Status Bits,Last Ok Time,Last Fail Time,Last Fail Cause\n"

func newGdrRig(t *testing.T) *gdrRig {
	t.Helper()
	g := &gdrRig{handles: map[string]string{}}
	g.Rig = NewRig(t, func(r *Rig, o *Options) {
		r.WriteOptions(o)
		g.sv = boxstation.ServeServlets(t, r.Station)
		o.Stations = map[string]string{StationName: g.sv.URL}
	})
	g.ConnectVerified()
	for name, typ := range map[string]string{"Bac": "bacnet:BacnetNetwork", "Nia": "niagaraDriver:NiagaraNetwork",
		"Mod": "modbusAsync:ModbusAsyncNetwork", "Lon": "lonworks:LonNetwork", "Nrio": "nrio:NrioNetwork"} {
		g.handles[name] = g.Add("3", name, typ).Handle
	}
	g.Station.Do(func(st *boxstation.Station) {
		jobs := st.Component(st.Component(st.Root(), "Services", "baja:Folder", ""), "JobService", "baja:Folder", "")
		for _, d := range []string{"Meter1", "Meter2"} {
			st.Component(st.ByHandle(g.handles["Mod"]), d, "modbusAsync:ModbusAsyncDevice", "")
		}
		station := st.Component(st.ByHandle(g.handles["Nia"]), "Sup", "niagaraDriver:NiagaraStation", "")
		station.Children = append(station.Children, &boxstation.Node{Name: "address", Type: "baja:String", Value: "ip:10.0.0.9"})
		st.Respond = func(st *boxstation.Station, action string, n *boxstation.Node) (any, bool) {
			var job *boxstation.Node
			switch action {
			case "submitDeviceManagerJob":
				job = st.Component(jobs, "BacnetDiscoverDevicesJob", "bacnet:BacnetDiscoverDevicesJob", "")
			case "submitStationDiscoveryJob":
				job = st.Component(jobs, "StationDiscoveryJob", "niagaraDriver:StationDiscoveryJob", "")
				row := st.Component(job, "Row1", "fox:LearnStation", "")
				for k, v := range map[string]string{"stationName": "Sup", "scheme": "fox", "hostAddress": "10.0.0.9"} {
					row.Children = append(row.Children, &boxstation.Node{Name: k, Type: "baja:String", Value: v})
				}
			default:
				return nil, false
			}
			job.Children = append(job.Children, &boxstation.Node{Name: "jobState", Type: "baja:JobState", Value: "success"})
			return map[string]any{"t": "baja:Ord", "v": "slot:/Services/JobService/" + job.Name}, true
		}
		st.AfterInvoke = func(st *boxstation.Station, action string, n *boxstation.Node) {
			g.invoked = append(g.invoked, action+"@"+n.Name)
		}
	})
	g.routePing(gdrPingHeader + "slot:/Folder/Mod/Meter1,4,null,null,null\nslot:/Folder/Mod/Meter2,4,null,null,null\n")
	return g
}

func (g *gdrRig) routePing(csv string) {
	routeOrds(g.sv, boxstation.OrdRoute{Needle: "driver:Device", Body: []byte(csv)})
}

// actions are the accepted actions so far, "action@network".
func (g *gdrRig) actions() []string {
	var out []string
	g.Station.Do(func(*boxstation.Station) { out = append(out, g.invoked...) })
	return out
}

func gdrOrds(names ...string) []any {
	out := []any{}
	for _, n := range names {
		out = append(out, Folder+"/"+n)
	}
	return out
}

func gdrArgs(names ...string) Args {
	return Args{"base": Folder, "networks": gdrOrds(names...), "wait_seconds": 1, "ping_wait_seconds": 1}
}

func gdrEntry(t *testing.T, list any, name string) map[string]any {
	t.Helper()
	return gdByName(t, list, "network", Folder+"/"+name)
}

func gdrContains(t *testing.T, what string, v any, parts ...string) {
	t.Helper()
	s, _ := v.(string)
	for _, p := range parts {
		if !strings.Contains(s, p) {
			t.Errorf("%s = %q, want it to hold %q", what, s, p)
		}
	}
}
