package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_list_links validate (#1274): BComponent.checkLink on each existing link. A link made in code
// is not validated (add(name, BLink) runs only a permission check), so the station can hold links
// the Workbench would have refused: a type mismatch, a second link into a property slot, a veto
// of the target's own doCheckLink. The BOX checkLinks of the batch goes in one frame, check only
// (c false): nothing is written.

const (
	kindHandle, kindSlotPath, kindOther = "handle", "slot_path", "other"

	vNoSource   = "not checked: the source is not a handle ORD or a slot path of a component in the listing"
	vNoSlots    = "not checked: the link names no source slot or target slot"
	vNoTarget   = "not checked: the target component has no handle in the listing"
	vNoChecker  = "not checked: this client cannot send checkLinks"
	vSelfNote   = "the station's answer may count this link itself: it is the only link into this slot, so it cannot be a second one; not called invalid"
	vAlreadyHas = "already linked"
	vDuplicate  = "duplicate link"
	vSameNote   = "the station answers whether this link could be added, and it is already installed once: not a defect, but nothing else about the link was checked"
)

// checkMany is the batch form of the SSC the client sends: one call per argument, in as few frames
// as the cap allows (one for a normal listing).
type checkMany interface {
	SSCMany(key string, args []any) ([]box.Reply, error)
}

// sourceKind is how a link's source ORD names its component: by handle (survives a rename), by
// slot path (does not), or otherwise. Only the part after the last "|" counts.
func sourceKind(sourceOrd any) (kind, tail string) {
	s, _ := sourceOrd.(string)
	tail = s[strings.LastIndex(s, "|")+1:]
	switch {
	case strings.HasPrefix(tail, handlePrefix):
		return kindHandle, tail[len(handlePrefix):]
	case strings.HasPrefix(tail, slotPrefix):
		return kindSlotPath, strings.TrimRight(tail[len(slotPrefix):], "/")
	}
	return kindOther, tail
}

// linkVerdict is what the check of one link gave: valid is nil when it is not known.
type linkVerdict struct {
	valid  any
	reason any
	note   string
}

// validateLinks checks each listed link and sets valid, reason and source_ord_kind on its entry
// (and validation_note when the answer is not taken at face value); it returns the summary.
func (t *Tools) validateLinks(nodes *pyjson.Object, ord string, links []link, entries []*pyjson.Object) (*pyjson.Object, error) {
	byPath := map[string]string{} // absolute slot path -> handle
	for _, p := range nodes.Keys() {
		if h, ok := box.Node(nodes, p).Get("h"); ok {
			if s, ok := h.(string); ok && s != "" {
				byPath[absPath(ord, p)] = s
			}
		}
	}
	shared := map[[2]string]int{}
	for _, l := range links {
		if ts, ok := l.targetSlot.(string); ok {
			shared[[2]string{l.targetPath, ts}]++
		}
	}
	same := map[[4]string]int{}
	keys := make([][4]string, len(links)) // source, source slot, target, target slot of each link asked about
	verdicts := make([]linkVerdict, len(links))
	var args []any
	var asked []int
	for i, l := range links {
		kind, tail := sourceKind(l.sourceOrd)
		entries[i].Set("source_ord_kind", kind)
		ss, ssOK := l.sourceSlot.(string)
		ts, tsOK := l.targetSlot.(string)
		th, _ := box.Node(nodes, l.targetRel).Get("h")
		target, _ := th.(string)
		source := tail
		if kind == kindSlotPath {
			source = byPath[tail]
		}
		switch {
		case kind == kindOther || source == "":
			verdicts[i] = linkVerdict{reason: vNoSource}
		case !ssOK || !tsOK || ss == "" || ts == "":
			verdicts[i] = linkVerdict{reason: vNoSlots}
		case target == "":
			verdicts[i] = linkVerdict{reason: vNoTarget}
		default:
			args = append(args, obj("s", source, "ss", ss, "t", target, "ts", ts, "c", false))
			asked = append(asked, i)
			keys[i] = [4]string{source, ss, target, ts}
			same[keys[i]]++
		}
	}
	if len(args) > 0 {
		if err := t.askChecks(args, asked, verdicts); err != nil {
			return nil, err
		}
	}
	checked, valid, invalid := 0, 0, 0
	for i, v := range verdicts {
		if v.valid == false {
			ts, _ := links[i].targetSlot.(string)
			switch text := strings.ToLower(pyjson.Str(v.reason)); {
			case strings.Contains(text, vAlreadyHas) && shared[[2]string{links[i].targetPath, ts}] == 1:
				v = linkVerdict{reason: v.reason, note: vSelfNote}
			case strings.Contains(text, vDuplicate) && same[keys[i]] == 1:
				v = linkVerdict{reason: v.reason, note: vSameNote}
			}
		}
		entries[i].Set("valid", v.valid)
		entries[i].Set("reason", v.reason)
		if v.note != "" {
			entries[i].Set("validation_note", v.note)
		}
		switch v.valid {
		case true:
			checked, valid = checked+1, valid+1
		case false:
			checked, invalid = checked+1, invalid+1
		}
	}
	return obj("checked", checked, "valid", valid, "invalid", invalid, "not_checked", len(links)-checked), nil
}

// askChecks sends the checkLinks of args (the links asked[k]) in one batch and sets their verdicts.
func (t *Tools) askChecks(args []any, asked []int, verdicts []linkVerdict) error {
	c, ok := t.Ctx.Session.Client.(checkMany)
	if !ok {
		for _, i := range asked {
			verdicts[i] = linkVerdict{reason: vNoChecker}
		}
		return nil
	}
	replies, err := c.SSCMany("checkLinks", args)
	if err != nil {
		if failsCall(err) {
			return err
		}
		for _, i := range asked {
			verdicts[i] = linkVerdict{reason: "not checked: " + t.Ctx.Scrub(jsonrpc.ErrorText(err))}
		}
		return nil
	}
	for k, i := range asked {
		switch {
		case k >= len(replies):
			verdicts[i] = linkVerdict{reason: "not checked: the station sent no answer for this link"}
		case replies[k].Err != nil:
			verdicts[i] = linkVerdict{reason: "not checked: the station refused the check (" + t.Ctx.Scrub(jsonrpc.ErrorText(replies[k].Err)) + ")"}
		default:
			verdicts[i] = linkVerdictOf(replies[k].Body)
		}
	}
	return nil
}

// linkVerdictOf reads a checkLinks answer, [[{v, r}]]: v the linkVerdict, r the reason when it is invalid.
func linkVerdictOf(body any) linkVerdict {
	outer, _ := body.([]any)
	if len(outer) > 0 {
		if inner, ok := outer[0].([]any); ok && len(inner) > 0 {
			if d, ok := inner[0].(*pyjson.Object); ok {
				if v, ok := d.Get("v"); ok {
					if valid, ok := v.(bool); ok {
						r, _ := d.Get("r")
						if valid || r == nil {
							return linkVerdict{valid: valid}
						}
						return linkVerdict{valid: valid, reason: pyjson.Str(r)}
					}
				}
			}
		}
	}
	return linkVerdict{reason: "not checked: the station's checkLinks answer is not a linkVerdict"}
}
