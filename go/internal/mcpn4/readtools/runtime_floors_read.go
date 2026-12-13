package readtools

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// floorDeps reads the manifest dependencies from the module page; reason is why it could not.
func (t *Tools) floorDeps(page string, timeout int) ([]floorDep, string) {
	got, pg, err := t.runtimeSpy(page, timeout)
	if err != nil {
		return nil, "the module page could not be read: " + t.Ctx.Scrub(err.Error())
	}
	if pg == nil {
		return nil, "the module page answered " + strArg(got, "status", "nothing")
	}
	for _, tb := range pg.Tables {
		if !strings.Contains(strings.ToLower(tb.Title), "depend") {
			continue
		}
		name := slices.IndexFunc(tb.Header, func(h string) bool { return slices.Contains([]string{"Module", "Name", "Dependency"}, h) })
		vendor, version := slices.Index(tb.Header, "Vendor"), slices.Index(tb.Header, "Version")
		if name < 0 || version < 0 {
			continue
		}
		var deps []floorDep
		for _, row := range tb.Rows {
			if len(row) == len(tb.Header) {
				d := floorDep{name: row[name], floor: strings.TrimSpace(row[version])}
				if vendor >= 0 {
					d.vendor = row[vendor]
				}
				deps = append(deps, d)
			}
		}
		return deps, ""
	}
	return nil, fmt.Sprintf(floorsNoTable, page)
}

// floorVerdict compares a floor with the installed version of the dependency (the highest of the
// loaded parts named like it: control-rt, or the module name control for any of its parts).
func floorVerdict(d floorDep, installed map[string]string) (string, string) {
	have, ok := "", false
	for part, v := range installed {
		if part == d.name || strings.HasPrefix(part, d.name+"-") {
			if !ok || spy.VersionLess(have, v) {
				have = v
			}
			ok = true
		}
	}
	switch {
	case !ok:
		return "", verdictNotLoad
	case d.floor == "":
		return have, verdictUnpinned
	case spy.VersionLess(have, d.floor):
		return have, verdictBlocked
	case minorOf(d.floor) < minorOf(have):
		return have, verdictLoose
	}
	return have, verdictOK
}

// minorOf is the major and minor of a dotted version as one number to order by (a part that is
// not a number counts as 0).
func minorOf(v string) int {
	f := strings.Split(v, ".")
	num := func(i int) int {
		if i >= len(f) {
			return 0
		}
		n, _ := strconv.Atoi(f[i])
		return n
	}
	return num(0)*100000 + num(1)
}

// moduleOfPart is a part's module name: the part name without its runtime profile suffix
// (LabDash-rt is a part of LabDash), or the name itself.
func moduleOfPart(part string) string {
	for _, prof := range runtimeProfiles {
		if m, ok := strings.CutSuffix(part, "-"+prof); ok {
			return m
		}
	}
	return part
}
