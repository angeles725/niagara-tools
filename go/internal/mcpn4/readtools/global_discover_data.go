package readtools

// What n4_global_discover says per driver (data only). The address slots are from the 4.14.0.162
// decompiled sources (BBacnetDevice.address, BModbusDevice.deviceAddress, BModbusTcpDevice.ipAddress
// and port, BNiagaraStation.address, hostModel and version, BLonDevice.deviceData, BSnmpDevice.ipAddress
// and port, BNrioDevice.address, uid, deviceType and installedVersion, BObixClient.lobby); none is
// confirmed on a live station, and a column the station does not resolve is null with a note.

// The discovery classes of a network type.
const (
	discoveryAvailable = "available"
	discoveryExcluded  = "excluded_changes_the_network"
	discoveryNone      = "none"
)

// discoveryInfo is what a driver network can discover, by the module of its type.
type discoveryInfo struct{ class, reason, coverage string }

var discoveryByModule = map[string]discoveryInfo{
	"bacnet": {discoveryAvailable, "Who-Is discovery exists (n4_discover_devices)",
		"registered devices are shown with their health; a device on the wire and not in the station is not shown"},
	"niagaraDriver": {discoveryAvailable, "the network's station discovery (multicast rollcall) exists",
		"registered stations are shown with their health; a station that is not in the database is not shown"},
	"lonworks": {discoveryExcluded, "LonWorks discovery switches routers to temporary bridge and sets node flags",
		"registered nodes are shown with their health; discovery is excluded because it changes the network"},
	"nrio": {discoveryExcluded, "NRIO discovery assigns logical addresses and resets modules that no device uses",
		"registered modules are shown with their health; discovery is excluded because it changes the network"},
}

// discoveryNoneInfo is the answer for Modbus, SNMP, oBIX and any type outside the list.
var discoveryNoneInfo = discoveryInfo{discoveryNone, "the driver has no discovery that finds new devices",
	"registered devices are shown with their health; not discoverable, inventory only (an unregistered device is not shown)"}

// addrField is one address field of a device type: its key in the reply and its BQL column.
type addrField struct{ key, column string }

// addressFields is the address fields of a device by the module of its type.
var addressFields = map[string][]addrField{
	"bacnet":        {{"address", "address"}, {"instance", "config.deviceObject.objectId"}},
	"modbusAsync":   {{"deviceAddress", "deviceAddress"}},
	"modbusCore":    {{"deviceAddress", "deviceAddress"}},
	"modbusTcp":     {{"deviceAddress", "deviceAddress"}, {"ipAddress", "ipAddress"}, {"port", "port"}},
	"niagaraDriver": {{"address", "address"}, {"hostModel", "hostModel"}, {"version", "version"}},
	"lonworks": {{"neuronId", "deviceData.neuronId"}, {"programId", "deviceData.programId"},
		{"nodeState", "deviceData.nodeState"}, {"subnetNodeId", "deviceData.subnetNodeId"}},
	"snmp":       {{"ipAddress", "ipAddress"}, {"port", "port"}},
	"nrio":       {{"address", "address"}, {"uid", "uid"}, {"deviceType", "deviceType"}, {"installedVersion", "installedVersion"}},
	"obixDriver": {{"lobby", "lobby"}},
}

const (
	gdNotesText = "reads the station database only: no discovery job, no ping and no traffic on any field network; " +
		"the BACnet and Modbus TCP address columns were read on a 4.15.6.20 station; the other drivers' address slots come from " +
		"the 4.14.0.162 sources and the fake station: a column the station does not give is null with a note"
	gdDiscoverRefusal = "mode discover puts traffic on the field network and follows the write protocol: it is the write tool " +
		"n4_global_discover_run (needs --allow-writes; a dry run lists every network with its traffic, then a token per list " +
		"of networks); for the station database alone use mode inventory"
)
