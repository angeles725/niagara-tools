package registry_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

// listBudgets are the most bytes one tools/list reply may take, per selection: "all" is the
// default (read-only), "all+writes" every tool with --allow-writes, a profile name is
// --allow-writes --tools <profile> (n4_connect and n4_help included). The reply is what a harness
// sends to the model with every request, so it must not grow back silently: a new tool or a longer
// description that passes a budget fails here. Raise a budget only with the new size in the commit
// message, after trying a shorter short_description. Measured when #1543 landed (each budget is
// about 5 % above it): all 77,150, all+writes 123,805, core 14,804, health 18,472, alarms 7,149,
// history 22,026, security 7,096, schedules 3,497, drivers 4,920, tags 7,642, write 47,863; the
// full text sent before was 391,744 bytes with every tool.
var listBudgets = map[string]int{
	"all":        80_000,
	"all+writes": 130_000,
	"core":       15_500,
	"health":     19_500,
	"alarms":     7_500,
	"history":    23_000,
	"security":   7_500,
	"schedules":  3_700,
	"drivers":    5_200,
	"tags":       8_000,
	"write":      50_500,
}

// toolsListBytes is the size of the tools/list reply of a server started with those options.
func toolsListBytes(t *testing.T, writes bool, profiles ...string) int {
	t.Helper()
	s := jsonrpc.New(registry.Default())
	if writes {
		s.EnableWrites()
	}
	s.SetProfiles(profiles)
	reply, ok := s.HandleLine([]byte(`{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}`))
	if !ok {
		t.Fatal("no tools/list reply")
	}
	return len(reply)
}

// fullListBytes is what tools/list weighed before the short form: every descriptor in full, the
// write tools too when writes is set.
func fullListBytes(t *testing.T, writes bool) int {
	t.Helper()
	r := registry.Default()
	tools := r.Read
	if writes {
		tools = allTools()
	}
	var list []any
	for _, tool := range tools {
		list = append(list, tool.Descriptor)
	}
	res := pyjson.NewObject()
	res.Set("tools", list)
	out, err := pyjson.Marshal(res, pyjson.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return len(out)
}

func TestToolsListStaysWithinItsSizeBudgets(t *testing.T) {
	t.Parallel()
	got := map[string]int{"all": toolsListBytes(t, false), "all+writes": toolsListBytes(t, true)}
	for _, p := range registry.Profiles() {
		got[p.Name] = toolsListBytes(t, true, p.Name)
	}
	var names []string
	for name := range got {
		names = append(names, name)
	}
	sort.Strings(names)
	var report strings.Builder
	for _, name := range names {
		budget, ok := listBudgets[name]
		if !ok {
			t.Errorf("selection %q has no budget in listBudgets", name)
			continue
		}
		report.WriteString("\n  " + name + ": " + itoa(got[name]) + " bytes (budget " + itoa(budget) + ")")
		if got[name] > budget {
			t.Errorf("tools/list for %s is %d bytes, over its budget of %d: shorten a short_description or a schema, "+
				"or raise the budget in listBudgets and say why", name, got[name], budget)
		}
	}
	for name := range listBudgets {
		if _, ok := got[name]; !ok {
			t.Errorf("listBudgets names %q, which is no selection", name)
		}
	}
	for _, writes := range []bool{false, true} {
		key, now := "all", got["all"]
		if writes {
			key, now = "all+writes", got["all+writes"]
		}
		full := fullListBytes(t, writes)
		t.Logf("%s: %d bytes of full descriptors before the short form, %d now (%d %% less)", key, full, now, 100-100*now/full)
		if now*3 > full {
			t.Errorf("tools/list for %s is %d bytes, more than a third of the full text (%d)", key, now, full)
		}
	}
	t.Logf("tools/list bytes per selection:%s", report.String())
}

func itoa(n int) string { return strings.TrimSpace(pyjson.Repr(n)) }
