package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// spyNotFetched is the status of a costly page read without allow_costly: nothing was sent.
const spyNotFetched = "not_fetched"

// spyCostlyGate is the reply of a costly page asked for without allow_costly (status not_fetched,
// nothing sent), or nil when the page may be read. n4_spy_page alone is gated: the readers that
// name their own pages (n4_station_health, n4_station_runtime) call spyFetch directly.
func spyCostlyGate(path string, args *pyjson.Object) (*pyjson.Object, error) {
	clean, err := spy.CleanPath(path)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	c := spy.CostlyOf(clean)
	if c == nil || boolArg(args, "allow_costly", false) {
		return nil, nil
	}
	return obj("path", clean, "status", spyNotFetched, "kind", spy.KindCostly, "reason", fmt.Sprintf(
		"this page costs the station: it %s (%s); max_rows and max_bytes cut the reply, they do not bound that work. "+
			"Nothing was sent; pass allow_costly=true to read it", c.Why, c.Source)), nil
}

// spyLayoutNote says which layout of actions the station's version has, from the version the
// session already holds (no request): the note is "version not known" when the session has none.
func spyLayoutNote(version string) string {
	switch {
	case version == "":
		return "version not known"
	case versionMatches(version, "4.14"):
		return "4.14: state-changing links are refused and listed in links_refused; the page's actions list stays empty"
	case versionMatches(version, "4.15"):
		return "4.15: the forms of the page are listed in actions (named, never sent)"
	}
	return "station " + strings.TrimSpace(version) + ": the action layout was read on 4.14 (links, in links_refused) and 4.15 (forms, in actions); read both"
}
