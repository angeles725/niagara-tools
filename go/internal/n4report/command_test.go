package n4report_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/n4report"
)

// Invoke the public command on ordinary saved files. Also check every input on rejected runs.
func check(t *testing.T, files map[string]string, args []string, code int, stdout, stderr string) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--"+name, path)
	}
	var out, errOut bytes.Buffer
	got := n4report.Main(args, cli.Stdio{Out: &out, Err: &errOut})
	if got != code || out.String() != stdout || errOut.String() != stderr {
		t.Errorf("got (%d, %q, %q); want (%d, %q, %q)", got, out.String(), errOut.String(), code, stdout, stderr)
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

func compact(t *testing.T, want string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(want)); err != nil {
		t.Fatal(err)
	}
	return b.String() + "\n"
}

func TestStationReport(t *testing.T) {
	files := map[string]string{"before": before, "after": after, "links": links}
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"},{"path":"/Plant/A","type":"demo:Point"},
		{"path":"/Plant/B","type":"demo:New"},{"path":"/Plant/D","type":"demo:Point"}],
		"changes":{"added":["/Plant/D"],"removed":["/Plant/C"],"type_changed":["/Plant/B"],"handle_changed":["/Plant/A"],
		"slots_changed":[{"path":"/Plant/A","slots":["a","z"]}]},
		"links":{"base":"/Plant","scope":"station, time and depth unverified","edges":[
		{"source_path":"/Plant/A","source_slot":"out","target_path":"/Plant/B","target_slot":"in1"},
		{"source_path":null,"source_slot":"out","target_path":"/Plant/A","target_slot":"in2"}]},"permissions":null,"audit":null}`
	check(t, files, nil, 0, compact(t, want), "")
}

func TestReportWithoutLinks(t *testing.T) {
	cut := strings.Replace(header, `"truncated":false`, `"truncated":true`, 1) + `"2026-12-01T10:00:00Z","components":[` + root + `]}`
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":true,"explicit_slots":false,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T10:00:00Z","before_truncated":false,"after_truncated":true,
		"inventory":[{"path":"/Plant","type":"baja:Folder"}],
		"changes":{"added":null,"removed":null,"type_changed":[],"handle_changed":[],"slots_changed":[]},
		"links":null,"permissions":null,"audit":null}`
	check(t, map[string]string{"before": before, "after": cut}, nil, 0, compact(t, want), "")
}

func TestReportWithEmptyLinks(t *testing.T) {
	input := strings.NewReplacer(`"contracts":true`, `"contracts":false`, `"slots":null`, `"slots":["out","mode"]`).Replace(header)
	point := strings.Replace(root, `"slots":{}`, `"slots":{"out":null,"mode":null}`, 1)
	a := input + `"2026-12-01T09:00:00Z","components":[` + point + `]}`
	b := strings.NewReplacer(`"out":null`, `"out":"private"`, `["out","mode"]`, `["mode","out"]`).Replace(a)
	want := `{"station":"Demo","base":"/Plant","depth":2,"contracts":false,"explicit_slots":true,
		"before":"2026-12-01T09:00:00Z","after":"2026-12-01T09:00:00Z","before_truncated":true,"after_truncated":false,
		"inventory":[{"path":"/Plant","type":"baja:Folder"}],
		"changes":{"added":null,"removed":null,"type_changed":[],"handle_changed":[],"slots_changed":[{"path":"/Plant","slots":["out"]}]},
		"links":{"base":"/Plant","scope":"station, time and depth unverified","edges":[]},"permissions":null,"audit":null}`
	check(t, map[string]string{
		"before": strings.Replace(a, `"truncated":false`, `"truncated":true`, 1), "after": b,
		"links": `{"ord":"station:|slot:/Plant","links":[]}`,
	}, nil, 0, compact(t, want), "")
}

func TestUsage(t *testing.T) {
	const help = `Usage: n4-report --before FILE --after FILE [--links FILE] [--users FILE] [--audit FILE]
Compare saved n4_inventory_snapshot exports offline. Optional JSON results:
n4_list_links, n4_users_audit with permissions_on, n4_read_audit (AuditHistory).
Print JSON to stdout; null means missing or not comparable. Limit: 16 MiB per file.
`
	check(t, nil, []string{"--help"}, 0, help, "")
	check(t, nil, nil, 2, "", help)
	check(t, nil, []string{"--unknown=private"}, 2, "", help)
	check(t, nil, []string{"--before", "private", "--after", "other", "extra"}, 2, "", help)
}
