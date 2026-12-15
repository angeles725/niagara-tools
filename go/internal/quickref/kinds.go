// Package quickref generates build-n4-module-kit/quickref/<kind>.md, a one-page card per module kind, from the
// kit's own sources: the phases of BUILD-LOOP.md, the lint headers (the lint index) and the guides that name
// them, the scaffold's output tree and the toolbelt scripts. A card holds no hand-written prose beyond what
// this table says; `quickref --check` fails when a committed card differs from a fresh generation.
package quickref

// Kind is one module kind and where its card reads from.
type Kind struct {
	Name     string   // the card's file stem; usually the scaffold --type value (see data-access) unless Scaffold is ""
	Scaffold string   // the scaffold-module --type that emits this kind's tree ("" = no scaffold yet)
	Tree     string   // the scaffold type whose tree the card reads: Scaffold, or for wb the one that emits a -wb part
	OnlyPart string   // show only this part's files ("" = all)
	Guides   []string // the types/ guides of the kind (SKILL.md decision table); the lints they name apply
}

// coreGuides are the guides every module reads: the lints they name apply to every kind.
var coreGuides = []string{"structure.md", "module-wiring.md", "security.md", "issues-and-gotchas.md"}

// Kinds is every card, in the order the README lists them.
var Kinds = []Kind{
	{Name: "logic", Scaffold: "logic", Tree: "logic", Guides: []string{"logic.md", "logic-authoring.md", "actions.md", "moduleTest.md"}},
	{Name: "dashboard", Scaffold: "dashboard", Tree: "dashboard",
		Guides: []string{"dashboard.md", "frontend-standard.md", "servlet-write.md", "data-access.md", "moduleTest.md"}},
	{Name: "driver", Scaffold: "driver", Tree: "driver", Guides: []string{"driver-authoring.md", "actions.md", "moduleTest.md"}},
	{Name: "library", Scaffold: "library", Tree: "library", Guides: []string{"utility-lib.md", "third-party-libraries.md"}},
	{Name: "service", Scaffold: "service", Tree: "service", Guides: []string{"service.md", "actions.md"}},
	{Name: "background-worker", Scaffold: "background-worker", Tree: "background-worker",
		Guides: []string{"background-worker.md"}},
	// data-access has three scaffold types (rpc-endpoint, servlet-data, bajascript-data) and a card reads one tree:
	// the card shows rpc-endpoint's, the most representative; its "From `scaffold-module.sh --type rpc-endpoint`"
	// line says so. servlet-data is a -rt part too; bajascript-data adds a -ux part (rt,ux, mode A) not on this card.
	{Name: "data-access", Scaffold: "rpc-endpoint", Tree: "rpc-endpoint", Guides: []string{"data-access.md"}},
	// third-party reads types/third-party-libraries.md; its scaffold has a wrapper -rt part and a consumer -rt part
	// (<Module>Consumer-rt), both listed under Files to touch (files.go: collapseRoot).
	{Name: "third-party", Scaffold: "third-party", Tree: "third-party", Guides: []string{"third-party-libraries.md"}},
	{Name: "wb", Tree: "driver", OnlyPart: "wb", Guides: []string{"wb-widgets.md"}},
}

// uiPhase marks a BUILD-LOOP phase that applies to a kind with a -ux or -wb part only.
const uiPhase = "(UI types)"
