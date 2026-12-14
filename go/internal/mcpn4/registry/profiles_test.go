package registry_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

func TestEveryToolBelongsToOneKnownProfileAndEveryProfileHasTools(t *testing.T) {
	t.Parallel()
	used := map[string]int{}
	for _, tool := range allTools() {
		if _, ok := registry.ProfileDescription(tool.Profile); !ok {
			t.Errorf("%s: profile %q is not in the profile table", tool.Name, tool.Profile)
		}
		used[tool.Profile]++
	}
	for _, p := range registry.Profiles() {
		if used[p.Name] == 0 {
			t.Errorf("profile %s holds no tool", p.Name)
		}
		if p.Description == "" || strings.HasPrefix(p.Name, "all") {
			t.Errorf("profile %q: description %q", p.Name, p.Description)
		}
	}
	for _, tool := range registry.Default().Write {
		if tool.Profile != registry.WriteProfile {
			t.Errorf("write tool %s is in profile %s, want %s", tool.Name, tool.Profile, registry.WriteProfile)
		}
	}
	for _, tool := range registry.Default().Read {
		if tool.Profile == registry.WriteProfile {
			t.Errorf("read tool %s is in the write profile", tool.Name)
		}
	}
	for _, name := range registry.AlwaysListed {
		if tool(t, name).Profile != "core" {
			t.Errorf("%s is always listed and belongs to core, not %s", name, tool(t, name).Profile)
		}
	}
}

func TestCheckProfilesAcceptsKnownNamesAndAllAndRefusesTheRest(t *testing.T) {
	t.Parallel()
	for _, ok := range [][]string{{"all"}, {"core"}, {"core", "health", "write"}, {"all", "core"}} {
		if err := registry.CheckProfiles(ok); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	for _, bad := range [][]string{{"nope"}, {"core", "Health"}, {""}, {"core", ""}} {
		err := registry.CheckProfiles(bad)
		if err == nil || !strings.Contains(err.Error(), "unknown profile") || !strings.Contains(err.Error(), "core") {
			t.Errorf("%v: err = %v, want unknown profile and the known names", bad, err)
		}
	}
}

func TestSelectedToolsKeepRegistryOrderAndAlwaysIncludeConnectAndHelp(t *testing.T) {
	t.Parallel()
	r := registry.Default()
	if got := r.Selected(nil); len(got) != len(r.Read)+len(r.Write) {
		t.Errorf("no profile selects %d tools, want all %d", len(got), len(r.Read)+len(r.Write))
	}
	got := r.Selected([]string{"alarms"})
	names := toolNamesOf(got)
	for _, want := range []string{"n4_connect", "n4_help", "n4_read_alarms", "n4_alarm_health"} {
		if !slices.Contains(names, want) {
			t.Errorf("--tools alarms lacks %s: %v", want, names)
		}
	}
	for _, tl := range got {
		if tl.Profile != "alarms" && !slices.Contains(registry.AlwaysListed, tl.Name) {
			t.Errorf("--tools alarms selects %s of profile %s", tl.Name, tl.Profile)
		}
	}
	if !slices.IsSorted(indexes(r, names)) {
		t.Errorf("selected tools are not in registry order: %v", names)
	}
	if all := r.Selected([]string{"core", "all"}); len(all) != len(r.Read)+len(r.Write) {
		t.Errorf("all among the profiles selects %d tools", len(all))
	}
}

func toolNamesOf(tools []registry.Tool) []string {
	var out []string
	for _, tl := range tools {
		out = append(out, tl.Name)
	}
	return out
}

func indexes(r *registry.Registry, names []string) []int {
	order := toolNamesOf(append(append([]registry.Tool{}, r.Read...), r.Write...))
	var out []int
	for _, n := range names {
		out = append(out, slices.Index(order, n))
	}
	return out
}

func TestParseRefusesAToolWithoutAKnownProfile(t *testing.T) {
	t.Parallel()
	doc := `{"server": {"name": "x", "version": "1", "protocol_versions": ["v"]}, "cli": {"usage": "u", "help": "h"},
	 "read_tools": [{"name": "a", "description": "d", "short_description": "s", "inputSchema": {}, "annotations": {},
	 "needs_session": true%s}], "write_tools": []}`
	for name, extra := range map[string]string{"missing": "", "unknown": `, "profile": "zzz"`} {
		if _, err := registry.Parse([]byte(strings.Replace(doc, "%s", extra, 1))); err == nil ||
			!strings.Contains(err.Error(), "profile") {
			t.Errorf("%s profile: err = %v", name, err)
		}
	}
	if _, err := registry.Parse([]byte(strings.Replace(doc, "%s", `, "profile": "core"`, 1))); err != nil {
		t.Errorf("a known profile: %v", err)
	}
}
