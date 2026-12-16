package n4report_test

import (
	"strings"
	"testing"
)

func TestRejectEmptyEvidencePath(t *testing.T) {
	for _, name := range []string{"links", "users", "audit"} {
		check(t, map[string]string{"before": before, "after": after}, []string{"--" + name, ""}, 1, "",
			"n4-report: unreadable, invalid or incompatible --"+name+" file\n")
	}
}

func TestRejectIncompatibleUsersAndAudit(t *testing.T) {
	for _, tt := range []struct{ name, flag, input string }{
		{"folded repeated key", "users", strings.Replace(users, `"flags":["expired"]`, `"flags":["expired"],"flagſ":[]`, 1)},
		{"folded repeated list", "users", strings.Replace(users, `"users":[`, `"uſers":[],"users":[`, 1)},
		{"folded repeated history", "audit", strings.Replace(audit, `"history_id"`, `"hiſtory_id":"x","history_id"`, 1)},
		{"null category", "users", strings.Replace(users, `"applied_category_mask":[2]`, `"applied_category_mask":[null]`, 1)},
		{"mixed categories", "users", strings.Replace(users, `"applied_category_mask":[2]`, `"applied_category_mask":[2,null]`, 1)},
		{"negative category", "users", strings.Replace(users, `"applied_category_mask":[2]`, `"applied_category_mask":[-1]`, 1)},
		{"null flag", "users", strings.Replace(users, `"flags":[]`, `"flags":[null]`, 1)},
		{"mixed flags", "users", strings.Replace(users, `"flags":[]`, `"flags":["admin",null]`, 1)},
		{"no target", "users", `{"truncated":false,"users":[]}`},
		{"absent target", "users", strings.Replace(users, "/Plant/A", "/Plant/C", 1)},
		{"unencodable timestamp", "audit", strings.Replace(audit, "2026-12-01T10:30:00+01:00", "2026-11-30T09:30:00-24:00", 1)},
		{"foreign history", "audit", strings.Replace(audit, "Demo", "Other", 1)},
		{"missing rows", "audit", strings.Replace(audit, `"row_count":3`, `"row_count":4`, 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"before": before, "after": after}
			files[tt.flag] = tt.input
			check(t, files, nil, 1, "", "n4-report: unreadable, invalid or incompatible --"+tt.flag+" file\n")
		})
	}
}
