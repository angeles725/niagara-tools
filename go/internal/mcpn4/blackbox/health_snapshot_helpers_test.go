package blackbox

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// hsRig is the health rig with the pages n4_health_snapshot reads (the engine pages, the JMX page,
// a sysInfo page whose station has been up 1000 s) and its server keeping files under a state dir.
func hsRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	state := filepath.Join(t.TempDir(), "state")
	r, sv := shxHealthRigWith(t, func(o *Options) { o.StateDir = state })
	r.StateDir = state
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: engSummary()})
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: engHogsPage(engHogRows...)})
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: pfJmxPage("2097152")})
	shxServeSpy(sv, licPath, boxstation.SpyPage{Body: licRecorded(t)})
	hsUptime(sv, 1000)
	return r, sv
}

// hsUptime serves a sysInfo page of a station that booted secs seconds before the page was made.
func hsUptime(sv *boxstation.Servlets, secs int) {
	shxServeSpy(sv, "sysInfo", boxstation.SpyPage{Body: []byte(fmt.Sprintf("<html><body><table><tr><th colspan='2'>Performance</th></tr>"+
		"<tr><td>bootTicks</td><td>5000000</td></tr><tr><td>currentTicks</td><td>%d</td></tr></table></body></html>", 5000000+secs*1000))})
}

// hsEngine serves the engine summary page with each old text of swaps replaced by its new one.
func hsEngine(sv *boxstation.Servlets, swaps ...string) {
	page := string(engSummary())
	for i := 0; i < len(swaps); i += 2 {
		page = strings.Replace(page, swaps[i], swaps[i+1], 1)
	}
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: []byte(page)})
}

// hsSnap takes the snapshot called name with the given extra arguments.
func hsSnap(r *Rig, name string, args Args) map[string]any {
	r.T.Helper()
	if args == nil {
		args = Args{}
	}
	args["name"] = name
	return r.Srv.OK("n4_health_snapshot", args)
}

// hsChanged is the changed items of a diff keyed by the number's key.
func hsChanged(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	got := map[string]map[string]any{}
	items, _ := out["changed"].([]any)
	for _, it := range items {
		m := it.(map[string]any)
		got[m["key"].(string)] = m
	}
	return got
}
