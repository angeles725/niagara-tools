package blackbox

// The rows the engine manager's summary page prints beside the scan figures: suspended, and under "Actions" the
// component and action the engine is running (#1194). Read on a 4.15.6.20 station, where an idle engine prints
// suspended false and the word null for both; a busy one names them.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestStationHealthEngineReportsSuspendedAndTheCurrentAction(t *testing.T) {
	t.Parallel()
	r, _ := engRig(t)
	e := engSection(t, r, Args{})
	scan := e["scan"].(map[string]any)
	if scan["suspended"] != false {
		t.Errorf("suspended = %v", scan["suspended"])
	}
	want := map[string]any{"component": nil, "action": nil}
	if !reflect.DeepEqual(e["current"], want) {
		t.Errorf("current = %v, want %v", e["current"], want)
	}
}

func TestStationHealthEngineNamesTheComponentAndActionTheEngineRuns(t *testing.T) {
	t.Parallel()
	r, sv := shxHealthRig(t)
	page := strings.Replace(string(engSummary()), engProp("currentComponent", "null")+engProp("currentAction", "null"),
		engProp("currentComponent", "/Drivers/Net1/Dev1")+engProp("currentAction", "ping"), 1)
	page = strings.Replace(page, engProp("suspended", "false"), engProp("suspended", "true"), 1)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: []byte(page)})
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: engHogsPage(engHogRows...)})
	e := engSection(t, r, Args{})
	cur := e["current"].(map[string]any)
	if e["scan"].(map[string]any)["suspended"] != true || cur["component"] != "/Drivers/Net1/Dev1" || cur["action"] != "ping" {
		t.Errorf("scan %v, current %v", e["scan"], cur)
	}
}

func TestStationHealthEngineLeavesSuspendedAndCurrentNullWithANoteWhenTheRowsAreMissing(t *testing.T) {
	t.Parallel()
	r, sv := shxHealthRig(t)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: engSummary("suspended", "currentComponent", "currentAction")})
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: engHogsPage(engHogRows...)})
	e := engSection(t, r, Args{})
	scan, cur := e["scan"].(map[string]any), e["current"].(map[string]any)
	if scan["suspended"] != nil || scan["suspended_note"] == nil || cur["component"] != nil || cur["component_note"] == nil ||
		cur["action"] != nil || cur["action_note"] == nil {
		t.Errorf("scan %v, current %v", scan, cur)
	}
}
