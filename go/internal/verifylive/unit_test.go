package verifylive

import (
	"strings"
	"testing"
)

// Rule: a part name is the module name plus its profile unless the name already ends with it; the type module has none.
func TestModuleXMLNamesTheLoadedPartAndTheTypeModule(t *testing.T) {
	cases := []struct{ xml, name, module, version, types string }{
		{`<module name="MyModule" runtimeProfile="rt" vendorVersion="1.2.0"><types><type name="A"/></types></module>`,
			"MyModule-rt", "MyModule", "1.2.0", "A"},
		{`<module name="alarm-rt" runtimeProfile="rt" version="4.14"><type name="B"/></module>`,
			"alarm-rt", "alarm", "4.14", "B"},
		{`<module name="Plain" vendorVersion="3"/>`, "Plain", "Plain", "3", ""},
	}
	for _, c := range cases {
		p, err := parseModuleXML([]byte(c.xml))
		if err != nil || p.name != c.name || p.module != c.module || p.version != c.version ||
			strings.Join(p.types, ",") != c.types {
			t.Errorf("%s: %+v, %v; want %+v", c.xml, p, err, c)
		}
	}
	for _, bad := range []string{"", "<other/>", "not xml <"} {
		if _, err := parseModuleXML([]byte(bad)); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

// Rule: the record keeps its own line ends: CRLF stays CRLF, and a last line with no newline stays without one.
func TestTheReceiptKeepsTheLineEnds(t *testing.T) {
	const open, shut = "<!-- build-state.v1 -->", "<!-- /build-state.v1 -->"
	got, err := withReceipt(open+"\r\nmodule: M\r\n"+shut, "M", "live_verify: x")
	if want := open + "\r\nmodule: M\r\nlive_verify: x\r\n" + shut; err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	got, err = withReceipt(open+"\nmodule: M\nlive_verify: old\r\n"+shut+"\n", "M", "live_verify: new")
	if want := open + "\nmodule: M\nlive_verify: new\r\n" + shut + "\n"; err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}

// Rule: without a module.xml the module name is looked for under its part names, and --version is compared.
func TestWithoutAModuleXMLTheNameAndVersionAreLookedFor(t *testing.T) {
	r := newRun(t)
	base := []string{"--module", "MyModule", "--station", "Lab=https://lab.invalid", "--no-receipt"}
	code, out, errs := r.do(base...)
	if code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	has(t, "stdout", out, "  PASS module: MyModule-rt 1.2.0 is loaded\n", "  SKIP types: ", "  SKIP components: ")
	code, out, _ = r.do(append(base, "--version", "2.0.0")...)
	if code != ExitFail || !strings.Contains(out, "deployed 2.0.0") {
		t.Errorf("--version 2.0.0: exit %d\n%s", code, out)
	}
	code, out, _ = r.do("--module", "Nope", "--station", "Lab=https://lab.invalid", "--no-receipt")
	if code != ExitFail || !strings.Contains(out, "  FAIL module: Nope is not loaded\n") {
		t.Errorf("an unknown module: exit %d\n%s", code, out)
	}
}

// Rule: a spec that names an unknown key, a bad ORD or a bad slot name is a usage error, so a typo is never a pass.
func TestASpecWithATypoIsAUsageError(t *testing.T) {
	r := newRun(t)
	for name, spec := range map[string]string{
		"unknown key": `{"component": []}`,
		"bad ord":     `{"components": [{"ord": "/a/../b"}]}`,
		"ord scheme":  `{"components": [{"ord": "station:|slot:/a"}]}`,
		"bad slot":    `{"components": [{"ord": "/a", "slots": ["x y"]}]}`,
		"bad type":    `{"components": [{"ord": "/a", "type": "NoColon"}]}`,
		"bad logger":  `{"log_categories": ["a b"]}`,
	} {
		path := r.work + "/spec.json"
		if err := writeFile(path, spec); err != nil {
			t.Fatal(err)
		}
		code, _, errs := r.do("--module", "MyModule", "--station", "Lab=https://lab.invalid", "--spec", path)
		if code != ExitUsage || !strings.Contains(errs, "spec "+path) {
			t.Errorf("%s: exit %d, stderr %q", name, code, errs)
		}
	}
}
