package readtools

// What the timeouts of n4_station_health drivers=true read and say (data only; #1216). When a device
// stops answering, the poll thread of its network waits for the response timeout on each of the
// retryCount + 1 tries, and every poll bucket of the network waits with it. Slot facts, from the
// decompiled sources (niagara-research corpus, Niagara 4.14.0.162; BD = basicDriver-rt
// com/tridium/basicdriver, MA = modbusAsync-rt com/tridium/modbusAsync, MT = modbusTcp-rt
// com/tridium/modbusTcp, MC = modbusCore-rt com/tridium/modbusCore):
//   - retryCount 1 and responseTimeout 500 ms in the base class, 1000 ms on Modbus serial, 2000 ms on
//     Modbus TCP (BD/BBasicNetwork.java:69-70; MA/BModbusAsyncNetwork.java:186-188;
//     MT/BModbusTcpNetwork.java:55-57). Each of the retryCount + 1 tries waits a full timeout
//     (BD/comm/Comm.java:157-162, :208).
//   - every unanswered Modbus request counts toward device down, which comes at the third in a row with
//     the default maxFailsUntilDeviceDown of 2 (MA/BModbusAsyncNetwork.java:328-349;
//     MT/BModbusTcpDevice.java:257-269; MC/client/BModbusClientNetwork.java:34); interMessageDelay
//     defaults to 0 (MA/BModbusAsyncNetwork.java:70-72).
//   - a BACnet request waits apduTimeout x (numberOfApduRetries + 1) of the local device
//     (bacnet-rt export/BLocalBacnetDevice.java:1192, :1221).
// The slot names are those of the sources; no station was read for them (the README says so). The figures
// computed from them are labelled computed: configuration, not a measurement.

// A network type whose timeout slots are read, and how.
const (
	timeoutsBasicSelect = "select slotPath, retryCount, responseTimeout, maxFailsUntilDeviceDown, interMessageDelay from "
	timeoutsBacnetQuery = "select slotPath, apduTimeout, numberOfApduRetries from bacnet:LocalBacnetDevice"
	timeoutsBasis       = "computed from configuration, not measured: one request waits (retries + 1) x the timeout, " +
		"and a Modbus device goes down after the third unanswered request in a row at the default of 2"
)

// timeoutSources are the network types whose slots are read: each read by its own select (the basic
// networks from their own type, a BACnet network from its local device).
var timeoutSources = map[string]struct {
	query   string
	columns []string
	bacnet  bool
}{
	"modbusAsync:ModbusAsyncNetwork": {timeoutsBasicSelect + "modbusAsync:ModbusAsyncNetwork", timeoutBasicColumns, false},
	"modbusTcp:ModbusTcpNetwork":     {timeoutsBasicSelect + "modbusTcp:ModbusTcpNetwork", timeoutBasicColumns, false},
	"bacnet:BacnetNetwork":           {timeoutsBacnetQuery, timeoutBacnetColumns, true},
}

// timeoutTypes are the types of timeoutSources in the order their queries are sent.
var timeoutTypes = []string{"modbusAsync:ModbusAsyncNetwork", "modbusTcp:ModbusTcpNetwork", "bacnet:BacnetNetwork"}

var (
	timeoutBasicColumns  = []string{"Slot Path", "Retry", "Timeout", "MaxFails", "Delay"}
	timeoutBacnetColumns = []string{"Slot Path", "Apdu", "Retries"}
)

// The rates a warning compares with when the network's own were not read: the defaults of a poll
// scheduler (1 s fast, 5 s normal; BPollScheduler.java), in milliseconds.
const (
	defaultFastRateMs   = 1000
	defaultNormalRateMs = 5000
)

// The notes of timeouts.
const (
	timeoutsNotRead  = "the timeout slots of %s are not read (Modbus serial, Modbus TCP and BACnet networks only)"
	timeoutsFailed   = "the %s timeout select failed (%s)"
	timeoutsNoRow    = "no row answered for this network in its timeout select (%s)"
	timeoutsDefaults = "the default rates, fast 1 s and normal 5 s: this network's own were not read (poll=true reads them)"
	timeoutsOwn      = "the rates of this network's poll scheduler"
)
