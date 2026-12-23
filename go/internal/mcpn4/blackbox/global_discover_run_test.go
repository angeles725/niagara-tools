package blackbox

// n4_global_discover_run (#1201): station-wide discovery network by network with a traffic
// statement and a consent per network, on the dry-run and token pattern of n4_discover_devices.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const gdrTool = "n4_global_discover_run"

func TestGlobalRunDryRunListsEveryNetworkWithItsTrafficAndSendsNothing(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	out := g.Srv.OK(gdrTool, gdrArgs("Bac", "Nia", "Mod"))
	if out["dry_run"] != true || out["confirmation_token"] == nil {
		t.Fatalf("dry run = %v", out)
	}
	entries := objects(out["networks_plan"])
	if len(entries) != 5 {
		t.Fatalf("networks_plan = %v", entries)
	}
	for name, want := range map[string][2]string{"Bac": {"submitDeviceManagerJob", "Who-Is"}, "Nia": {"submitStationDiscoveryJob", "rollcall"},
		"Mod": {"ping", "one driver ping per device"}} {
		e := gdrEntry(t, entries, name)
		if e["status"] != "will_run" || e["action"] != want[0] {
			t.Errorf("%s = %v", name, e)
		}
		gdrContains(t, name+" traffic", e["traffic"], want[1])
	}
	for _, name := range []string{"Lon", "Nrio"} {
		e := gdrEntry(t, entries, name)
		gdrContains(t, name+" reason", e["reason"], "changes the network")
		if e["status"] != "excluded" || e["action"] != nil {
			t.Errorf("%s = %v", name, e)
		}
	}
	if got := g.actions(); len(got) != 0 {
		t.Errorf("a dry run sent %v", got)
	}
}

func TestGlobalRunExecutesOnlyTheNamedNetworksOneAfterTheOther(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	out := g.Srv.RunWrite(gdrTool, gdrArgs("Bac"))
	if got := g.actions(); !reflect.DeepEqual(got, []string{"submitDeviceManagerJob@Bac"}) {
		t.Errorf("actions = %v", got)
	}
	if out["verdict"] != "verified" {
		t.Errorf("out = %v", out)
	}
	g2 := newGdrRig(t)
	g2.Srv.RunWrite(gdrTool, gdrArgs("Nia", "Bac"))
	if got := g2.actions(); !reflect.DeepEqual(got, []string{"submitStationDiscoveryJob@Nia", "submitDeviceManagerJob@Bac"}) {
		t.Errorf("actions = %v, want the order of networks", got)
	}
}

func TestGlobalRunTokenIsBoundToTheListOfNetworks(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	token := g.Srv.OK(gdrTool, gdrArgs("Bac"))["confirmation_token"]
	msg := g.Srv.Err(gdrTool, Execute(gdrArgs("Bac", "Nia"), token))
	if !strings.Contains(strings.ToLower(msg), "token") {
		t.Errorf("message = %q", msg)
	}
	if got := g.actions(); len(got) != 0 {
		t.Errorf("a refused token sent %v", got)
	}
}

func TestGlobalRunRefusesLonAndNrioAtTheDryRun(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Lon", "Nrio"} {
		g := newGdrRig(t)
		msg := g.Srv.Err(gdrTool, gdrArgs("Bac", name))
		gdrContains(t, name+" refusal", msg, "changes the network", "acknowledge_network_changes")
		if got := g.actions(); len(got) != 0 {
			t.Errorf("%s: sent %v", name, got)
		}
	}
	g := newGdrRig(t)
	gdrContains(t, "unknown network", g.Srv.Err(gdrTool, gdrArgs("Nowhere")), "not a driver network")
}

func TestGlobalRunSkipsADisabledNetworkWithItsReason(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	g.Station.Do(func(st *boxstation.Station) {
		st.ByHandle(g.handles["Bac"]).Children = append(st.ByHandle(g.handles["Bac"]).Children,
			&boxstation.Node{Name: "enabled", Type: "baja:Boolean", Value: "false"},
			&boxstation.Node{Name: "status", Type: "baja:Status", Value: "1"})
	})
	out := g.Srv.OK(gdrTool, gdrArgs("Bac", "Nia"))
	bac := gdrEntry(t, out["networks_plan"], "Bac")
	gdrContains(t, "Bac reason", bac["reason"], "disabled")
	if bac["status"] != "skipped" || gdrEntry(t, out["networks_plan"], "Nia")["status"] != "will_run" {
		t.Errorf("networks_plan = %v", out["networks_plan"])
	}
	g.Srv.RunWrite(gdrTool, gdrArgs("Bac", "Nia"))
	if got := g.actions(); !reflect.DeepEqual(got, []string{"submitStationDiscoveryJob@Nia"}) {
		t.Errorf("actions = %v", got)
	}
	only := g.Srv.OK(gdrTool, gdrArgs("Bac"))
	if only["confirmation_token"] != nil || only["nothing_to_run"] != true {
		t.Errorf("only a disabled network: %v", only)
	}
}

func TestGlobalRunModbusIsRegisteredWhenOkAfterThePingAndNotAnsweringWhenStillDown(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	g.Station.Do(func(st *boxstation.Station) {
		st.AfterInvoke = func(st *boxstation.Station, action string, n *boxstation.Node) {
			g.invoked = append(g.invoked, action+"@"+n.Name)
			if action == "ping" {
				g.routePing(gdrPingHeader + "slot:/Folder/Mod/Meter1,0,2026-12-13 10:00,null,null\nslot:/Folder/Mod/Meter2,4,null,2026-12-13 10:00,Timeout\n")
			}
		}
	})
	out := g.Srv.RunWrite(gdrTool, gdrArgs("Mod"))
	mod := gdrEntry(t, Dig(out, "observed", "networks"), "Mod")
	devs := mod["devices"]
	if gdByName(t, devs, "device", "slot:/Folder/Mod/Meter1")["status"] != "registered" ||
		gdByName(t, devs, "device", "slot:/Folder/Mod/Meter2")["status"] != "not_answering" {
		t.Errorf("devices = %v", devs)
	}
	gdrContains(t, "coverage", mod["coverage"], "new devices cannot be found")
}
