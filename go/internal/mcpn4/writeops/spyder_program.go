package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// SpyderProgram is n4_spyder_program (#817, retro mcpn4-spyder-commissioning-over-box delta 2): the
// recipe proven live on three PUB1012S as one plan and one token. Set the objectName of each named
// BACnet object of the loaded program (a set op each, plan.ops), compile it (the last of plan.ops)
// and, when download is given, spyderDownload it (plan.follow_up, run only after the compile job
// ended in success). The tool never renames a BacnetNIFolder object slot: live that made the
// compiler fail with its message lost. It reuses the compile and spyderDownload plans and read-backs
// of n4_invoke_action. The retro's server-side copy and delete steps are not part of this tool.
var SpyderProgram = plan.Impl{ScopeOrds: ordArg, PlanWith: programPlan, Run: programRun, Readback: programReadback}

const (
	programMax    = 50
	msgNeedsLoad  = "the Spyder's ControlProgram is not loaded: run n4_invoke_action loadControlProgram on %s and repeat the call"
	msgNoRename   = "object_names items take only slot and name: this tool never renames a BacnetNIFolder slot (live, that made the compiler fail with its message lost); it sets the object's objectName"
	msgProgram    = "one token covers the objectName sets, the compile and the download: the compile job must end in success before the download is sent, and a failed compile sends nothing more. The tool never renames a BacnetNIFolder slot"
	msgProgramDl  = "no inverse: spyderDownload writes the station's program into the controller and restarts the controller, which stops controlling until the download ends (about 2 min on MS/TP); the inverse restores the objectNames in the station only, and a download already sent is not undone"
	msgNoDownload = "no download was requested: the compiled program stays in the station and nothing reaches the controller"
)

// objectSet is one objectName to set: the slot, its handle, the name it holds and the one it gets.
type objectSet struct {
	slot, ord, from, to string
	h                   any
}

// programData is what the run and the read-back need; Run fills the compile and download fields.
type programData struct {
	spyder, folder string
	sets           []objectSet
	download       string
	w              *plan.State
	compileReply   any
	downloadReply  any
	sent           bool
	stopped        string
}

func programPlan(c plan.Client, args *pyjson.Object, w *plan.State, _ *session.Session) (*plan.Planned, error) {
	ordText := str(args, "ord")
	h, nodes, err := plan.Handle(c, ordText, 2)
	if err != nil {
		return nil, err
	}
	if t := rootType(nodes); t != spyderType {
		return nil, plan.ToolError("n4_spyder_program needs a " + spyderType + ", got " + pyjson.StrRepr(t) + " at " + ordText)
	}
	download := ""
	if v, given := args.Get("download"); given && v != nil {
		if download, _ = v.(string); download != "full" && download != "quick" {
			return nil, plan.ToolError("download must be full or quick, got " + pyjson.Repr(v))
		}
	}
	d := &programData{spyder: ordText, download: download, w: w}
	if v, _ := args.Get("object_names"); v == nil && download == "" {
		return nil, plan.ToolError("nothing to do: give object_names, download or both (compile alone is n4_invoke_action compile)")
	}
	if d.folder, err = objectFolder(c, ordText, nodes); err != nil {
		return nil, err
	}
	if err := d.planSets(c, args); err != nil {
		return nil, err
	}
	ops, inverse, undoes := []any{}, []any{}, []int{}
	for i, s := range d.sets {
		ops = append(ops, setOp(s.h, "objectName", plan.ToBSON("baja:String", s.to)))
		inverse = append([]any{setOp(s.h, "objectName", plan.ToBSON("baja:String", d.sets[i].from))}, inverse...)
		undoes = append([]int{i}, undoes...)
	}
	targets := pyjson.NewObject()
	targets.Set(ordText, h) // first: the failure detail of the jobs reads the Spyder from it
	for _, s := range d.sets {
		targets.Set(s.ord, s.h) // n4_rollback finds the component of each inverse op here
	}
	ops = append(ops, invokeOp(obj("h", h, "a", spyderCompile, "b", obj("nm", "p", "t", "baja:Boolean", "v", "true"))))
	p := &plan.Planned{Ops: ops, Inverse: inverse, Undoes: undoes, Targets: targets, Data: d, Writes: len(ops),
		Notes: []any{msgProgram, msgCompile, msgNoDownload}}
	if download != "" {
		p.Keys, p.Writes = obj("follow_up", []any{obj("op", "invoke", "action", spyderDownload, "arg", download)}), len(ops)+1
		p.Notes = []any{msgProgram, msgCompile, msgProgramDl}
	}
	if err := w.CheckRoom(p.Writes, "this program"); err != nil {
		return nil, err
	}
	return p, nil
}

// objectFolder is the ORD of the program's BacnetNIFolder: directly under the ControlProgram or
// under its SpyderApplicationLogic (the live notes name both); never a guess between the two.
func objectFolder(c plan.Client, spyder string, nodes *pyjson.Object) (string, error) {
	if box.Node(nodes, "ControlProgram") == nil {
		return "", plan.ToolError(strings.Replace(msgNeedsLoad, "%s", spyder, 1))
	}
	program := spyder + "/ControlProgram"
	_, tree, err := plan.Handle(c, program, 2)
	if err != nil {
		return "", err
	}
	var found []string
	for _, rel := range []string{"BacnetNIFolder", "SpyderApplicationLogic/BacnetNIFolder"} {
		if box.Node(tree, rel) != nil {
			found = append(found, program+"/"+rel)
		}
	}
	if len(found) != 1 {
		return "", plan.ToolError("cannot tell where the BACnet objects of " + spyder + " are: " + pyjson.Repr(len(found)) +
			" BacnetNIFolder found under its ControlProgram (looked at ControlProgram/BacnetNIFolder and ControlProgram/SpyderApplicationLogic/BacnetNIFolder)")
	}
	return found[0], nil
}
