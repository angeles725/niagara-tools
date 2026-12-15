package runtimelab

import (
	"strings"
	"testing"
)

// Rule: a real run needs --station, --i-understand-this-writes and a station name with lab, test or prueba in it
// (or --allow-station); every refusal comes before any process starts, and nothing is written.
func TestGuardsRefuseBeforeAnyCall(t *testing.T) {
	cases := []struct {
		name string
		args []string
		code int
		err  string
	}{
		{"no station", []string{"--run", "--i-understand-this-writes"}, ExitUsage, "--run needs --station NAME"},
		{"no confirmation", []string{"--run", "--station", "LabStation", "--url", "https://x.invalid"}, ExitRefused,
			"refused: a real run needs --i-understand-this-writes"},
		{"production name", []string{"--run", "--station", "Plant1", "--url", "https://x.invalid",
			"--i-understand-this-writes"}, ExitRefused, "refused: station Plant1 does not look like a lab station"},
		{"no url", []string{"--run", "--station", "LabStation", "--i-understand-this-writes"}, ExitUsage,
			"--run needs --url"},
		{"plain http", []string{"--run", "--station", "LabStation", "--url", "http://x.invalid",
			"--i-understand-this-writes"}, ExitUsage, "station URL must start with https://"},
		{"bad station name", []string{"--run", "--station", "lab station", "--url", "https://x.invalid",
			"--i-understand-this-writes"}, ExitUsage, "station name must be letters, digits and underscores"},
		{"dry run and run", []string{"--dry-run", "--run"}, ExitUsage, "--dry-run and --run exclude each other"},
		{"unknown option", []string{"--bogus"}, ExitUsage, "unknown argument: --bogus"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			code, out, errs := l.do(append(c.args, "--n4call", l.n4call, "--mcp-n4", l.self, "--out", l.out)...)
			if code != c.code || out != "" {
				t.Errorf("exit %d (want %d), stdout %q", code, c.code, out)
			}
			has(t, errs, c.err)
			if l.contacted() {
				t.Error("the fake station was contacted")
			}
		})
	}
}

// Rule: the station-name guard accepts lab, test and prueba in any case, and --allow-station overrides it.
func TestStationNameGuard(t *testing.T) {
	for _, name := range []string{"LabA", "my_TEST", "Prueba2", "xlabx"} {
		if !labStation(name) {
			t.Errorf("%s should pass the guard", name)
		}
	}
	for _, name := range []string{"Plant1", "Boiler", "Site7"} {
		if labStation(name) {
			t.Errorf("%s should be refused", name)
		}
	}
	l := newLab(t)
	code, _, errs := l.do(l.base("--station", "Plant1", "--allow-station", "--only", "3")...)
	if code != ExitOK {
		t.Errorf("--allow-station: exit %d, stderr %q", code, errs)
	}
}

// Rule: a run needs the credentials of the server in the environment, and a refusal there is exit 3.
func TestMissingCredentialsAreAnEnvironmentError(t *testing.T) {
	l := newLab(t)
	t.Setenv("MCP_N4_PASSWORD", "")
	code, _, errs := l.do(l.base()...)
	if code != ExitEnv || !strings.Contains(errs, "export MCP_N4_USER and MCP_N4_PASSWORD") || l.contacted() {
		t.Errorf("exit %d, stderr %q, contacted %v", code, errs, l.contacted())
	}
}
