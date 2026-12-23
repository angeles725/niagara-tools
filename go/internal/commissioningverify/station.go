package commissioningverify

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/bogaudit"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// stationCheck is one bog-audit check folded into the punch-list: its CHECK id and its row check name. Its FAIL,
// WARN and PASS rows are relayed (the bash fold dropped the WARN rows of CHECK13 and CHECK15-20, so the WARN-only
// CHECK15 and CHECK19 never reached the punch-list).
type stationCheck struct{ id, check string }

var stationChecks = []stationCheck{
	{"XML", "bog-xml"}, // what the bog holds that Niagara reads and XML 1.0 forbids (xmlsrc.Doc.Warnings)
	{"CHECK11", "proxy-link-safety"},
	{"CHECK13", "station-logic:relay-double-source"},
	{"CHECK14", "station-logic:own-output-unlinked"},
	{"CHECK15", "station-logic:sensor-crossed"},
	{"CHECK16", "station-logic:defrost-sibling"},
	{"CHECK17", "station-logic:room-index-mismatch"},
	{"CHECK18", "station-logic:tile-number"},
	{"CHECK19", "station-logic:link-direction"},
	{"CHECK20", "numeric-to-bool-direct"},
}

// stationChecks runs bog-audit in process on the bog and relays its XML, CHECK11 and CHECK13-20 rows, check by check
// in that order; a bog-audit exit 2 (usage) or 3 (environment) is one SKIP row. A bog that cannot be opened or
// parsed is also recorded in u; a bog that holds no component of the module was read.
func (r *report) stationChecks(o options, u *unread) {
	if !u.open(o.bog) {
		r.emit(skip, "station-checks", "the bog could not be read")
		return
	}
	args := []string{o.bog, "--module", o.mod}
	if o.strict {
		args = append(args, "--strict")
	}
	var b bytes.Buffer
	if code := bogaudit.Main(args, cli.Stdio{Out: &b, Err: &b}); code == 2 || code == 3 {
		r.emit(skip, "station-checks", fmt.Sprintf("bog-audit exit %d (usage, an unreadable or malformed bog, or no "+
			"component of the module) — run bog-audit.sh manually", code))
		msg := strings.TrimPrefix(strings.TrimRight(b.String(), "\n"), "bog-audit: ")
		if code == 3 && !strings.HasPrefix(msg, "no components found") {
			*u = append(*u, msg)
		}
		return
	}
	lines := strings.Split(b.String(), "\n")
	for _, c := range stationChecks {
		for _, ln := range lines {
			for _, st := range []string{failed, warn, pass} {
				if p := c.id + "  " + st; strings.HasPrefix(ln, p) {
					r.emit(st, c.check, strings.TrimPrefix(ln, p+"  "))
				}
			}
		}
	}
}
