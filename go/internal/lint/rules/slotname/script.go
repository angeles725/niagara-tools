package slotname

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// jsMethods are the BajaScript lookups read: the slot is the string argument, or the slot: key of the object argument.
var jsMethods = map[string]bool{"get": true, "getSlot": true, "set": true, "invoke": true, "fire": true}

// script reads a script file as tokens: `x = baja.$("module:Type"...)` names a variable's type, and a later
// x.get('slot') or x.invoke({slot: 'slot'}) on it is looked up.
func (r rule) script(f *javasrc.File) []lint.Finding {
	toks := jssrc.Tokens(f.Raw)
	vars := map[string]string{} // variable -> module:Type
	bad := map[string]bool{}
	for k := 0; k+6 < len(toks); k++ {
		if toks[k+1].Text == "=" && toks[k+2].Text == "baja" && toks[k+3].Text == "." && toks[k+4].Text == "$" &&
			toks[k+5].Text == "(" && toks[k+6].Kind == jssrc.String {
			if old, seen := vars[toks[k].Text]; seen && old != toks[k+6].Text {
				bad[toks[k].Text] = true
			}
			vars[toks[k].Text] = toks[k+6].Text
		}
	}
	var out []lint.Finding
	for k := 2; k+3 < len(toks); k++ {
		recv := toks[k-2]
		callOK := toks[k-1].Text == "." && toks[k+1].Text == "(" && recv.Kind == jssrc.Ident
		if !jsMethods[toks[k].Text] || !callOK || bad[recv.Text] {
			continue
		}
		spec, ok := vars[recv.Text]
		slot, line := slotArg(toks, k+2)
		if !ok || slot == "" {
			continue
		}
		class, found := r.x.Class(spec)
		if !found {
			continue
		}
		t := target{label: spec, class: class}
		if fd, bad := r.judge(t, toks[k].Text, slot, line+1); bad && !linescan.WaivedAbove(f, line, marker, false) {
			out = append(out, fd)
		}
	}
	return out
}

// slotArg is the slot name of a call whose argument starts at toks[i]: a string, or an object literal's slot: string.
func slotArg(toks []jssrc.Token, i int) (string, int) {
	if toks[i].Kind == jssrc.String {
		return toks[i].Text, toks[i].Line
	}
	if toks[i].Text != "{" {
		return "", 0
	}
	for j := i + 1; j+2 < len(toks) && toks[j].Text != "}"; j++ {
		if toks[j].Text == "slot" && toks[j+1].Text == ":" && toks[j+2].Kind == jssrc.String {
			return toks[j+2].Text, toks[j+2].Line
		}
	}
	return "", 0
}
