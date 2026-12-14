package registry

import (
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A profile is a group of tools that --tools lists together (mcp-n4-kit/README.md, "Tool
// profiles"). registry.json names one profile per tool in "profile"; this table is the closed set of
// names, in the order n4_help and the usage text give them.
const (
	// ProfileAll is the default of --tools: every tool, as before profiles existed.
	ProfileAll = "all"
	// WriteProfile holds every write tool; it lists them only with --allow-writes too.
	WriteProfile = "write"
)

// Profile is one tool group.
type Profile struct{ Name, Description string }

var profiles = []Profile{
	{"core", "Session, navigation and generic reads: connect, help, navigate, slots, links, BQL, inventory, files, spy pages, polling, batches, Px views, templates."},
	{"health", "Station health and readiness: health, runtime, licence, commissioning, log, restart, backup and restore facts, snapshots and diffs."},
	{"alarms", "Alarm records, classes, events, alarm health and alarm text checks."},
	{"history", "Histories and what is derived from them: reads, exports, audits, fault rules, totalizers, imports."},
	{"security", "Audit trail, users, security policy and changes that leave no audit record."},
	{"schedules", "Schedules and overrides: kinds, reads and audits."},
	{"drivers", "Driver networks: the whole-station table, MS/TP, poll counters, proxy tuning."},
	{"tags", "Haystack tags and relations: reads, NEQL, semantic export, dictionaries, coverage."},
	{WriteProfile, "Every write tool (dry run, token, journal); needs --allow-writes."},
}

// AlwaysListed are the tools every --tools selection lists: a session cannot start without
// n4_connect, and n4_help is how the rest is found.
var AlwaysListed = []string{"n4_connect", "n4_help"}

// Profiles are the profile names and descriptions, in table order.
func Profiles() []Profile { return slices.Clone(profiles) }

// ProfileDescription is the description of the named profile; false when there is none.
func ProfileDescription(name string) (string, bool) {
	for _, p := range profiles {
		if p.Name == name {
			return p.Description, true
		}
	}
	return "", false
}

// ProfileNames are ProfileAll then every profile name, as an error message lists them.
func ProfileNames() []string {
	names := []string{ProfileAll}
	for _, p := range profiles {
		names = append(names, p.Name)
	}
	return names
}

// CheckProfiles is nil when every name is ProfileAll or a profile; else the error that names the
// first unknown one and the known names.
func CheckProfiles(names []string) error {
	for _, n := range names {
		if _, ok := ProfileDescription(n); !ok && n != ProfileAll {
			return fmt.Errorf("unknown profile %s (known: %s)", pyjson.StrRepr(n), strings.Join(ProfileNames(), ", "))
		}
	}
	return nil
}

// Selected are the tools --tools names lists, in registry order (read tools, then write tools):
// those of the named profiles and AlwaysListed. No names, or ProfileAll among them, selects every
// tool. Whether a write tool is served is the server's (--allow-writes), not this selection's.
func (r *Registry) Selected(names []string) []Tool {
	all := append(append([]Tool{}, r.Read...), r.Write...)
	if len(names) == 0 || slices.Contains(names, ProfileAll) {
		return all
	}
	var out []Tool
	for _, t := range all {
		if slices.Contains(names, t.Profile) || slices.Contains(AlwaysListed, t.Name) {
			out = append(out, t)
		}
	}
	return out
}

// Lookup is the tool of that name, read or write; nil when there is none.
func (r *Registry) Lookup(name string) *Tool {
	for _, list := range [][]Tool{r.Read, r.Write} {
		for i := range list {
			if list[i].Name == name {
				return &list[i]
			}
		}
	}
	return nil
}
