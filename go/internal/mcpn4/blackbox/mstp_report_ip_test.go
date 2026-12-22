package blackbox

// The children of bacnetComm/network on a 4.15.6.20 station are not all ports with a link: beside the port `ipPort`
// (a bacnet:NetworkPort whose link is a BacnetIpLinkLayer) there are `routerTable` (a component with no link) and the
// plain slots routingEnabled, minimumRouterUpdateTime and the like. The reader took the type of
// <child>/link of each of them and failed on a child with none, so n4_mstp_report answered "internal error" on a
// station whose only port was the IP one (#1282).

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func mstpAddIPPortAndSiblings(r *Rig) {
	r.Station.Do(func(st *boxstation.Station) {
		network := st.Root().Child("Drivers").Child("BacnetNetwork").Child("bacnetComm").Child("network")
		slot := func(parent *boxstation.Node, name, typ, v string) {
			parent.Children = append(parent.Children, &boxstation.Node{Name: name, Type: typ, Value: v})
		}
		st.Component(network, "routerTable", "bacnet:BacnetRouterTable", "")
		ip := st.Component(network, "ipPort", "bacnet:NetworkPort", "")
		slot(ip, "networkNumber", "baja:Integer", "1")
		st.Component(ip, "link", "bacnet:BacnetIpLinkLayer", "")
		slot(network, "routingEnabled", "baja:Boolean", "true")
		slot(network, "minimumRouterUpdateTime", "baja:Integer", "500")
	})
}

func TestMstpReportANetworkWhoseOnlyPortIsTheIPOneHasNoMstpPortAndNoError(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, nil, []mstpDev{{"A", "1:192.0.2.10:47808"}})
	mstpAddIPPortAndSiblings(r)
	out := r.Srv.OK("n4_mstp_report", nil)
	net := objects(out["networks"])[0]
	if ports, ok := net["ports"].([]any); !ok || len(ports) != 0 || out["ports_total"] != 0.0 || net["devices_not_mstp"] != 1.0 {
		t.Errorf("ports = %v, total = %v, not mstp = %v", net["ports"], out["ports_total"], net["devices_not_mstp"])
	}
}

func TestMstpReportListsTheMstpPortBesideTheIPPortAndTheSlotsOfNetwork(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "MstpPort1", netNum: 2, addr: 1, maxMstr: 60}}, nil)
	mstpAddIPPortAndSiblings(r)
	out := r.Srv.OK("n4_mstp_report", nil)
	if out["ports_total"] != 1.0 || mstpPortOf(t, out, "MstpPort1")["max_master"] != 60.0 {
		t.Errorf("report = %v", out)
	}
}
