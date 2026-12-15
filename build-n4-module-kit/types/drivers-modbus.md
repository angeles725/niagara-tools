# Modbus — scope decision: the kit has no source lint for it, and why

The Modbus driver is Tridium's (`modbusCore`, `modbusTcp`, `modbusAsync`, `modbusSlave`, `modbusTcpSlave`) and a project
adds devices and points with the stock managers, so a module of this kit holds no Modbus driver code for a source lint
to read. The pitfalls the corpus documents are values in a station, not lines in a module. The field rules (data types,
byte order, zero-based addresses, one writable point per register) are `types/driver-authoring.md` § 11.3; this page
records the decision of issue #1554 and where each pitfall is checked. `[ev: issue #1554]`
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

**Where the checks live: `toolbelt/bog-audit.sh`.** The layer that reads a station's saved configuration is
`bog-audit.sh`, and the traps above are values in a `.bog`, so three checks went there, a separate issue from #1554
because they read a `.bog` and not source. `[ev: issue #1621]` All three are WARN rows that never fail the run, read the
file only, read a slot absent from the file as its code default, and run over every component of a module named
`modbus*` (the run still needs one component of a `--module` to start). The slot names are the properties of the
`modbusCore` classes, read from the type registry (`nh module modbusCore-rt --types`) and the decompiled classes the
corpus cites; a device or network is recognised by its type (`ModbusTcpNetwork`, `ModbusTcpGateway`,
`ModbusAsyncNetwork`, `ModbusTcpDevice`, `ModbusTcpGatewayDevice`, `ModbusAsyncDevice`).

| Check | Reads | Row |
|---|---|---|
| CHECK27 `modbus-torn-write` | a `NumericWritable` whose `ModbusClientNumericProxyExt` `dataType` takes 2 registers (`longType`, `unsignedLong`, `floatType`) or 4 (`doubleType`, `signed64BitLongType`, `unsigned64BitLongType`), and `usePresetMultipleRegister` false: the device's `modbusConfig` when its `overrideNetwork` is true, the network's otherwise | the point, the data type and its register count, where the flag was read; the write goes as one function code 6 message per register and a reader can see a torn value |
| CHECK28 `modbus-critical-data` | an enabled `ModbusRegisterRangeEntry` under `validCoilsRange` or `validHoldingRegistersRange` with `criticalData` false | a value a remote master wrote can be lost at an ungraceful shutdown; the input and status banks are not persisted and are clean |
| CHECK29 `modbus-hex-address` | a `dataAddress` or `pingAddress` whose `addressFormat` is `hex` (the default) and whose `address` is five digits in the 1x, 3x or 4x bank (`40001`) | the address reads as 262145 (`0x40001`), not register 0 of the 4x bank; the `modbus` and `decimal` formats and a four-digit hex address are clean |

Evidence, one line each. The width of each data type (1 for the 16-bit pair, 2 for long, unsigned long and float, 4 for
double and the two 64-bit longs) is `[ev: corpus B297 §297.4]` and the guide's own statement,
`[CERT-doc]` `niagara-help/versions/4.15.6.20/guides-clean/Modbus/ModbusData-5FD097AE.txt:23,28,34,37`. CHECK27: with the
default flag the driver sends FC 6 once per register `[ev: corpus B299 §299.2]`, the default is false and the flag is a
correctness setting for 32- and 64-bit writes `[ev: corpus B315 §315.3]`; the device value replaces the network value
only when `overrideNetwork` is on `[ev: corpus B296 §296.1]`; the help lists the flag with no warning
`[CERT-doc]` `niagara-help/versions/4.15.6.20/guides-clean/Modbus/modbusAsync-ModbusAsyncNetwork.txt:29`. CHECK28: only
the banks a master can write are persisted `[ev: corpus B298 §298.3]`, and `criticalData` (default false) decides whether
that write is saved as critical `[ev: corpus B298 §298.4]`. CHECK29: the format enum defaults to `hex` and the 5-digit
reference reads as 262145 `[ev: corpus B296 §296.3]`; the base-address validation fires only in the `modbus` format
`[ev: corpus B296 §296.4]`.

**What a "width does not match" check can and cannot see.** A Niagara numeric point has no width; the width is the
`dataType` of its Modbus proxy extension, so the only mismatch a `.bog` shows is a multi-register `dataType` written
with single-register messages (CHECK27). Whether the register map of the device has that many registers at that address
is the vendor's map, not a saved slot.

**Not checked, and why** (each is a candidate for a later issue only with the evidence named):

- `dataSource` `pointPoll`: the driver writes it, and a point is grouped only when a poll-config entry covers it
  `[ev: corpus B295 §295.1]`; the file does not say whether a poll group is wanted.
- An empty or wrongly banked `pingAddress` that marks a device down: the consequence is an inference in the corpus
  (`[INFER]` in B296 §296.5), not a measured one.
- `overrideNetwork` on its own: the all-or-nothing switch is an `[INFER]` of B296 §296.1 and a device may need it.
- A second writable point on one register: the evidence is a lab note, not a corpus block or the guide.
- `beginningBit` plus `numberOfBits` above 16 on a bit-field point: the facets are in B297 §297.3 but the sum check is
  in code only, with no corpus block or guide line that names it.
- The slave's bind address and connection cap `[ev: corpus B620 §620.4]`: the block names `maximumConnections` and
  the loopback bind, but only `port`, `socketTimeoutInMillis` and `maximumConnections` are properties of
  `ModbusTcpSlaveNetwork` in the registry; a bind slot is not proven, so no check reads it.
- The fixtures are written from the class properties, not saved from a station: a saved `.bog` of a Modbus device
  would confirm the encoding of a `BFlexAddress` and of the data type enum (read here as `address`, `addressFormat` and
  the enum tag).

If a project ever ships its own Modbus driver (a custom `BModbusClientProxyExt` or a new device type), the driver rules
are `types/driver-authoring.md` and `lint-driver-scaffold` reads them.

**Reopen this decision** if the kit gains a Modbus template, or a module of ours ships Java that names a `modbus*` type:
then a source lint has something to read.
