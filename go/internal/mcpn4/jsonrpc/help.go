package jsonrpc

import (
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

// maxCloseNames is how many close names an unknown n4_help tool lists.
const maxCloseNames = 5

// Help is n4_help: the full description and input schema of one tool, as registry.json holds them
// (tools/list sends the short forms). It needs no session and no station request.
func (s *Server) Help(args *pyjson.Object) (*pyjson.Object, error) {
	v, _ := args.Get("tool")
	name, _ := v.(string)
	for _, t := range s.allTools() {
		if t.Name != name {
			continue
		}
		desc, _ := t.Descriptor.Get("description")
		schema, _ := t.Descriptor.Get("inputSchema")
		ann, _ := t.Descriptor.Get("annotations")
		return obj("tool", name, "listed", s.byName[name] != nil, "needs_session", t.NeedsSession,
			"description", desc, "inputSchema", schema, "annotations", ann), nil
	}
	msg := "unknown tool: " + clip(name)
	if close := closeNames(name, s.allTools()); len(close) > 0 {
		msg += "; close names: " + strings.Join(close, ", ")
	}
	return nil, &ToolError{Msg: msg}
}

// allTools are the tools of the registry, read then write, whether or not this server lists them.
func (s *Server) allTools() []registry.Tool {
	return append(append([]registry.Tool{}, s.reg.Read...), s.reg.Write...)
}

// closeNames are the tool names that contain name (ignoring an n4_ prefix) or are within a small
// edit distance of it, nearest first, at most maxCloseNames.
func closeNames(name string, tools []registry.Tool) []string {
	bare := strings.TrimPrefix(strings.ToLower(name), "n4_")
	type scored struct {
		name  string
		score int
	}
	var found []scored
	for _, t := range tools {
		tb := strings.TrimPrefix(t.Name, "n4_")
		switch {
		case bare != "" && strings.Contains(tb, bare):
			found = append(found, scored{t.Name, len(tb) - len(bare)})
		case closeness(bare, tb) >= 0:
			found = append(found, scored{t.Name, 100 + closeness(bare, tb)})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].score < found[j].score })
	var out []string
	for i := 0; i < len(found) && i < maxCloseNames; i++ {
		out = append(out, found[i].name)
	}
	return out
}
