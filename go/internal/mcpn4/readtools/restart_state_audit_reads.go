package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of n4_restart_state_audit: the objects of each class by BQL, and one link scan.

// rsaRun is one audit.
type rsaRun struct {
	t        *Tools
	objects  map[string][]*pyjson.Object // the rows of each class, with their "type"
	links    []link
	targets  *linkTargets
	linksErr string
	outside  int // links whose source the scan did not load
	findings []*pyjson.Object
}

// read is the class view: its count and restart class, or not_checked with the reason when no type was read.
// A value of an edge input that is neither true nor false is counted in unjudged.
func (r *rsaRun) read(scope string, c rsaClass) (*pyjson.Object, error) {
	u, err := r.t.typedUnion(scope, c.types, append(append([]string{}, c.edge...), c.slots...)...)
	if err != nil {
		return nil, err
	}
	if u.all(c.types) {
		return obj("status", notChecked, "reason", u.reason, "count", nil, "types", strs(c.types), "restart", c.restart), nil
	}
	r.objects[c.name] = u.rows
	unjudged := 0
	for _, row := range u.rows {
		for _, slot := range c.edge {
			if _, ok := rsaBool(cellText(row, slot)); !ok {
				unjudged++
			}
		}
		if len(c.slots) > 0 {
			if _, ok := parseDuration(cellText(row, c.slots[0])); !ok {
				unjudged++
			}
		}
	}
	out := obj("status", "ok", "count", len(u.rows), "types", strs(c.types), "restart", c.restart)
	if len(c.edge) > 0 || len(c.slots) > 0 {
		out.Set("unjudged", unjudged)
	}
	if len(u.failed) > 0 {
		out.Set("status", "partial")
		out.Set("not_checked_types", u.failed)
	}
	return out, nil
}

// rsaBool reads the text of a StatusBoolean ("true {ok}") or a boolean.
func rsaBool(text string) (value, ok bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	switch {
	case strings.HasPrefix(text, "true"):
		return true, true
	case strings.HasPrefix(text, "false"):
		return false, true
	}
	return false, false
}

// scan reads the links of the scope once; a failed scan leaves checks a, b and d unmade.
func (r *rsaRun) scan(scope string) error {
	nodes, links, err := r.t.scanOrd(scope, rsaLinkDepth)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return fatal
		}
		r.linksErr = pyjson.Str(lookup(section, "error"))
		return nil
	}
	r.links, r.targets = links, r.t.newLinkTargets(nodes)
	for _, l := range links {
		if l.sourcePath == nil {
			r.outside++
		}
	}
	return nil
}

// linkView is the link_scan item.
func (r *rsaRun) linkView() *pyjson.Object {
	if r.linksErr != "" {
		return obj("status", notChecked, "reason", r.linksErr)
	}
	return obj("status", "ok", "links", len(r.links), "unresolved_source", r.outside)
}
