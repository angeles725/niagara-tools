package bogaudit

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// runModbus audits a bare file.xml holding body inside a ModbusTcpNetwork (and an own component, so the run starts)
// and returns the exit code and the CHECK27-29 rows.
func runModbus(t *testing.T, body string) (int, []string) {
	t.Helper()
	doc := "<?xml version='1.0'?><bajaObjectGraph version='4.0'>\n" +
		"<p n='Pan' h='p0' m='OWN=MyModule' t='OWN:Pan'/>\n" +
		"<p n='Net' h='n1' m='mt=modbusTcp mc=modbusCore c=control' t='mt:ModbusTcpNetwork'>" + body +
		"</p></bajaObjectGraph>\n"
	p := filepath.Join(t.TempDir(), "file.xml")
	if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Main([]string{p, "--module", "MyModule"}, cli.Stdio{Out: &out, Err: &errb})
	var rows []string
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(l, "CHECK27") || strings.HasPrefix(l, "CHECK28") || strings.HasPrefix(l, "CHECK29") {
			rows = append(rows, l)
		}
	}
	return code, rows
}

// point is device Dev (its own slots devSlots) with one point Pt of type typ whose proxy extension holds ext.
func point(devSlots, typ, ext string) string {
	return "<p n='Dev' h='d1' t='mt:ModbusTcpDevice'>" + devSlots + "<p n='Pt' h='w1' t='c:" + typ + "'>" +
		"<p n='proxyExt' h='e1' t='mc:ModbusClientNumericProxyExt'>" + ext + "</p></p></p>"
}

// wantRows pins the exit code (a WARN never fails the run) and the exact rows.
func wantRows(t *testing.T, code int, rows []string, want ...string) {
	t.Helper()
	if code != 0 {
		t.Errorf("exit %d, want 0 (a WARN never fails the run)", code)
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n got: %q\nwant: %q", rows, want)
	}
}

func TestModbusTornWrite(t *testing.T) {
	const override = `<p n="modbusConfig"><p n="overrideNetwork" v="true"/>%s</p>`
	row := func(dt string, n int, where string) string {
		return fmt.Sprintf("CHECK27  WARN  Net/Dev/Pt  %s takes %d registers but usePresetMultipleRegister is false on %s: "+
			"the write goes as %d single-register writes (function code 6) and a reader can see a torn value "+
			"(set usePresetMultipleRegister true)", dt, n, where, n)
	}
	dt := func(v string) string { return `<p n="dataType" v="` + v + `"/>` }
	cases := []struct {
		name, body string
		want       []string
	}{
		{"float, default network", point("", "NumericWritable", dt("floatType")),
			[]string{row("floatType", 2, "network Net")}},
		{"64-bit long, default network", point("", "NumericWritable", dt("signed64BitLongType")),
			[]string{row("signed64BitLongType", 4, "network Net")}},
		{"device override, flag false", point(fmt.Sprintf(override, ""), "NumericWritable", dt("doubleType")),
			[]string{row("doubleType", 4, "device Net/Dev (overrideNetwork true)")}},
		{"device override, flag true, network false",
			point(fmt.Sprintf(override, `<p n="usePresetMultipleRegister" v="true"/>`), "NumericWritable", dt("floatType")),
			nil},
		{"network flag true", `<p n="usePresetMultipleRegister" v="true"/>` +
			point("", "NumericWritable", dt("floatType")), nil},
		{"one-register type", point("", "NumericWritable", dt("signedInteger")), nil},
		{"default data type", point("", "NumericWritable", ""), nil},
		{"read-only point", point("", "NumericPoint", dt("floatType")), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, rows := runModbus(t, c.body)
			wantRows(t, code, rows, c.want...)
		})
	}
}

func TestModbusCriticalData(t *testing.T) {
	rng := func(bank, slots string) string {
		return "<p n='Dev' h='d1' t='mt:ModbusTcpDevice'><p n='" + bank + "' h='t1' t='mc:ModbusRegisterRangeTable'>" +
			"<p n='R' h='r1' t='mc:ModbusRegisterRangeEntry'>" + slots + "</p></p></p>"
	}
	row := func(bank, kind string) string {
		return fmt.Sprintf("CHECK28  WARN  Net/Dev/%s/R  enabled %s range of %s with criticalData false: a value a remote "+
			"master wrote can be lost at an ungraceful shutdown (set criticalData true if it must survive)",
			bank, kind, bank)
	}
	for _, c := range []struct{ bank, slots, kind string }{
		{"validHoldingRegistersRange", "", "holding register"},
		{"validCoilsRange", `<p n="enabled" v="true"/>`, "coil"},
	} {
		code, rows := runModbus(t, rng(c.bank, c.slots))
		wantRows(t, code, rows, row(c.bank, c.kind))
	}
	for _, c := range []struct{ name, bank, slots string }{
		{"critical data true", "validHoldingRegistersRange", `<p n="criticalData" v="true"/>`},
		{"disabled", "validHoldingRegistersRange", `<p n="enabled" v="false"/>`},
		{"input bank", "validInputRegistersRange", ""},
		{"status bank", "validStatusRange", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, rows := runModbus(t, rng(c.bank, c.slots))
			wantRows(t, code, rows)
		})
	}
}

func TestModbusHexAddress(t *testing.T) {
	addr := func(format, a string) string {
		f := ""
		if format != "" {
			f = `<p n="addressFormat" v="` + format + `"/>`
		}
		return point("", "NumericWritable", `<p n="dataAddress">`+f+`<p n="address" v="`+a+`"/></p>`)
	}
	hit := "CHECK29  WARN  Net/Dev/Pt/proxyExt  dataAddress 40001 is in the hex format (the default): " +
		"it reads as 262145 (0x40001), not register 0 of the 4x bank (set addressFormat to modbus)"
	code, rows := runModbus(t, addr("", "40001"))
	wantRows(t, code, rows, hit)
	code, rows = runModbus(t, addr("hex", "30010"))
	wantRows(t, code, rows, "CHECK29  WARN  Net/Dev/Pt/proxyExt  dataAddress 30010 is in the hex format (the default): "+
		"it reads as 196624 (0x30010), not register 9 of the 3x bank (set addressFormat to modbus)")
	for _, c := range []struct{ name, body string }{
		{"modbus format", addr("modbus", "40001")},
		{"decimal format", addr("decimal", "40001")},
		{"four-digit hex", addr("hex", "0064")},
		{"bank boundary", addr("", "40000")},
		{"2x bank", addr("", "20001")},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, rows := runModbus(t, c.body)
			wantRows(t, code, rows)
		})
	}
}
