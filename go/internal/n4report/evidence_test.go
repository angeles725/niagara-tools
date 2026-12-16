package n4report_test

import (
	"strings"
	"testing"
)

const (
	users = `{"permissions_on":{"ord":"station:|slot:/Plant/A","applied_category_mask":[2],"not_applied":["private-note"]},
		"truncated":true,"users":[
		{"user":"ops","full_name":"private-name","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"rw"},
		{"user":"mgr","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"RW"},
		{"user":"off","enabled":false,"permissions_on_target":"rwiRWI"},
		{"user":"old","enabled":true,"locked_out":false,"flags":["expired"],"permissions_on_target":"w"},
		{"user":"held","enabled":true,"locked_out":true,"permissions_on_target":"W"},
		{"user":"maybe","enabled":true,"locked_out":false,"flags":[],"roles":["admin"],"permissions_on_target":null},
		{"user":"own","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"","permissions_on_user_object":"rw"}]}`
	audit = `{"history_id":"/Demo/AuditHistory","where":"private-query","row_count":3,"truncated":true,"rows":[
		{"timestamp":"2026-12-01T11:00:00Z","target":"/Plant/A","user":"later"},
		{"timestamp":"2026-12-01T10:30:00+01:00","operation":"Changed","target":"/Plant/A","slot":"z",
		"user":"tech","message":"private-message","old_value":"private-before","value":"private-after"},
		{"timestamp":"2026-12-01T09:15:00Z","target":"/Elsewhere","user":"unrelated"}]}`
)

func TestCombinedStationReport(t *testing.T) {
	files := map[string]string{"before": before, "after": after, "links": links, "users": users, "audit": audit}
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"},{"path":"/Plant/A","type":"demo:Point"},
		{"path":"/Plant/B","type":"demo:New"},{"path":"/Plant/D","type":"demo:Point"}],
		"changes":{"added":["/Plant/D"],"removed":["/Plant/C"],"type_changed":["/Plant/B"],"handle_changed":["/Plant/A"],
		"slots_changed":[{"path":"/Plant/A","slots":["a","z"]}]},
		"links":{"base":"/Plant","scope":"station, time and depth unverified","edges":[
		{"source_path":"/Plant/A","source_slot":"out","target_path":"/Plant/B","target_slot":"in1"},
		{"source_path":null,"source_slot":"out","target_path":"/Plant/A","target_slot":"in2"}]},
		"permissions":{"target":"/Plant/A","truncated":true,"scope":"target bits only; station, time and effective access unverified",
		"accounts":[{"user":"ops","write":"operator"},{"user":"mgr","write":"admin"},{"user":"off","write":"disabled"},
		{"user":"old","write":"expired"},{"user":"held","write":"locked"},{"user":"maybe","write":"unknown"},{"user":"own","write":"none"}]},
		"audit":{"truncated":true,"scope":"observed paths and snapshot interval only; coverage unverified, not attribution",
		"excluded":2,"events":[{"timestamp":"2026-12-01T10:30:00+01:00","operation":"Changed","target":"/Plant/A","slot":"z","user":"tech"}]}}`
	check(t, files, nil, 0, compact(t, want), "")
}

func TestExplicitSlotsAndUnknownPermissions(t *testing.T) {
	input := strings.NewReplacer(`"contracts":true`, `"contracts":false`, `"slots":null`, `"slots":["out","mode"]`).Replace(header)
	point := strings.Replace(root, `"slots":{}`, `"slots":{"out":null,"mode":null}`, 1)
	a := input + `"2026-12-01T09:00:00Z","components":[` + point + `]}`
	b := strings.NewReplacer(`"out":null`, `"out":"private"`, `["out","mode"]`, `["mode","out"]`).Replace(a)
	u := `{"permissions_on":{"ord":"station:|slot:/Plant","applied_category_mask":null},"truncated":false,
		"users":[{"user":"ops","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"rw"}]}`
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":false,"explicit_slots":true,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T09:00:00Z","before_truncated":true,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"}],
		"changes":{"added":null,"removed":null,"type_changed":[],"handle_changed":[],"slots_changed":[{"path":"/Plant","slots":["out"]}]},
		"links":{"base":"/Plant","scope":"station, time and depth unverified","edges":[]},
		"permissions":{"target":"/Plant","truncated":false,"scope":"target bits only; station, time and effective access unverified",
		"accounts":[{"user":"ops","write":"unknown"}]},
		"audit":{"truncated":false,"scope":"observed paths and snapshot interval only; coverage unverified, not attribution","excluded":0,"events":[]}}`
	check(t, map[string]string{
		"before": strings.Replace(a, `"truncated":false`, `"truncated":true`, 1), "after": b, "users": u,
		"links": `{"ord":"station:|slot:/Plant","links":[]}`,
		"audit": `{"history_id":"/Demo/AuditHistory","row_count":0,"truncated":false,"rows":[],"warning":"private"}`,
	}, nil, 0, compact(t, want), "")
}

func TestTargetBitsRequireAccountEvidence(t *testing.T) {
	input := `{"permissions_on":{"ord":"station:|slot:/Plant","applied_category_mask":[3,5]},
		"truncated":false,"users":[
		{"user":"both","enabled":true,"locked_out":false,"flags":["admin"],"permissions_on_target":"rwiRWI"},
		{"user":"missingEnabled","locked_out":false,"flags":[],"permissions_on_target":"w"},
		{"user":"missingLock","enabled":true,"flags":[],"permissions_on_target":"W"},
		{"user":"missingFlags","enabled":true,"locked_out":false,"permissions_on_target":"rw"},
		{"user":"invalidBits","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"write"}]}`
	snapshot := header + `"2026-12-01T09:00:00Z","components":[` + root + `]}`
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T09:00:00Z","before_truncated":false,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"}],
		"changes":{"added":[],"removed":[],"type_changed":[],"handle_changed":[],"slots_changed":[]},"links":null,
		"permissions":{"target":"/Plant","truncated":false,"scope":"target bits only; station, time and effective access unverified",
		"accounts":[{"user":"both","write":"operator+admin"},{"user":"missingEnabled","write":"unknown"},
		{"user":"missingLock","write":"unknown"},{"user":"missingFlags","write":"unknown"},{"user":"invalidBits","write":"unknown"}]},
		"audit":null}`
	check(t, map[string]string{"before": snapshot, "after": snapshot, "users": input}, nil, 0, compact(t, want), "")
}

func TestAuditIntervalAndObservedPaths(t *testing.T) {
	input := `{"history_id":"/Demo/AuditHistory","row_count":6,"truncated":false,"rows":[
		{"timestamp":"2026-12-01T10:00:00.001+00:00","operation":"Changed","target":"/Plant/A"},
		{"timestamp":"2026-12-01T10:00:00.000+00:00","operation":"Added","target":"/Plant/D","slot":"","user":"tech"},
		{"timestamp":"2026-12-01T09:45:00Z","operation":"Changed","target":"/Plant/unobserved"},
		{"timestamp":"2026-12-01T09:30:00Z","operation":"private text","target":"/Plant/A"},
		{"timestamp":"2026-12-01T09:00:00Z","operation":"Removed","target":"/Plant/C","slot":"out","user":"ops"},
		{"timestamp":null,"operation":"Changed","target":"/Plant/A"}]}`
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"},{"path":"/Plant/A","type":"demo:Point"},
		{"path":"/Plant/B","type":"demo:New"},{"path":"/Plant/D","type":"demo:Point"}],
		"changes":{"added":["/Plant/D"],"removed":["/Plant/C"],"type_changed":["/Plant/B"],"handle_changed":["/Plant/A"],
		"slots_changed":[{"path":"/Plant/A","slots":["a","z"]}]},"links":null,"permissions":null,
		"audit":{"truncated":false,"scope":"observed paths and snapshot interval only; coverage unverified, not attribution",
		"excluded":4,"events":[
		{"timestamp":"2026-12-01T10:00:00Z","operation":"Added","target":"/Plant/D","slot":"","user":"tech"},
		{"timestamp":"2026-12-01T09:00:00Z","operation":"Removed","target":"/Plant/C","slot":"out","user":"ops"}]}}`
	check(t, map[string]string{"before": before, "after": after, "audit": input}, nil, 0, compact(t, want), "")
}
