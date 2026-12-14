package jsonrpc

import (
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

func listedNames(t *testing.T, s *Server) []string {
	t.Helper()
	var names []string
	for _, item := range callList(t, s) {
		name, _ := item.(*pyjson.Object).Get("name")
		names = append(names, name.(string))
	}
	return names
}

func TestSetProfilesLimitsWhatToolsListSendsAndWhatCanBeCalled(t *testing.T) {
	t.Parallel()
	s := newHelpServer()
	s.SetProfiles([]string{"alarms"})
	names := listedNames(t, s)
	if !slices.Contains(names, "n4_read_alarms") || !slices.Contains(names, "n4_connect") ||
		!slices.Contains(names, "n4_help") || slices.Contains(names, "n4_station_health") {
		t.Errorf("--tools alarms lists %v", names)
	}
	line := `{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "n4_station_health", "arguments": {}}}`
	got := handle(t, s, line)
	for _, want := range []string{`"error"`, "n4_station_health", "profile health", "--tools alarms", "n4_help"} {
		if !strings.Contains(got, want) {
			t.Errorf("calling a tool outside the profiles: %s lacks %q", got, want)
		}
	}
}

func TestDefaultProfilesListEverythingAsBefore(t *testing.T) {
	t.Parallel()
	s := newHelpServer()
	if got, want := len(listedNames(t, s)), len(registry.Default().Read); got != want {
		t.Errorf("default lists %d tools, want %d", got, want)
	}
	s.SetProfiles([]string{"all"})
	if got, want := len(listedNames(t, s)), len(registry.Default().Read); got != want {
		t.Errorf("--tools all lists %d tools, want %d", got, want)
	}
}

func TestWriteToolsNeedBothAllowWritesAndTheWriteProfile(t *testing.T) {
	t.Parallel()
	write := registry.Default().Write[0].Name
	s := newHelpServer()
	s.SetProfiles([]string{"core", "write"})
	if slices.Contains(listedNames(t, s), write) {
		t.Errorf("the write profile lists %s without --allow-writes", write)
	}
	s.EnableWrites()
	if !slices.Contains(listedNames(t, s), write) {
		t.Errorf("--allow-writes with the write profile does not list %s", write)
	}
	s = newHelpServer()
	s.EnableWrites()
	s.SetProfiles([]string{"core"})
	if slices.Contains(listedNames(t, s), write) {
		t.Errorf("--tools core with --allow-writes lists %s", write)
	}
	line := `{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "` + write + `", "arguments": {}}}`
	if got := handle(t, s, line); !strings.Contains(got, "--tools core") || !strings.Contains(got, "profile write") {
		t.Errorf("a write tool outside the profiles: %s", got)
	}
}

func TestNHelpWithNoToolListsTheProfilesAndTheirTools(t *testing.T) {
	t.Parallel()
	s := newHelpServer()
	s.SetProfiles([]string{"alarms"})
	res := callTool(t, s, "n4_help", `{}`)
	if _, isErr := res.Get("isError"); isErr {
		t.Fatalf("n4_help without a tool failed: %v", res)
	}
	sc, _ := res.Get("structuredContent")
	out := sc.(*pyjson.Object)
	profiles, _ := out.Get("profiles")
	byName := map[string]*pyjson.Object{}
	for _, p := range profiles.([]any) {
		o := p.(*pyjson.Object)
		name, _ := o.Get("name")
		byName[name.(string)] = o
	}
	for _, p := range registry.Profiles() {
		o := byName[p.Name]
		if o == nil {
			t.Errorf("profile %s is not listed", p.Name)
			continue
		}
		if d, _ := o.Get("description"); d != p.Description {
			t.Errorf("%s: description = %v", p.Name, d)
		}
		tools, _ := o.Get("tools")
		if len(tools.([]any)) == 0 {
			t.Errorf("%s lists no tools", p.Name)
		}
	}
	if e, _ := byName["alarms"].Get("enabled"); e != true {
		t.Errorf("alarms enabled = %v", e)
	}
	if e, _ := byName["health"].Get("enabled"); e != false {
		t.Errorf("health enabled = %v", e)
	}
	if e, _ := byName["write"].Get("enabled"); e != false {
		t.Errorf("write enabled = %v on a server without writes", e)
	}
	if sel, _ := out.Get("selected"); !slices.Equal(anyStrings(sel), []string{"alarms"}) {
		t.Errorf("selected = %v", sel)
	}
}

func anyStrings(v any) []string {
	var out []string
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func TestNHelpOfAToolNamesItsProfile(t *testing.T) {
	t.Parallel()
	res := callTool(t, newHelpServer(), "n4_help", `{"tool": "n4_read_alarms"}`)
	sc, _ := res.Get("structuredContent")
	if got, _ := sc.(*pyjson.Object).Get("profile"); got != "alarms" {
		t.Errorf("profile = %v", got)
	}
}
