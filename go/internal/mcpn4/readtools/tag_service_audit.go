package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/tags"
)

// n4_tag_service_audit (#1311): the TagDictionaryService status and index settings, the counts of
// its spy page, the dictionary count against the licence limit, and the indexed ids whose implying
// rule reads the tree or a direct tag, which the implied-tag index never clears when the tree
// changes. Read-only: one load of the service, one load of the rule list of each dictionary, the
// service's spy page and the licence manager page; no plan, no token, nothing journaled.

// tsIndexNotes says what each index stores, as the reply gives it.
const tsIndexNotes = "tagRuleIndexEnabled (on by default) is a rule index keyed by tag id: it stores which rules can imply an id, " +
	"never a result. indexedTags (empty by default) is the implied-tag index keyed by component: it stores which definition " +
	"matched, a hit or a 'not present'. A stored answer is returned without evaluating a rule, and only the invalidate actions, " +
	"removing an id from indexedTags and a service stop clear it: a change of the tree, a relation, a direct tag or a rule does " +
	"not. An entry of a deleted component stays."

const (
	tsStaleNote   = "an index entry for this id is not cleared when the tree changes"
	tsFindingText = "implied through ancestor or tag condition"
	tsDisabledOff = "the implied-tag index is off (the TagIndexingDisabled slot is present, niagara.tagdictionary.disableTagIndexing): " +
		"indexedTags has no effect on this station and the findings below do not apply while it is off"
)

// TagServiceAudit is n4_tag_service_audit.
func (t *Tools) TagServiceAudit(args *pyjson.Object) (*pyjson.Object, error) {
	timeout := intArg(args, "timeout_s", 60)
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(tags.ServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	kids := box.Children(nodes, "")
	view := t.newServiceView(nodes)
	flags, _ := box.StatusFlags(box.ChildValue(kids, "status", "0"))
	out := obj("service", obj("ord", tags.ServiceOrd, "type", nilIfEmpty(nodeType(nodes, "")), "status", strs(flags),
		"fault_cause", nilIfEmpty(strings.TrimSpace(pyjson.Str(box.ChildValue(kids, "faultCause", ""))))))
	notes := []string{}
	enabled, note := view.value("tagRuleIndexEnabled")
	setItem(out, "tag_rule_index_enabled", enabled, note)
	raw, note := view.value("indexedTags")
	indexed := []string{}
	if text, ok := raw.(string); ok {
		for _, id := range strings.Split(text, ";") {
			if id = strings.TrimSpace(id); id != "" {
				indexed = append(indexed, id)
			}
		}
		out.Set("indexed_tags", strs(indexed))
	} else {
		setItem(out, "indexed_tags", nil, note)
	}
	off := box.Node(nodes, "TagIndexingDisabled") != nil
	disabled := obj("present", off)
	if off {
		disabled.Set("message", lookup(box.Node(nodes, "TagIndexingDisabled"), "v"))
		notes = append(notes, tsDisabledOff)
	}
	out.Set("tag_indexing_disabled", disabled)
	dicts := tsDictionaries(nodes)
	index, err := t.tsIndexInfo(timeout)
	if err != nil {
		return nil, err
	}
	out.Set("index_info", index)
	count, err := t.tsDictionaryCount(len(dicts), timeout)
	if err != nil {
		return nil, err
	}
	out.Set("dictionaries", count)
	rules, rulesNote, err := t.tsRules(dicts)
	if err != nil {
		return nil, err
	}
	findings, unchecked := tsFindings(indexed, rules, rulesNote)
	out.Set("findings", findings)
	out.Set("not_checked", unchecked)
	out.Set("rules_read", len(rules))
	out.Set("index_notes", tsIndexNotes)
	out.Set("notes", strs(append(notes, rulesNote...)))
	t.recordRead("n4_tag_service_audit", "", args, len(rules))
	return out, nil
}

// tsDict is one dictionary under the service.
type tsDict struct{ name, ord, namespace string }

// tsDictionaries are the dictionaries of the service load: its children typed ...TagDictionary.
func tsDictionaries(nodes *pyjson.Object) []tsDict {
	var out []tsDict
	for _, name := range box.Children(nodes, "").Keys() {
		if !strings.HasSuffix(nodeType(nodes, name), "TagDictionary") {
			continue
		}
		ns, _ := box.ChildValue(box.Children(nodes, name), "namespace", "").(string)
		out = append(out, tsDict{name, tags.ServiceOrd + "/" + name, ns})
	}
	return out
}
