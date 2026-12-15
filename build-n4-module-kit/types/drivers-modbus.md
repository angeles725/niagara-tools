# Modbus — scope decision: the kit has no source lint for it, and why

The Modbus driver is Tridium's (`modbusCore`, `modbusTcp`, `modbusAsync`, `modbusSlave`, `modbusTcpSlave`) and a project
adds devices and points with the stock managers, so a module of this kit holds no Modbus driver code for a source lint
to read. The pitfalls the corpus documents are values in a station, not lines in a module. The field rules (data types,
byte order, zero-based addresses, one writable point per register) are `types/driver-authoring.md` § 11.3; this page
records the decision of issue #1554 and where each pitfall would be checked. `[ev: issue #1554]`
`[ev: corpus B315 §315.3]`

**Decision: out of scope for the source lints.** Evidence:

- **Nothing to scan.** No template or fixture of the kit declares a Modbus type, and a module that only configures stock
  Modbus components has no Java that names one. A lint over `*.java` would pass on every module of this kit.
- **The four documented traps are slot defaults on stock components**, each of which the integrator sets in the station:
  `usePresetMultipleRegister` false (a 32- or 64-bit write goes as single-register writes in a loop and a reader can see
  a torn value), `criticalData` false on the slave side (a setpoint a remote master wrote can be lost at an ungraceful
  shutdown), the address format `hex` (typing `40001` gives 262145), and `dataSource` `pointPoll` (one transaction per
  point until a poll entry covers it). `[ev: corpus B315 §315.3]` The help lists the first as a routine option, with no
  hint that its default is unsafe. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/Modbus/modbusAsync-ModbusAsyncNetwork.txt:29`
- **The other pitfalls are the driver's own behaviour**: one worker thread per network, a FIFO of 256, requests split at
  125 registers or 2000 coils (halved in ASCII), and a poll group that runs at its fastest member's rate. A module does
  not control them. `[ev: corpus B315 §315.4]`
- **The slave port is a network setting.** The Modbus TCP slave on 502 has no authentication and no Niagara principal;
  the controls are the bind address and the connection cap. `[ev: corpus B620 §620.4]`

**Where a check would live.** The layer that reads a station's saved configuration is `toolbelt/bog-audit.sh`, which has
no Modbus check today. A check there (a device with `usePresetMultipleRegister` false and a writable 32- or 64-bit
point; a slave with the port open and no bind address) is the right home, and a separate issue, because it reads a
`.bog` and not source. If a project ever ships its own Modbus driver (a custom `BModbusClientProxyExt` or a new device
type), the driver rules are `types/driver-authoring.md` and `lint-driver-scaffold` reads them.

**Reopen this decision** if the kit gains a Modbus template, or a module of ours ships Java that names a `modbus*` type:
then a source lint has something to read.
