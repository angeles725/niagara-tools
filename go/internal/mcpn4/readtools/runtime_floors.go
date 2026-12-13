package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_station_runtime check_floors (#1275): for each loaded module that is not a Tridium module,
// the floors its manifest declares for the modules it depends on, against the versions the
// station has loaded. The manifest is read from the module's own page under the module manager
// (the link of its row); the layout assumed there is a table titled "Dependencies" whose header
// names the module (Module, Name or Dependency), the vendor and the Version (the floor). No
// station has been read for that page yet: a page without such a table leaves the module
// unchecked, said in the reply.

const (
	floorsMaxPages  = 100 // module pages read in one call
	floorsTridium   = "tridium"
	floorsNoTable   = "the module page holds no Dependencies table with a Module (or Name) and a Version column, so its floors were not read; read it with n4_spy_page path %s"
	floorsNoLink    = "the module manager page has no link to the module's page (a cut or a layout change), so its floors were not read"
	floorsOverCap   = "more than %d module pages: this one was not read"
	floorsNoteUnch  = "%d module(s) unchecked (see unchecked): their floors are not known, never assumed met"
	floorsUnavail   = "the module manager page was not read whole, so no module page can be chosen"
	verdictOK       = "ok"
	verdictBlocked  = "blocked"
	verdictLoose    = "loose"
	verdictUnpinned = "unpinned"
	verdictNotLoad  = "not_loaded"
)

// floorDep is one dependency of a manifest: name, vendor and floor (empty: none declared).
type floorDep struct{ name, vendor, floor string }

// runtimeFloors is the dependency_floors section. parts are the loaded parts (known: the list was
// read whole).
func (t *Tools) runtimeFloors(parts []loadedPart, known bool, timeout int) *pyjson.Object {
	if !known {
		return obj("status", runtimeUnavailable, "note", floorsUnavail)
	}
	installed := map[string]string{}
	var pages []string // custom modules by page, first seen first
	byPage := map[string][]string{}
	var unlinked []string
	modPage := map[string]string{} // module name (the last segment of a page) -> page
	for _, p := range parts {
		installed[p.name] = p.version
		if p.page != "" {
			modPage[p.page[strings.LastIndex(p.page, "/")+1:]] = p.page
		}
	}
	for _, p := range parts {
		// the parts of one module share a page, and the page lists a link for its first part only
		if p.page == "" {
			p.page = modPage[moduleOfPart(p.name)]
		}
		switch {
		case strings.EqualFold(p.vendor, floorsTridium):
		case p.page == "":
			unlinked = append(unlinked, p.name)
		default:
			if _, seen := byPage[p.page]; !seen {
				pages = append(pages, p.page)
			}
			byPage[p.page] = append(byPage[p.page], p.name)
		}
	}
	out := obj("status", runtimeStatusOK)
	var modules, blocked, loose, unpinned, unchecked []any
	for _, name := range unlinked {
		unchecked = append(unchecked, obj("module", name, "reason", floorsNoLink))
	}
	for i, page := range pages {
		module := page[strings.LastIndex(page, "/")+1:]
		if i >= floorsMaxPages {
			unchecked = append(unchecked, obj("module", module, "reason", fmt.Sprintf(floorsOverCap, floorsMaxPages)))
			continue
		}
		deps, reason := t.floorDeps(page, timeout)
		if reason != "" {
			unchecked = append(unchecked, obj("module", module, "page", page, "reason", reason))
			continue
		}
		entries := make([]any, len(deps))
		for j, d := range deps {
			have, verdict := floorVerdict(d, installed)
			entries[j] = obj("name", d.name, "vendor", d.vendor, "floor", nilIfEmpty(d.floor), "installed", nilIfEmpty(have), "verdict", verdict)
			finding := obj("module", module, "dependency", d.name, "floor", d.floor, "installed", have)
			switch verdict {
			case verdictBlocked:
				blocked = append(blocked, finding)
			case verdictLoose:
				loose = append(loose, finding)
			case verdictUnpinned:
				unpinned = append(unpinned, obj("module", module, "dependency", d.name, "installed", nilIfEmpty(have)))
			}
		}
		modules = append(modules, obj("module", module, "page", page, "parts", strs(byPage[page]), "status", runtimeStatusOK, "dependencies", entries))
	}
	out.Set("modules", orEmpty(modules))
	out.Set("blocked", orEmpty(blocked))
	out.Set("loose", orEmpty(loose))
	out.Set("unpinned", orEmpty(unpinned))
	out.Set("unchecked", orEmpty(unchecked))
	if len(unchecked) > 0 {
		out.Set("note", fmt.Sprintf(floorsNoteUnch, len(unchecked)))
	}
	return out
}

func orEmpty(l []any) []any {
	if l == nil {
		return []any{}
	}
	return l
}
