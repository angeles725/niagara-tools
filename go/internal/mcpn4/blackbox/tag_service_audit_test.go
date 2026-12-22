package blackbox

// n4_tag_service_audit (#1311): the TagDictionaryService status and index settings, the counts of
// its spy page, and the indexed ids whose rule reads the tree or a direct tag, so an entry of the
// implied-tag index goes stale. Read-only.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	tsRoute   = "nav/localhost/station/Services/TagDictionaryService"
	tsStale   = "an index entry for this id is not cleared when the tree changes"
	tsFinding = "implied through ancestor or tag condition"
)

// tsRule is one rule of a smart dictionary: its name, the type of its condition and the names of
// the tags it implies.
type tsRule struct {
	name, condition string
	tags            []string
}

// tsDictionary adds a smart dictionary of namespace ns holding rules under the service.
func tsDictionary(r *Rig, service Component, ns string, rules ...tsRule) {
	d := r.Add(service.Handle, "Dict"+strings.ToUpper(ns), "tagdictionary:SmartTagDictionary")
	r.Set(d.Handle, "namespace", map[string]any{"nm": "p", "t": "baja:String", "v": ns})
	list := r.Add(d.Handle, "tagRules", "tagdictionary:TagRuleList")
	for _, rule := range rules {
		c := r.Add(list.Handle, rule.name, "tagdictionary:TagRule")
		r.Add(c.Handle, "condition", rule.condition)
		infos := r.Add(c.Handle, "tagList", "tagdictionary:TagInfoList")
		for _, tag := range rule.tags {
			r.Add(infos.Handle, tag, "tagdictionary:SimpleTagInfo")
		}
	}
}

// tsSlot gives the service a slot the load carries (flags make a false boolean a value).
func tsSlot(r *Rig, service Component, name, typ, value string) {
	r.Station.Do(func(st *boxstation.Station) {
		st.ByHandle(service.Handle).Children = append(st.ByHandle(service.Handle).Children,
			&boxstation.Node{Name: name, Type: typ, Value: value, Flags: "s"})
	})
}

// tsRig is a servlet rig whose TagDictionaryService has indexedTags indexed, the rule index on, an
// hs dictionary (hs:equip implied by an ancestor condition, hs:point by a type) and the Niagara
// dictionary (n:point by a type); its spy page and the licence page answer.
func tsRig(t *testing.T, indexed string) (*Rig, *boxstation.Servlets, Component) {
	t.Helper()
	r, sv := servletRig(t, nil)
	svc := r.Add("2", "Services", "baja:Folder")
	tds := r.Add(svc.Handle, "TagDictionaryService", "tagdictionary:TagDictionaryService")
	tsSlot(r, tds, "tagRuleIndexEnabled", "baja:Boolean", "true")
	tsSlot(r, tds, "indexedTags", "baja:String", indexed)
	tsDictionary(r, tds, "hs", tsRule{"equip", "tagdictionary:HasAncestor", []string{"equip"}},
		tsRule{"point", "tagdictionary:IsType", []string{"point"}})
	tsDictionary(r, tds, "n", tsRule{"point", "tagdictionary:IsType", []string{"point"}})
	shxServeSpy(sv, tsRoute, boxstation.SpyPage{Body: []byte("<html><body><table><tr><th colspan='2'>Tag rule index info</th></tr>" +
		"<tr><td>indexedTags</td><td>2</td></tr><tr><td>entries</td><td>14</td></tr></table></body></html>")})
	shxServeSpy(sv, licPath, boxstation.SpyPage{Body: licPage("HostId=Lab-0000", "", "Features", "  tridium:tags [expires: never]",
		"    dictionary.limit=3")})
	return r, sv, tds
}

func tsAudit(r *Rig) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_tag_service_audit", nil)
}

func TestTagServiceAuditFlagsAnIndexedIdImpliedThroughAnAncestorCondition(t *testing.T) {
	t.Parallel()
	r, _, _ := tsRig(t, "hs:equip")
	out := tsAudit(r)
	found := objects(out["findings"])
	if len(found) != 1 || found[0]["id"] != "hs:equip" || found[0]["finding"] != tsFinding || found[0]["note"] != tsStale ||
		found[0]["rule"] != "station:|slot:/Services/TagDictionaryService/DictHS/tagRules/equip" ||
		found[0]["condition"] != "tagdictionary:HasAncestor" {
		t.Errorf("findings = %v", out["findings"])
	}
	if ids, _ := out["indexed_tags"].([]any); len(ids) != 1 || ids[0] != "hs:equip" {
		t.Errorf("indexed_tags = %v", out["indexed_tags"])
	}
}

func TestTagServiceAuditHasNoFindingForTypeDerivedIds(t *testing.T) {
	t.Parallel()
	r, _, _ := tsRig(t, "n:point;hs:point")
	out := tsAudit(r)
	if len(objects(out["findings"])) != 0 || len(objects(out["not_checked"])) != 0 {
		t.Errorf("findings = %v, not_checked = %v", out["findings"], out["not_checked"])
	}
	if out["rules_read"] != 3.0 {
		t.Errorf("rules_read = %v", out["rules_read"])
	}
}

func TestTagServiceAuditListsARuleItCannotParseAsNotCheckedNeverAsClean(t *testing.T) {
	t.Parallel()
	r, _, tds := tsRig(t, "vend:thing;hs:nothing")
	tsDictionary(r, tds, "vend", tsRule{"thing", "vendor:WeirdCondition", []string{"thing"}})
	out := tsAudit(r)
	nc := objects(out["not_checked"])
	if len(nc) != 2 || nc[0]["id"] != "vend:thing" || !strings.Contains(nc[0]["reason"].(string), "vendor:WeirdCondition") ||
		nc[1]["id"] != "hs:nothing" || !strings.Contains(nc[1]["reason"].(string), "no rule") {
		t.Errorf("not_checked = %v", out["not_checked"])
	}
	if len(objects(out["findings"])) != 0 {
		t.Errorf("findings = %v", out["findings"])
	}
}

func TestTagServiceAuditReportsAFaultedServiceWithItsCause(t *testing.T) {
	t.Parallel()
	r, _, tds := tsRig(t, "")
	r.Set(tds.Handle, "status", map[string]any{"nm": "p", "t": "baja:Status", "v": "2"})
	r.Set(tds.Handle, "faultCause", map[string]any{"nm": "p", "t": "baja:String", "v": "licence missing"})
	out := tsAudit(r)
	svc := out["service"].(map[string]any)
	if flags, _ := svc["status"].([]any); len(flags) != 1 || flags[0] != "fault" || svc["fault_cause"] != "licence missing" {
		t.Errorf("service = %v", svc)
	}
}

func TestTagServiceAuditShowsTheTagIndexingDisabledSlotAndOtherwiseNone(t *testing.T) {
	t.Parallel()
	r, _, tds := tsRig(t, "hs:equip")
	if d := tsAudit(r)["tag_indexing_disabled"].(map[string]any); d["present"] != false {
		t.Errorf("tag_indexing_disabled = %v", d)
	}
	tsSlot(r, tds, "TagIndexingDisabled", "baja:String", "indexing is off")
	out := tsAudit(r)
	if d := out["tag_indexing_disabled"].(map[string]any); d["present"] != true || d["message"] != "indexing is off" {
		t.Errorf("tag_indexing_disabled = %v", d)
	}
	if note, _ := out["notes"].([]any); !strings.Contains(asJSONText(t, note), "implied-tag index is off") {
		t.Errorf("notes = %v", out["notes"])
	}
}

func TestTagServiceAuditReadsTheSpyCountsAndTheDictionaryCountAgainstTheLicenceLimit(t *testing.T) {
	t.Parallel()
	r, _, _ := tsRig(t, "")
	out := tsAudit(r)
	if info := out["index_info"].(map[string]any); info["status"] != "ok" || asJSONText(t, info["counts"]) != `{"entries":14,"indexedTags":2}` {
		t.Errorf("index_info = %v", info)
	}
	if d := out["dictionaries"].(map[string]any); d["count"] != 2.0 || d["licence_limit"] != 3.0 || d["over_limit"] != false {
		t.Errorf("dictionaries = %v", d)
	}
	if out["tag_rule_index_enabled"] != true {
		t.Errorf("tag_rule_index_enabled = %v", out["tag_rule_index_enabled"])
	}
}

func TestTagServiceAuditSaysWhatItCouldNotReadInsteadOfOmittingIt(t *testing.T) {
	t.Parallel()
	r, sv, _ := tsRig(t, "")
	shxServeSpy(sv, tsRoute, boxstation.SpyPage{Status: 403})
	shxServeSpy(sv, licPath, boxstation.SpyPage{Status: 404})
	out := tsAudit(r)
	if info := out["index_info"].(map[string]any); info["status"] != "not_checked" || info["reason"] == nil {
		t.Errorf("index_info = %v", info)
	}
	if d := out["dictionaries"].(map[string]any); d["licence_limit"] != nil || d["licence_limit_note"] == nil {
		t.Errorf("dictionaries = %v", d)
	}
}

func TestTagServiceAuditLeavesASlotTheStationDoesNotReturnNullWithANote(t *testing.T) {
	t.Parallel()
	r, _, tds := tsRig(t, "")
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(tds.Handle)
		for i, c := range n.Children {
			if c.Name == "tagRuleIndexEnabled" {
				n.Children = append(n.Children[:i], n.Children[i+1:]...)
				break
			}
		}
	})
	out := tsAudit(r)
	if out["tag_rule_index_enabled"] != nil || out["tag_rule_index_enabled_note"] == nil {
		t.Errorf("tag_rule_index_enabled = %v (%v)", out["tag_rule_index_enabled"], out["tag_rule_index_enabled_note"])
	}
}

func TestTagServiceAuditTakesASlotLeftOutOfTheLoadFromTheDeclaredDefault(t *testing.T) {
	t.Parallel()
	r, _, tds := tsRig(t, "")
	r.Station.SetRegistry(map[string]any{"tagdictionary:TagDictionaryService": map[string]any{"p": "baja:Component", "c": []any{
		dfxProp("tagRuleIndexEnabled", map[string]any{"nm": "p", "t": "baja:Boolean", "v": "true"}),
		dfxProp("indexedTags", map[string]any{"nm": "p", "t": "baja:String", "v": ""})}}, "baja:Component": map[string]any{}})
	r.Station.Do(func(st *boxstation.Station) { st.ByHandle(tds.Handle).Children = nil })
	out := tsAudit(r)
	if out["tag_rule_index_enabled"] != true || out["tag_rule_index_enabled_note"] != nil {
		t.Errorf("tag_rule_index_enabled = %v (%v)", out["tag_rule_index_enabled"], out["tag_rule_index_enabled_note"])
	}
}

func TestTagServiceAuditIsReadOnlyAndMakesOneServiceLoadAndOneRuleReadPerDictionary(t *testing.T) {
	t.Parallel()
	r, _, _ := tsRig(t, "hs:equip")
	tsAudit(r) // the first call also reads the type contracts, once per session
	var loads []string
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		if text := fmt.Sprint(frame["m"]); strings.Contains(text, "sck:loadSlots") {
			loads = append(loads, strings.TrimRight(text[strings.Index(text, "o:")+2:strings.Index(text, " scid")], "]"))
		}
		return 0, nil
	})
	out := tsAudit(r)
	if len(loads) != 3 || !strings.HasSuffix(loads[0], "/TagDictionaryService") || !strings.HasSuffix(loads[1], "/tagRules") {
		t.Errorf("slot loads = %v, want the service and the rule list of each of two dictionaries", loads)
	}
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
	if text, _ := out["index_notes"].(string); !strings.Contains(text, "tagRuleIndexEnabled") || !strings.Contains(text, "never a result") {
		t.Errorf("index_notes = %q", text)
	}
}
