package writeops

// The hint of a link the station refused because the target slot is already linked (issue
// #1345): the slot's flags now, whether the Fan In flag is among them, and what to do about it.
// It only reads; the station's text and the verdict are never rewritten.

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// writableInput is the control input of a writable: Fan In was not seen to lift this refusal
// there (block 1468: fan-in into a writable's inN is not reachable by a checked link).
var writableInput = regexp.MustCompile(`^in[0-9]+$`)

// linkAlreadyLinked is the station's refusal text and whether it names an already linked target
// property.
func linkAlreadyLinked(result *pyjson.Object) (string, bool) {
	text, _ := get(result, "r").(string)
	return text, strings.Contains(strings.ToLower(text), "already linked")
}

// linkFanInHint is the observed object of a refused link whose text says the target property is
// already linked, or nil when the refusal says something else or the target's flags cannot be
// read (the reply is then what it was before).
func linkFanInHint(c plan.Client, args, result *pyjson.Object) any {
	text, ok := linkAlreadyLinked(result)
	if !ok {
		return nil
	}
	tgtOrd, slot := str(args, "target_ord"), str(args, "target_slot")
	_, nodes, err := plan.Handle(c, tgtOrd, flagsDepth)
	if err != nil {
		return nil
	}
	flags, err := currentFlags(c, nodes, tgtOrd, slot)
	if err != nil {
		return nil
	}
	typ, _ := get(box.Node(nodes, ""), "t").(string)
	fanIn := strings.Contains(flags, "f")
	where := fmt.Sprintf("slot %s of %s holds the flags %q", slot, tgtOrd, flags)
	var hint string
	switch {
	case fanIn:
		hint = fmt.Sprintf(msgFanInHasIt, where, text)
	case strings.HasSuffix(typ, "Writable") && writableInput.MatchString(slot):
		hint = fmt.Sprintf(msgFanInWritable, where, text)
	default:
		hint = fmt.Sprintf(msgFanInMissing, where)
	}
	return obj("target_flags", flags, "fan_in", fanIn, "hint", hint)
}
