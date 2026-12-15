### Added — bog-audit CHECK27-29: three Modbus configuration traps in a station's .bog (#1621)

- `bog-audit.sh`: `CHECK27 modbus-torn-write` (WARN) lists a `NumericWritable` whose Modbus `dataType` takes two
  registers (long, unsigned long, float) or four (double, the two 64-bit longs) on a device that writes with function
  code 6 (`usePresetMultipleRegister` false, read from the device when `overrideNetwork` is on, else from the network):
  the driver sends one single-register write per register and a reader can see a torn value. `CHECK28
  modbus-critical-data` (WARN) lists an enabled slave range of the coil or holding-register bank with `criticalData`
  false. `CHECK29 modbus-hex-address` (WARN) lists a `dataAddress` or `pingAddress` in the default `hex` format written
  as a five-digit 1x, 3x or 4x reference (`40001` reads as 262145, not register 0). Each reads the file only, reads an
  absent slot as its code default, and never changes the exit code.
- Evidence: corpus B297 §297.4, B299 §299.2, B315 §315.3, B298 §298.3-298.4, B296 §296.1, §296.3, §296.4 and the Modbus
  guide's data-type page. `types/drivers-modbus.md` lists the checks, the evidence per check and what is not checked
  (`dataSource`, an empty ping address, `overrideNetwork` alone, a second writable on one register, a bit window past
  bit 15, the slave bind address); `corpus-index.md` gains B295-B299.
- Not done: the fixtures are written from the `modbusCore` class properties, not saved from a station.
- `tests/bog-audit.bats` BA21-BA24 over `tests/fixtures/bog-audit/modbus.xml` and `modbus-clean.xml`;
  `go/internal/bogaudit/modbus_test.go`.
