package readtools

// What n4_mstp_report says (data only). Slot names are from BBacnetMstpLinkLayer (portName,
// mstpTrunk, baudRate, mstpAddress, maxMaster, maxInfoFrames, usageTimeout, txThrottle) and
// BNetworkPort (networkNumber, status, faultCause), 4.14.0.162. Read on a 4.15.6.20 station (#1282), which has only
// an IP port: bacnetComm/network holds ipPort (a bacnet:NetworkPort whose link is a BacnetIpLinkLayer, with
// networkNumber, status and faultCause on the port), routerTable and plain slots, so a child with no link is no port.
// The MS/TP link slot names are still not confirmed on a live station (no MS/TP port; a link layer cannot be made
// apart from its port).

const (
	mstpPortsRoot   = "/bacnetComm/network"
	mstpDevicesQ    = "select slotPath, name, address from bacnet:BacnetDevice"
	mstpMaxPorts    = 6 // licence port.limit and the code cap
	mstpMaxMasterOf = 127
)

var mstpDeviceColumns = []string{"Slot Path", "Name", "Address"}

const (
	mstpNote = "this tool reads configuration, not the wire: a port that loads can still carry a wrong value, and the " +
		"values the coprocessor is running are not read here"
	mstpRuleNote = "a device is placed on a port when the network number of its BACnet address equals the port's networkNumber " +
		"and its MAC is one octet; that rule is inferred, not confirmed on a station: a device it cannot place is listed as " +
		"unassigned, with no finding"
	textStationAbove = "the station's MS/TP address (%d) is above its own Max Master (%d). Nothing in the station's code stops it " +
		"(the value is forwarded to the coprocessor or a native daemon), but the vendor definition of Max Master, the highest " +
		"allowable address for controllers, makes it contradictory"
	textDeviceAbove = "%d device MAC(s) are above the station's Max Master (%d). Whether it matters depends on the node that " +
		"polls that MAC, which the station cannot read; a vendor-quoted safe rule is to set Max Master to the highest MAC with " +
		"room for the highest-MAC master. Information only, never an error"
	textDuplicate = "%d devices of this port share MAC %d: two devices cannot answer at one address on one trunk"
	textOverSix   = "%d MS/TP ports: a station supports at most 6 (licence port.limit, code cap 6)"
)
