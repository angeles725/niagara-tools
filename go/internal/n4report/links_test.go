package n4report_test

import (
	"strings"
	"testing"
)

const links = `{"ord":"station:|slot:/Plant","links":[
		{"source_path":"/Plant/A","source_slot":"out","target_path":"/Plant/B","target_slot":"in1","link_name":"Link"},
		{"source_path":null,"source_ord":"private-ord","source_slot":"out","target_path":"/Plant/A","target_slot":"in2"}]}`

func TestRejectIncompatibleEvidence(t *testing.T) {
	for _, tt := range []struct{ name, flag, input string }{
		{"wrong version", "after", strings.Replace(after, "/v1", "/v2", 1)},
		{"foreign station", "after", strings.Replace(after, "Demo", "Elsewhere", 1)},
		{"other subtree", "after", strings.ReplaceAll(after, "Plant", "Plant2")},
		{"different depth", "after", strings.Replace(after, `"depth":2`, `"depth":1`, 1)},
		{"different contracts", "after", strings.Replace(after, `"contracts":true`, `"contracts":false`, 1)},
		{"different selection", "after", strings.Replace(before, `"slots":null`, `"slots":[]`, 1)},
		{"reversed interval", "after", strings.Replace(after, "10:00", "08:00", 1)},
		{"unknown truncation", "before", strings.Replace(before, `"truncated":false,`, "", 1)},
		{"ambiguous truncation", "after", strings.Replace(after, `"truncated":false`, `"truncated":true,"truncated":false`, 1)},
		{"duplicate path", "before", strings.Replace(before, "/Plant/C", "/Plant/B", 1)},
		{"free text type", "before", strings.Replace(before, "baja:Folder", "private text", 1)},
		{"outside base", "before", strings.Replace(before, "/Plant/C", "/Plant2/C", 1)},
		{"missing root", "before", strings.Replace(before, root+",", "", 1)},
		{"invalid slots", "before", strings.Replace(before, `"private-old"`, `{}`, 1)},
		{"trailing input", "after", after + ` {"private":"invalid"}`},
		{"oversize", "after", after + strings.Repeat(" ", 16<<20)},
		{"bad links", "links", `{"ord":"station:|slot:/Plant","links":null}`},
		{"before-only base", "links", `{"ord":"station:|slot:/Plant/C","links":[]}`},
		{"outside target", "links", strings.Replace(links, "/Plant/B", "/Plant2/B", 1)},
		{"invalid source", "links", strings.Replace(links, "/Plant/A", "private text", 1)},
		{"invalid slot", "links", strings.Replace(links, "in2", "private text", 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"before": before, "after": after}
			files[tt.flag] = tt.input
			check(t, files, nil, 1, "", "n4-report: unreadable, invalid or incompatible --"+tt.flag+" file\n")
		})
	}
}
