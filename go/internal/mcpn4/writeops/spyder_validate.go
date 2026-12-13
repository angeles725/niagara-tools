package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// spyderValidate is the Spyder action that validates the station's program without compiling or
// downloading it: BBacnetSpyder.validate(BSpyderValidationParameters) returns the ORD of a
// BValidationJob (BSpyderValidateUtility.doValidate; niagara-research decompiled
// honeywellBacnetSpyder and honeywellSpyderTool, retro R4 delta R5, issue #886). The struct has
// two booleans, generateWarnings (default true) and updateLogger (default false); the plan sends
// those defaults and takes no arg. The job loads the ControlProgram itself and refuses while a
// download or upload of the same device is in progress (BUtilityClass.isDownloadOrUploadInProgress).
const (
	spyderValidate   = "validate"
	validateParams   = "honeywellSpyderTool:SpyderValidationParameters"
	msgValidate      = "no inverse: validate runs the station's validation of the Spyder's program (a ValidationJob that loads the ControlProgram); nothing reaches the controller and the program is not compiled. The read-back waits for the job and returns its log and the Spyder's validateStatus, compileStatusFlag and deviceStatus"
	msgBatchDownload = "; batchDownload is not offered: it returns no job (a void action) so there is nothing to read back, and unlike spyderDownload it skips the download-in-progress and pre-download model checks (BBacnetSpyder.doBatchDownload); use spyderDownload"
)

// spyderValidatePlan plans validate (no arg) on a BacnetSpyder.
func spyderValidatePlan(ordText string, h any, nodes, args *pyjson.Object) (*plan.Planned, error) {
	if t := rootType(nodes); t != spyderType {
		return nil, plan.ToolError("action 'validate' needs a " + spyderType + ", got " + pyjson.StrRepr(t) + " at " + ordText)
	}
	if _, has := args.Get("arg"); has {
		return nil, plan.ToolError("action 'validate' takes no arg")
	}
	flag := func(name, v string) any { return obj("nm", "p", "n", name, "t", "baja:Boolean", "v", v) }
	b := obj("nm", "p", "t", validateParams, "s", []any{flag("generateWarnings", "true"), flag("updateLogger", "false")})
	targets := pyjson.NewObject()
	targets.Set(ordText, h)
	return &plan.Planned{Ops: []any{invokeOp(obj("h", h, "a", spyderValidate, "b", b))}, Inverse: []any{},
		Targets: targets, Notes: []any{msgValidate}, Data: downloadData{action: spyderValidate}}, nil
}

// validateSlots are the Spyder slots a validation leaves, in the order the read-back reports them.
var validateSlots = []string{"validateStatus", "compileStatusFlag", "deviceStatus"}

// validateState adds spyder_state (the slots above, as the station gives them) to a validate
// read-back; a read that fails is spyder_state_error, never a guessed value.
func validateState(c plan.Client, p *plan.Planned, action string, observed *pyjson.Object) {
	if action != spyderValidate || len(p.Targets.Keys()) == 0 {
		return
	}
	nodes, err := c.LoadTree(p.Targets.Keys()[0], 1, box.LoadOptions{})
	if err != nil {
		observed.Set("spyder_state_error", err.Error())
		return
	}
	state := pyjson.NewObject()
	for _, slot := range validateSlots {
		if v := box.ChildValue(box.Children(nodes, ""), slot, nil); v != nil {
			state.Set(slot, pyjson.Str(v))
		}
	}
	observed.Set("spyder_state", state)
}
