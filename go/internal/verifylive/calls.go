package verifylive

import (
	"encoding/json"
	"path"
	"strings"
)

// call is one request of the calls file; label ties its reply back to the check that asked. Every tool here is a read
// tool of the mcp-n4 registry (read_tools): a call never sets "write", so n4call never runs one as a write.
type call struct {
	label, tool string
	args        map[string]any
}

const typePages = "sysManagers/registryManager/types/"

// plan is what the run checks: the parts to find, the components to read and the log to look at.
type plan struct {
	module, version, window string
	parts                   []part
	comps                   []component
	cats                    []string
}

func (c call) line() string {
	b, _ := json.Marshal(map[string]any{"tool": c.tool, "args": c.args})
	return string(b)
}

func (p *plan) typeSpecs() (specs []string) {
	for _, pt := range p.parts {
		for _, t := range pt.types {
			if pt.stationLoads() {
				specs = append(specs, pt.module+":"+t)
			}
		}
	}
	return specs
}

// calls are the reads, in the order of the checks: runtime (the loaded modules), one type page per declared type, one
// read of the slots of each component (and one typed read of its parent when a type is declared), then the log.
func (p *plan) calls() []call {
	out := []call{{"runtime", "n4_station_runtime", map[string]any{"max_rows": 5000}}}
	for _, s := range p.typeSpecs() {
		out = append(out, call{"type:" + s, "n4_spy_page", map[string]any{"path": typePages + s}})
	}
	for _, c := range p.comps {
		args := map[string]any{"ord": ord(c.Ord)}
		if len(c.Slots) > 0 {
			args["slots"] = c.Slots
		}
		out = append(out, call{"comp:" + c.Ord, "n4_read_slots", args})
		if c.Type != "" {
			parent := path.Dir(c.Ord)
			typed := map[string]any{"ord": ord(parent), "types": []string{c.Type}}
			out = append(out, call{"kind:" + c.Ord, "n4_navigate", typed})
		}
	}
	return append(out, call{"log", "n4_log_summary", map[string]any{"window": p.window, "top": 100}})
}

func (p *plan) logCategories() []string {
	if len(p.cats) > 0 {
		return p.cats
	}
	return []string{p.module}
}

// matches is true for a logger that is the category or one of its children (category.child).
func matches(logger string, cats []string) bool {
	for _, c := range cats {
		if logger == c || strings.HasPrefix(logger, c+".") {
			return true
		}
	}
	return false
}
