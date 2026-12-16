package n4report_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/n4report"
)

const (
	header = `{"format":"mcp-n4.inventory-snapshot/v1","station":"Demo","base":"station:|slot:/Plant",
		"depth":2,"truncated":false,"contracts":true,"slots":null,"taken_at":`
	root   = `{"path":"slot:/Plant","type":"baja:Folder","handle":"1","slots":{}}`
	before = header + `"2026-12-01T09:00:00Z","components":[` + root + `,
		{"path":"slot:/Plant/A","type":"demo:Point","handle":"2","slots":{"z":"private-old","same":"x"}},
		{"path":"slot:/Plant/B","type":"demo:Old","handle":"3","slots":{}},
		{"path":"slot:/Plant/C","type":"demo:Point","handle":"4","slots":{}}]}`
	after = header + `"2026-12-01T10:00:00Z","components":[` + root + `,
		{"path":"slot:/Plant/A","type":"demo:Point","handle":"5","slots":{"z":"private-new","same":"x","a":"private-added"}},
		{"path":"slot:/Plant/B","type":"demo:New","handle":"6","slots":{}},
		{"path":"slot:/Plant/D","type":"demo:Point","handle":"7","slots":{}}]}`
)

func checkInventory(t *testing.T, files map[string]string, want string, wantErr error) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pair, err := n4report.Load(filepath.Join(dir, "before"), filepath.Join(dir, "after"))
	if err != wantErr || (pair == nil) != (wantErr != nil) {
		t.Errorf("Load returned inventories=%t, error=%v; want error=%v", pair != nil, err, wantErr)
	} else if pair != nil {
		var out, expected bytes.Buffer
		if err := json.Compact(&expected, []byte(want)); err != nil {
			t.Fatal(err)
		}
		if err := json.NewEncoder(&out).Encode(pair.Compare()); err != nil || out.String() != expected.String()+"\n" {
			t.Errorf("comparison = %s, %v; want %s", out.String(), err, want)
		}
	}
	for name, data := range files {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != data {
			t.Errorf("changed %s: %v", name, err)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != len(files) {
		t.Errorf("unexpected directory contents: %v, %v", entries, err)
	}
}

func TestInventoryChanges(t *testing.T) {
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"},{"path":"/Plant/A","type":"demo:Point"},
		{"path":"/Plant/B","type":"demo:New"},{"path":"/Plant/D","type":"demo:Point"}],
		"changes":{"added":["/Plant/D"],"removed":["/Plant/C"],"type_changed":["/Plant/B"],"handle_changed":["/Plant/A"],
		"slots_changed":[{"path":"/Plant/A","slots":["a","z"]}]}}`
	checkInventory(t, map[string]string{"before": before, "after": after}, want, nil)

	// Only recorded values count: absent to null is not a change.
	old := strings.Replace(before, `"same":"x"`, `"same":"x","removed":"old","cleared":"old"`, 1)
	now := strings.Replace(after, `"same":"x"`, `"same":"x","newNull":null,"cleared":null`, 1)
	want = strings.Replace(want, `["a","z"]`, `["a","cleared","removed","z"]`, 1)
	checkInventory(t, map[string]string{"before": old, "after": now}, want, nil)
}

func TestPartialReport(t *testing.T) {
	cut := strings.Replace(header, `"truncated":false`, `"truncated":true`, 1) + `"2026-12-01T10:00:00Z","components":[` + root + `,
		{"path":"slot:/Plant/D","type":"demo:Point","handle":"7","slots":{}}]}`
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":true,
		"inventory":[{"path":"/Plant","type":"baja:Folder"},{"path":"/Plant/D","type":"demo:Point"}],
		"changes":{"added":null,"removed":null,"type_changed":[],"handle_changed":[],"slots_changed":[]}}`
	checkInventory(t, map[string]string{"before": before, "after": cut}, want, nil)
}

func TestExplicitSlots(t *testing.T) {
	input := strings.NewReplacer(`"contracts":true`, `"contracts":false`, `"slots":null`, `"slots":["out","mode"]`).Replace(header)
	point := strings.Replace(root, `"slots":{}`, `"slots":{"out":null,"mode":null}`, 1)
	a := input + `"2026-12-01T09:00:00Z","components":[` + point + `]}`
	b := strings.NewReplacer(`"out":null`, `"out":"private"`, `["out","mode"]`, `["mode","out"]`).Replace(a)
	checkInventory(t, map[string]string{
		"before": a, "after": strings.ReplaceAll(b, `"mode"`, `"state"`),
	}, "", n4report.ErrAfter)
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":false,"explicit_slots":true,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T09:00:00Z","before_truncated":true,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"}],
		"changes":{"added":null,"removed":null,"type_changed":[],"handle_changed":[],"slots_changed":[{"path":"/Plant","slots":["out"]}]}}`
	checkInventory(t, map[string]string{
		"before": strings.Replace(a, `"truncated":false`, `"truncated":true`, 1), "after": b,
	}, want, nil)
}

func TestUnencodableSnapshotTime(t *testing.T) {
	files := map[string]string{"before": before, "after": strings.Replace(after, "10:00:00Z", "10:00:00-24:00", 1)}
	checkInventory(t, files, "", n4report.ErrAfter)
	check(t, files, nil, 1, "", "n4-report: unreadable, invalid or incompatible --after file\n")
	files = map[string]string{"before": strings.Replace(before, "09:00:00Z", "09:00:00+24:00", 1), "after": after}
	checkInventory(t, files, "", n4report.ErrBefore)
	check(t, files, nil, 1, "", "n4-report: unreadable, invalid or incompatible --before file\n")
}

func TestRejectIncompatibleInventory(t *testing.T) {
	for _, tt := range []struct{ name, flag, input string }{
		{"wrong version", "after", strings.Replace(after, "/v1", "/v2", 1)},
		{"folded duplicate", "after", strings.Replace(after, `"station":`, `"ſtation":"Other","station":`, 1)},
		{"foreign station", "after", strings.Replace(after, "Demo", "Elsewhere", 1)},
		{"other subtree", "after", strings.ReplaceAll(after, "Plant", "Plant2")},
		{"different depth", "after", strings.Replace(after, `"depth":2`, `"depth":1`, 1)},
		{"different contracts", "after", strings.Replace(after, `"contracts":true`, `"contracts":false`, 1)},
		{"missing selected slots", "after", strings.Replace(before, `"slots":null`, `"slots":[]`, 1)},
		{"implicit vs explicit", "after", strings.Replace(header, `"slots":null`, `"slots":[]`, 1) + `"2026-12-01T10:00:00Z","components":[` + root + `]}`},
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
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"before": before, "after": after}
			files[tt.flag] = tt.input
			want := map[string]error{"before": n4report.ErrBefore, "after": n4report.ErrAfter}
			checkInventory(t, files, "", want[tt.flag])
		})
	}
}
