package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

// importedSentence is what the tool says about a write on an imported schedule.
const importedSentence = "this schedule is imported; its master overwrites a local edit at its next change or pull"

// importedGuard refuses a write on an imported schedule (a child named ext, the test the stock
// editor uses for its read-only answer: schedule.Imported) unless allow_imported is true, which
// writes anyway and repeats the sentence in the plan and the reply. It runs at the dry run, so
// the refusal comes before any token and nothing is sent. The editor's lock is advice to its
// widget, not a guard (the save RPC never reads it), so this one is the tool's own.
func importedGuard(s *scheduleState, args *pyjson.Object, p *plan.Planned) error {
	if imported, _ := schedule.Imported(s.nodes); !imported {
		return nil
	}
	if get(args, "allow_imported") != true {
		return plan.ToolError(str(args, "ord") + ": " + importedSentence + "; nothing was sent (allow_imported: true writes anyway)")
	}
	addNotes(p, importedSentence)
	return nil
}
