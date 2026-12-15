package readtools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The rules of n4_tag_service_audit: each smart dictionary's tagRules (BTagRule: a condition and the
// tagList it implies) read with one load, and the classification of each condition. A condition the
// tool does not know is never taken as safe.

// tsRulesDepth reaches a rule, its condition, the conditions an And or Or holds and the tags it implies.
const tsRulesDepth = 5

// The condition types, by what the implied-tag index does with an id they imply: a type-derived
// condition cannot go stale; the others read the tree, a relation or a direct tag of another
// component (ImpliedTagsIndexTagging help; the code reads the same for a direct-tag filter).
var (
	tsRisky = map[string]bool{"tagdictionary:HasAncestor": true, "tagdictionary:HasRelation": true, "tagdictionary:BooleanFilter": true}
	tsSafe  = map[string]bool{"tagdictionary:Always": true, "tagdictionary:Never": true, "tagdictionary:IsType": true}
	tsGroup = map[string]bool{"tagdictionary:And": true, "tagdictionary:Or": true}
)

// tsRuleRead is one rule: where it is, the ids it implies, the risky condition types it holds and the
// ones the tool does not classify.
type tsRuleRead struct {
	ord             string
	ids             []string
	risky, unknowns []string
}

// tsRules reads the rule list of each dictionary (one load each) and notes each dictionary whose
// rules could not be read (a dictionary that is not a smart one has none).
func (t *Tools) tsRules(dicts []tsDict) ([]tsRuleRead, []string, error) {
	var rules []tsRuleRead
	var notes []string
	for _, d := range dicts {
		nodes, err := t.Ctx.Session.Client.(Client).LoadTree(d.ord+"/tagRules", tsRulesDepth, box.LoadOptions{})
		if err != nil {
			if _, fatal := t.sectionError(err); fatal != nil {
				return nil, nil, fatal
			}
			notes = append(notes, fmt.Sprintf("the rules of dictionary %s were not read (%s)", d.name, t.Ctx.Scrub(err.Error())))
			continue
		}
		for _, name := range box.Children(nodes, "").Keys() {
			r := tsRuleRead{ord: d.ord + "/tagRules/" + name}
			r.risky, r.unknowns = tsCondition(nodes, name+"/condition")
			for _, tag := range box.Children(nodes, name+"/tagList").Keys() {
				r.ids = append(r.ids, d.namespace+":"+bql.UnescapeSlot(tag))
			}
			rules = append(rules, r)
		}
	}
	return rules, notes, nil
}

// tsCondition classifies the condition at path: the risky types it holds (an And or Or is searched)
// and the types it holds that the tool does not know. A rule with no condition node holds the
// default, Never.
func tsCondition(nodes *pyjson.Object, path string) (risky, unknown []string) {
	typ := nodeType(nodes, path)
	switch {
	case typ == "" || tsSafe[typ]:
	case tsRisky[typ]:
		risky = append(risky, typ)
	case tsGroup[typ]:
		for _, kid := range box.Children(nodes, path).Keys() {
			if ok, _ := isComponent(box.Node(nodes, path+"/"+kid)); ok {
				r, u := tsCondition(nodes, path+"/"+kid)
				risky, unknown = append(risky, r...), append(unknown, u...)
			}
		}
	default:
		unknown = append(unknown, typ)
	}
	return risky, unknown
}

// tsFindings are, for each indexed id, the rules that imply it with a risky condition (findings),
// and the ids no rule read settles (not_checked): one whose rule has a condition the tool does not
// know, or that no rule read implies. An id whose rules are all type-derived is clean and listed
// in neither.
func tsFindings(indexed []string, rules []tsRuleRead, unreadable []string) (findings, unchecked []any) {
	findings, unchecked = []any{}, []any{}
	for _, id := range indexed {
		implied := false
		for _, r := range rules {
			if !slices.Contains(r.ids, id) {
				continue
			}
			implied = true
			switch {
			case len(r.risky) > 0:
				findings = append(findings, obj("id", id, "rule", r.ord, "condition", strings.Join(r.risky, ", "),
					"finding", tsFindingText, "note", tsStaleNote))
			case len(r.unknowns) > 0:
				unchecked = append(unchecked, obj("id", id, "rule", r.ord, "reason", "the condition type "+
					strings.Join(r.unknowns, ", ")+" is not one this tool classifies"))
			}
		}
		if !implied {
			reason := "no rule read implies it: it is a direct tag, or implied by code or by a dictionary whose rules were not read"
			if len(unreadable) > 0 {
				reason += " (" + strings.Join(unreadable, "; ") + ")"
			}
			unchecked = append(unchecked, obj("id", id, "reason", reason))
		}
	}
	return findings, unchecked
}
