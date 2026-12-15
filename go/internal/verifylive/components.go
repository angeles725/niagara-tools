package verifylive

import (
	"fmt"
	"sort"
	"strings"
)

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// componentRows: each declared component exists, holds its slots and, when a type is declared, has that type.
func (p *plan) componentRows(rep map[string]reply) []result {
	if len(p.comps) == 0 {
		return []result{{skip, "components", "none declared (give --spec FILE with components)"}}
	}
	var rows []result
	for _, c := range p.comps {
		var bad []string
		r := rep["comp:"+c.Ord]
		if r.err != "" {
			bad = append(bad, r.err)
		} else if nf, _ := r.result["slots_not_found"].([]any); len(nf) > 0 {
			bad = append(bad, slotsMissing(nf))
		}
		if c.Type != "" && r.err == "" {
			if msg := p.typeProblem(c, rep["kind:"+c.Ord]); msg != "" {
				bad = append(bad, msg)
			}
		}
		if len(bad) > 0 {
			rows = append(rows, result{fail, "components", c.Ord + ": " + strings.Join(bad, "; ")})
			continue
		}
		rows = append(rows, result{pass, "components", c.Ord + " " + holds(c)})
	}
	return rows
}

func holds(c component) string {
	what := "exists"
	if n := len(c.Slots); n > 0 {
		what = fmt.Sprintf("has its %d slots", n)
		if n == 1 {
			what = "has its 1 slot"
		}
	}
	if c.Type != "" {
		return what + " and type " + c.Type
	}
	return what
}

func slotsMissing(nf []any) string {
	names := make([]string, len(nf))
	for i, n := range nf {
		names[i], _ = n.(string)
	}
	if len(names) == 1 {
		return "slot " + names[0] + " not found"
	}
	return "slots " + strings.Join(names, ", ") + " not found"
}

// typeProblem: the parent's typed read lists the component, matched, under its own name.
func (p *plan) typeProblem(c component, r reply) string {
	if r.err != "" {
		return "its type could not be read: " + r.err
	}
	kids, _ := r.result["children"].([]any)
	name := c.Ord[strings.LastIndex(c.Ord, "/")+1:]
	for _, k := range kids {
		if e, ok := k.(map[string]any); ok && e["name"] == name && e["matched"] != false {
			return ""
		}
	}
	return "not of type " + c.Type
}
