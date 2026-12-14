package jsonrpc

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

// SetProfiles limits the listed and served tools to those of the named profiles (--tools) plus
// registry.AlwaysListed; no names, or "all", lists every tool. A write tool is listed only when its
// profile is selected and EnableWrites was called. The names were checked by the caller
// (registry.CheckProfiles).
func (s *Server) SetProfiles(names []string) {
	s.profiles = append([]string(nil), names...)
	s.rebuild()
}

// rebuild sets the listed tools: the registry's selection for s.profiles, without the write tools
// of a server that lacks --allow-writes.
func (s *Server) rebuild() {
	s.tools = nil
	s.byName = map[string]*registry.Tool{}
	for _, t := range s.reg.Selected(s.profiles) {
		if !s.writeNames[t.Name] || s.writes {
			s.tools = append(s.tools, t)
		}
	}
	for i := range s.tools {
		s.byName[s.tools[i].Name] = &s.tools[i]
	}
}

// notEnabled is the refusal text of a registry tool this server does not list because of --tools;
// "" for a name that is no tool at all.
func (s *Server) notEnabled(name string) string {
	t := s.reg.Lookup(name)
	if t == nil {
		return ""
	}
	return fmt.Sprintf("tool %s is not enabled: it is in profile %s and this server was started with --tools %s "+
		"(n4_help lists the profiles)", name, t.Profile, strings.Join(s.profiles, ","))
}
