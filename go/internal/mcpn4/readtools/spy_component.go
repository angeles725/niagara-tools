package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// n4_spy_page component (#1278): the spy page of one component, by its absolute slot path, read
// through the same code as a path (same caps, same path rule, same refusals).

// spyTarget is the path to read: the path argument, or the route the component argument builds.
// names are the component's slot names (nil for a path); an error is a refusal before any request.
func spyTarget(args *pyjson.Object) (path string, names []string, component bool, err error) {
	c, has := args.Get("component")
	if !has || c == nil {
		return strArg(args, "path", ""), nil, false, nil
	}
	if strArg(args, "path", "") != "" {
		return "", nil, false, toolError("component and path are exclusive: give one of them")
	}
	path, names, err = spy.ComponentRoute(pyjson.Str(c))
	if err != nil {
		return "", nil, false, toolError("%s", err.Error())
	}
	return path, names, true, nil
}

// spyWalkUp finds, after the page of a component was not found, the deepest ancestor whose page
// loads, and names the first segment below it: one read per name, upwards, at most the depth of
// the component. It sets missing_segment and found_component (null when nothing loaded, with a
// note), listed_by_parent and walk_reads on out. A page it cannot read stops the walk.
func (t *Tools) spyWalkUp(out *pyjson.Object, names []string, maxBytes, timeout int) error {
	reads, stopped := 0, ""
	for k := len(names) - 1; k >= 0 && stopped == ""; k-- {
		got, page, err := t.spyFetch(spy.RouteOf(names[:k]), spy.Limits{MaxRows: 1}, maxBytes, timeout)
		if err != nil {
			return err
		}
		reads++
		switch {
		case page != nil:
			out.Set("missing_segment", names[k])
			out.Set("found_component", "/"+strings.Join(names[:k], "/"))
			out.Set("listed_by_parent", spyListed(page, spy.RouteOf(names[:k+1])))
			out.Set("walk_reads", reads)
			return nil
		case strArg(got, "status", spyNotFound) != spyNotFound:
			stopped = strArg(got, "status", "")
		}
	}
	out.Set("missing_segment", nil)
	out.Set("found_component", nil)
	out.Set("walk_reads", reads)
	if stopped != "" {
		out.Set("note", "the walk up stopped at a page the station answered "+stopped+", so no missing segment is named")
	} else {
		out.Set("note", "no page of the component's ancestors loaded, the station root included, so no missing segment is named")
	}
	return nil
}

// spyListed reports whether the loaded page links to the route.
func spyListed(page *spy.Page, route string) bool {
	for _, l := range page.Links {
		if l.Path == route {
			return true
		}
	}
	return false
}
