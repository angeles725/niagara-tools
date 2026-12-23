package scaffoldmodule

import (
	"fmt"
	"testing"
)

// The expected usage and unknown-type texts come from the same table the command reads (moduleTypes), through
// these helpers, so a new type row needs no edit in a test. TestTypeListText pins the wording once.
var usageWant = usageFor(typeNames())

// unknownTypeWant is the refusal of the --type value typ; the usage follows it.
func unknownTypeWant(typ string) string { return fmt.Sprintf(unknownTypeFor(typeNames()), typ) }

// The builders over a fixed list of today's types print the text the scaffold has always printed: a change to the
// wording, a separator or the layout is caught here whatever rows the table gains later.
func TestTypeListText(t *testing.T) {
	names := []string{"logic", "dashboard", "driver", "library", "service", "rpc-endpoint", "servlet-data",
		"bajascript-data", "background-worker", "history-chart", "third-party", "wb"}
	wantUsage := "usage: scaffold-module.sh <ModuleName> <out-dir> --vendor <v> [--target-version <x.y>] " +
		"[--plugin-version <x.y.z>] [--type <logic|dashboard|driver|library|service|rpc-endpoint|servlet-data|" +
		"bajascript-data|background-worker|history-chart|third-party|wb>] [--with-doc] [--with-offload] [--with-sample export]\n" +
		"       scaffold-module.sh add-concern <Name> --root <module-root> [--part rt|ux|wb|se] [--adapter]\n"
	wantUnknown := "scaffold-module: unknown --type: zzz (must be logic, dashboard, driver, library, service, " +
		"rpc-endpoint, servlet-data, bajascript-data, background-worker, history-chart, third-party or wb)\n"
	if got := usageFor(names); got != wantUsage {
		t.Errorf("usage\n got %q\nwant %q", got, wantUsage)
	}
	if got := fmt.Sprintf(unknownTypeFor(names), "zzz"); got != wantUnknown {
		t.Errorf("unknown --type\n got %q\nwant %q", got, wantUnknown)
	}
	two := "scaffold-module: unknown --type: x (must be logic or dashboard)\n"
	if got := fmt.Sprintf(unknownTypeFor(names[:2]), "x"); got != two {
		t.Errorf("two types: %q", got)
	}
}

// The command's own texts are the builders over the table, and the table's current types lead them.
func TestTypeListFollowsTable(t *testing.T) {
	if usageText != usageWant || len(moduleTypes) == 0 {
		t.Errorf("usageText %q is not built from moduleTypes", usageText)
	}
	if got := fmt.Sprintf(unknownType, "zzz"); got != unknownTypeWant("zzz") {
		t.Errorf("unknownType %q is not built from moduleTypes", got)
	}
}
