package n4report_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/n4report"
)

// Include file reads, validation, indexing and JSON encoding at the default
// inventory cap, with one incoming link per point and a full audit page.
func BenchmarkStationReport(b *testing.B) {
	var a, z, edges, events, accounts strings.Builder
	a.WriteString(header + `"2026-12-01T09:00:00Z","components":[` + root)
	z.WriteString(header + `"2026-12-01T10:00:00Z","components":[` + root)
	edges.WriteString(`{"ord":"station:|slot:/Plant","links":[`)
	events.WriteString(`{"history_id":"/Demo/AuditHistory","row_count":1000,"truncated":true,"rows":[`)
	accounts.WriteString(`{"permissions_on":{"ord":"station:|slot:/Plant","applied_category_mask":[1]},"truncated":false,"users":[`)
	const point = `,{"path":"slot:/Plant/P%d","type":"demo:Point","handle":"p%d","slots":{"setpoint":"%d","unit":"C"}}`
	for i := 1; i < 20000; i++ {
		fmt.Fprintf(&a, point, i, i, 20)
		fmt.Fprintf(&z, point, i, i, 20+i%2)
		if i > 1 {
			edges.WriteByte(',')
		}
		fmt.Fprintf(&edges, `{"source_path":"/Plant","source_slot":"out","target_path":"/Plant/P%d","target_slot":"in1"}`, i)
	}
	for i := range 1000 {
		if i > 0 {
			events.WriteByte(',')
		}
		fmt.Fprintf(&events, `{"timestamp":"2026-12-01T09:30:00Z","operation":"Changed","target":"/Plant/P%d","slot":"setpoint","user":"ops"}`, i+1)
	}
	for i := range 500 {
		if i > 0 {
			accounts.WriteByte(',')
		}
		fmt.Fprintf(&accounts, `{"user":"ops%d","enabled":true,"locked_out":false,"flags":[],"permissions_on_target":"rw"}`, i)
	}
	dir := b.TempDir()
	var args []string
	var size int64
	for flag, data := range map[string]*strings.Builder{"before": &a, "after": &z, "links": &edges, "audit": &events, "users": &accounts} {
		data.WriteString(`]}`)
		file := filepath.Join(dir, flag)
		if err := os.WriteFile(file, []byte(data.String()), 0600); err != nil {
			b.Fatal(err)
		}
		size += int64(data.Len())
		args = append(args, "--"+flag, file)
	}
	b.SetBytes(size)
	b.ResetTimer()
	for range b.N {
		if n4report.Main(args, cli.Stdio{Out: io.Discard, Err: io.Discard}) != 0 {
			b.Fatal("report failed")
		}
	}
}
