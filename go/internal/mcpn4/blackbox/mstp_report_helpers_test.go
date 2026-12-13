package blackbox

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// MS/TP fixtures built from the slot names of BBacnetMstpLinkLayer (portName, mstpTrunk, baudRate,
// mstpAddress, maxMaster, maxInfoFrames, usageTimeout, txThrottle) and BNetworkPort (networkNumber,
// status, faultCause), 4.14.0.162: the names are marked from the sources, not a capture of a station.
type mstpPort struct {
	name                  string
	netNum, addr, maxMstr int
	omit                  []string // link slots the station does not answer
	tokens                [][2]string
}

// mstpDev is a BACnet device row: its path name and its address text (network:mac).
type mstpDev struct{ name, address string }

const mstpBase = "slot:/Drivers/BacnetNetwork"

// mstpRig is a connected servlet rig with one BACnet network holding the ports, whose devices
// the BQL answers with the rows given.
func mstpRig(t *testing.T, ports []mstpPort, devs []mstpDev) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	r.Station.Do(func(st *boxstation.Station) {
		node := st.Root()
		for _, n := range []string{"Drivers", "BacnetNetwork", "bacnetComm", "network"} {
			typ := "baja:Component"
			if n == "BacnetNetwork" {
				typ = "bacnet:BacnetNetwork"
			}
			node = st.Component(node, n, typ, "")
		}
		for _, p := range ports {
			port := st.Component(node, p.name, "bacnet:BacnetMstpPort", "")
			slot := func(parent *boxstation.Node, name, typ, v string) {
				parent.Children = append(parent.Children, &boxstation.Node{Name: name, Type: typ, Value: v})
			}
			slot(port, "networkNumber", "baja:Integer", strconv.Itoa(p.netNum))
			slot(port, "faultCause", "baja:String", "")
			link := st.Component(port, "link", "bacnet:BacnetMstpLinkLayer", "")
			for _, s := range [][3]string{{"portName", "baja:String", "COM1"}, {"mstpTrunk", "baja:Integer", "1"},
				{"baudRate", "bacnet:BacnetMstpBaudRate", "baud_76800"}, {"mstpAddress", "baja:Integer", strconv.Itoa(p.addr)},
				{"maxMaster", "baja:Integer", strconv.Itoa(p.maxMstr)}, {"maxInfoFrames", "baja:Integer", "20"},
				{"usageTimeout", "bacnet:BacnetMstpUsageTimeout", "ms_20"}, {"txThrottle", "baja:Integer", "10"}} {
				if !mstpOmitted(p.omit, s[0]) {
					slot(link, s[0], s[1], s[2])
				}
			}
			if p.tokens != nil {
				tok := st.Component(port, "Tokens", "bacnetUtil:Tokens", "")
				for _, s := range p.tokens {
					typ := "baja:Double"
					if s[0] == "parseAllMetrics" {
						typ = "baja:Boolean"
					}
					slot(tok, s[0], typ, s[1])
				}
			}
		}
	})
	csv := "Slot Path,Name,Address\n" + fmt.Sprintf("%s/localDevice,localDevice,0:00\n", mstpBase)
	for _, d := range devs {
		csv += fmt.Sprintf("%s/%s,%s,%s\n", mstpBase, d.name, d.name, d.address)
	}
	routeOrds(sv, boxstation.OrdRoute{Needle: "driver:DeviceNetwork", Body: []byte(
		"Slot Path,Name,Type\n" + mstpBase + ",BacnetNetwork,bacnet:BacnetNetwork\n")},
		boxstation.OrdRoute{Needle: "from bacnet:BacnetDevice", Body: []byte(csv)})
	return r, sv
}

func mstpOmitted(omit []string, name string) bool {
	for _, o := range omit {
		if o == name {
			return true
		}
	}
	return false
}

func mstpFindings(out map[string]any, kind string) []map[string]any {
	var got []map[string]any
	for _, f := range objects(out["findings"]) {
		if f["finding"] == kind {
			got = append(got, f)
		}
	}
	return got
}

func mstpPortOf(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	for _, n := range objects(out["networks"]) {
		for _, p := range objects(n["ports"]) {
			if p["port"] == name {
				return p
			}
		}
	}
	t.Fatalf("no port %s in %v", name, out["networks"])
	return nil
}
