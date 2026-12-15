package bogaudit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The Modbus checks CHECK27-29 (issue #1621; #1554 decided they are station configuration, not module source).
// Each reads the file only, reads a slot absent from it as its code default, and is a WARN that never fails the
// run. Evidence: corpus B315 §315.3, B299 §299.2, B297 §297.4, B298 §298.3-298.4, B296 §296.3 and the official
// guide (ModbusData-5FD097AE.txt:23,28,34,37). Slot names come from the modbusCore type registry and the class
// properties; a modbus component is one of a module whose name starts with modbus.

// modbusRegisters is the register count of each BDataTypeEnum value (DataTypeUtil.java:6-14, B297 §297.4).
var modbusRegisters = map[string]int{
	"integerType": 1, "signedInteger": 1, "longType": 2, "unsignedLong": 2, "floatType": 2,
	"doubleType": 4, "signed64BitLongType": 4, "unsigned64BitLongType": 4,
}

var (
	modbusDevices  = map[string]bool{"ModbusTcpDevice": true, "ModbusTcpGatewayDevice": true, "ModbusAsyncDevice": true}
	modbusNetworks = map[string]bool{"ModbusTcpNetwork": true, "ModbusTcpGateway": true, "ModbusAsyncNetwork": true}
	// modbusBanks are the banks of a slave a master may write (B298 §298.3): the ones whose values are persisted.
	modbusBanks = map[string]string{"validCoilsRange": "coil", "validHoldingRegistersRange": "holding register"}
	flexDigits  = regexp.MustCompile(`^[0-9]{5}$`)
)

// modbusChecks runs CHECK27, CHECK28 and CHECK29 in that order, each in document order.
func (a *audit) modbusChecks() {
	byPath := map[string]*comp{}
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		byPath[c.path] = c
	}
	a.modbusTornWrite(byPath)
	a.modbusCriticalData()
	a.modbusHexAddress()
}

// above is the nearest component above path whose simple type is in types (nil when none).
func above(byPath map[string]*comp, path string, types map[string]bool) *comp {
	for i := strings.LastIndexByte(path, '/'); i > 0; i = strings.LastIndexByte(path, '/') {
		path = path[:i]
		if c := byPath[path]; c != nil && types[c.simpleType()] {
			return c
		}
	}
	return nil
}

// presetMultiple is the usePresetMultipleRegister that applies under dev and net, and where it was read: the
// device's own when its modbusConfig overrides the network (BModbusClientDevice.java:313-316, B296 §296.1), the
// network's otherwise. ok is false when the file names no network to read.
func presetMultiple(dev, net *comp) (on bool, where string, ok bool) {
	if over, _ := dev.value("modbusConfig/overrideNetwork"); strings.ToLower(over) == "true" {
		v, _ := dev.value("modbusConfig/usePresetMultipleRegister")
		return strings.ToLower(v) == "true", "device " + dev.path + " (overrideNetwork true)", true
	}
	if net == nil {
		return false, "", false
	}
	v, _ := net.value("usePresetMultipleRegister")
	return strings.ToLower(v) == "true", "network " + net.path, true
}

// modbusTornWrite is CHECK27: a numeric writable whose data type takes two or four registers, on a device that
// writes with function code 6 (usePresetMultipleRegister false, the default). The driver sends one single-register
// write per register, so a reader sees a half-new value (BModbusClientNumericProxyExt.java:348-383, B299 §299.2,
// B315 §315.3). A one-register type and a point that is not writable are clean.
func (a *audit) modbusTornWrite(byPath map[string]*comp) {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if c.simpleType() != "ModbusClientNumericProxyExt" {
			continue
		}
		dt, _ := c.value("dataType")
		n := modbusRegisters[dt]
		pt := byPath[c.path[:max(strings.LastIndexByte(c.path, '/'), 0)]]
		dev := above(byPath, c.path, modbusDevices)
		if n < 2 || pt == nil || !pt.writable || dev == nil {
			continue
		}
		if on, where, ok := presetMultiple(dev, above(byPath, c.path, modbusNetworks)); ok && !on {
			a.emit("CHECK27", "WARN", pt.path, fmt.Sprintf("%s takes %d registers but usePresetMultipleRegister is "+
				"false on %s: the write goes as %d single-register writes (function code 6) and a reader can see a "+
				"torn value (set usePresetMultipleRegister true)", dt, n, where, n))
		}
	}
}

// modbusCriticalData is CHECK28: an enabled range of a slave's coil or holding-register bank with criticalData
// false (the default). Its persisted data is saved as non-critical, so a value a remote master wrote can be lost
// at an ungraceful shutdown (BModbusRegisterRangeEntry.java:117-128, B298 §298.3, §298.4, B315 §315.3). The input
// and status banks are not persisted and are clean.
func (a *audit) modbusCriticalData() {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		parts := strings.Split(c.path, "/")
		if c.simpleType() != "ModbusRegisterRangeEntry" || len(parts) < 2 {
			continue
		}
		table := parts[len(parts)-2]
		bank, writable := modbusBanks[table]
		off, _ := c.value("enabled")
		crit, _ := c.value("criticalData")
		if !writable || strings.ToLower(off) == "false" || strings.ToLower(crit) == "true" {
			continue
		}
		a.emit("CHECK28", "WARN", c.path, "enabled "+bank+" range of "+table+" with criticalData false: a value a "+
			"remote master wrote can be lost at an ungraceful shutdown (set criticalData true if it must survive)")
	}
}

// modbusHexAddress is CHECK29: a dataAddress or pingAddress in the hex format (the default) written as a Modbus
// reference of the 1x, 3x or 4x bank (five digits, 40001). The hex format reads it as 0x40001 = 262145, not
// register 0, and the base-address validation runs only in the modbus format (BFlexAddress.java:149-166, B296
// §296.3, §296.4, B315 §315.3). A four-digit hex address and any other format are clean.
func (a *audit) modbusHexAddress() {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if !strings.HasPrefix(c.module, "modbus") {
			continue
		}
		for _, slot := range []string{"dataAddress", "pingAddress"} {
			addr, ok := c.value(slot + "/address")
			format, _ := c.value(slot + "/addressFormat")
			n, _ := strconv.Atoi(addr)
			bank := n / 10000
			if !ok || !flexDigits.MatchString(addr) || n%10000 == 0 || bank == 0 || bank == 2 || bank > 4 ||
				(format != "" && strings.ToLower(format) != "hex") {
				continue
			}
			x, _ := strconv.ParseInt(addr, 16, 64)
			a.emit("CHECK29", "WARN", c.path, fmt.Sprintf("%s %s is in the hex format (the default): it reads as %d "+
				"(0x%s), not register %d of the %dx bank (set addressFormat to modbus)", slot, addr, x, addr,
				n-bank*10000-1, bank))
		}
	}
}
