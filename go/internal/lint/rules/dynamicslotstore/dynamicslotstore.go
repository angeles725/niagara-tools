// Package dynamicslotstore is lint-dynamic-slot-store (issue #1254, module-best-practices §7 rule F16): dynamic slots used as a
// data store. A module that adds one dynamic slot per reading, per session or per device name turns the component tree into a
// database: each slot that is not transient is saved and reloaded for ever, nothing prunes the old ones, and a name built from
// field text breaks the slot-name rules and throws (BComponent.java:908; SlotPath.java:249; blocks 1137, 1138, 1110). The guides
// give the pieces (escape the name, migrate orphans at start); no lint pointed at an add( that takes its name from data.
// toolbelt/lint-dynamic-slot-store.sh is the wrapper and its header is the user-facing contract; the guide is
// types/logic-authoring.md § Dynamic slot names.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. An add is a call
// of add with two, three or five arguments (name, value[, flags[, facets, context]]) with no receiver, on this, or on a
// component: a name the file declares with a BXxx or Component type, or assigns from a cast to one, new BXxx( or get( (a
// collection's add, a map's put and an undeclared receiver are not read). Row unescaped-name: the first argument is not a string
// literal, is not null or a constant (an upper case name: WS, AutoSetup.SERVLET_NAME) and holds no SlotPath.escape( call, and the name is not
// legal by construction (safeName: "value" + (i + 1), a trailing "?", getTypeName()). An add whose first argument is an int is a
// collection's add. Row add-in-callback: the first argument is not a string literal or null,
// no argument names TRANSIENT, the add is in changed, added or removed with a Property parameter, a do<Action> handler, a poll or
// message callback or a same-class method one of them calls (to any depth), and the class has no remove( call. A
// `// slot-store-ok: <reason>` comment line directly above the add waives both rows; a marker with no reason, one further up and
// one that trails code do not.
//
// Limits: one class, no data flow: a name escaped by a helper, a remove( in another class and a slot added through a variable
// of unknown type are not seen.
package dynamicslotstore

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-dynamic-slot-store"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Usage:      "usage: lint-dynamic-slot-store.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`slot-store-ok:[ \t]+\S`)

const tail = ` (or put "// slot-store-ok: <reason>" on the line above; types/logic-authoring.md § Dynamic slot names)`

// Check reports each unescaped name and each saved slot added per event.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	adds := slotAdds(toks, decls, components(toks))
	if len(adds) == 0 {
		return nil, nil
	}
	back := callbackDecls(toks, decls)
	classes := javasrc.Classes(toks)
	var out []lint.Finding
	for _, a := range adds {
		if linescan.WaivedAbove(f, a.line, marker, false) {
			continue
		}
		if !a.escaped && !a.null && !a.literal && !a.safe {
			out = append(out, lint.Finding{Line: a.line + 1, Msg: "unescaped-name: " + a.call + " takes a slot name that is not a string literal and not wrapped in SlotPath.escape(...): " +
				"a slot name from data must be escaped (a space, a non-ASCII letter or a leading digit throws IllegalNameException)" + tail})
		}
		if i, ok := linescan.Enclosing(decls, a.at); ok && back[i] != "" && !a.literal && !a.null && !a.transient && !hasRemove(toks, classes, decls[i].Class) {
			out = append(out, lint.Finding{Line: a.line + 1, Msg: "add-in-callback: " + a.call + " in " + decls[i].Class + "." + decls[i].Name + "(), " + back[i] +
				", adds a saved slot per event with no Flags.TRANSIENT and no remove( in the class: one saved slot per event grows for ever; " +
				"keep data in a history or a file, or add as transient and remove" + tail})
		}
	}
	return out, nil
}
