package writeops

import "strings"

// What n4_global_discover_run does per network type (data only; the sources are block 1472 of the
// niagara-research corpus, 4.14.0.162): which action runs, the traffic the dry run states, and why a
// network is left out.

// The kinds of a driver network.
const (
	kindBacnet    = "bacnet"
	kindNiagara   = "niagara"
	kindPing      = "ping"
	kindExcluded  = "excluded"
	kindInventory = "inventory"

	niagaraDiscoverAction = "submitStationDiscoveryJob"
	niagaraWait           = 5 // the job's multicast window is 5 s (Learn.learn(..., 5000L, ...))
)

// kindInfo is the action (empty: none), the traffic and the coverage of a kind.
type kindInfo struct{ action, traffic, coverage string }

var kindInfos = map[string]kindInfo{
	kindBacnet: {discoverAction, "1 Who-Is to the global broadcast (or 1 per selected network number), then about 8 ReadProperty " +
		"per answering device; every device answers with an I-Am, and a registered device that answers from another address has " +
		"its stored address rewritten",
		"BACnet devices that answer are classed registered, new or address_differs; registered devices that did not answer are not_answering"},
	kindNiagara: {niagaraDiscoverAction, "up to 4 UDP rollcall frames to 224.0.1.84 / FF02::137, port 1911, within 5 s; stations " +
		"that announce answer (only while their FoxService enableAnnouncement is true)",
		"stations are matched by station name and host address, the fox and foxs rows of one station merged; a registered station " +
			"that did not announce is not_answering"},
	kindPing: {"ping", "one driver ping per device of the network",
		"registered and not_answering only, from status and health after the ping: new devices cannot be found"},
	kindInventory: {"", "none", "not discoverable, inventory only (nothing runs)"},
}

// excludedReasons is why a network type is left out, by module.
var excludedReasons = map[string]string{
	"lonworks": "LonWorks discovery changes the network: it switches routers to temporary bridge, sets node flags and never lists " +
		"a registered node",
	"nrio": "NRIO discovery changes the network: it assigns logical addresses and resets every learned module no device uses",
}

const excludedNote = "this version does not run it; running it would need an explicit acknowledgement per network " +
	"(acknowledge_network_changes, one ORD per network, no wildcard), which is not implemented"

// kindOf is the kind of a network type.
func kindOf(typ string) string {
	module, _, _ := strings.Cut(typ, ":")
	switch {
	case typ == bacnetNetworkTyp:
		return kindBacnet
	case typ == "niagaraDriver:NiagaraNetwork":
		return kindNiagara
	case excludedReasons[module] != "":
		return kindExcluded
	case strings.HasPrefix(module, "modbus"), module == "snmp", module == "obixDriver":
		return kindPing
	}
	return kindInventory
}
