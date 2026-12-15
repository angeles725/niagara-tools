package jsonrpc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// benchAlarms is the number of alarm records the fake station answers: enough that the reply JSON, not the
// request, is the per-call cost.
const benchAlarms = 25

func benchRecords(n int) string {
	var b strings.Builder
	b.WriteString("Timestamp,Uuid,Source,Source State,Ack State,Alarm Class,Priority,Msg Text," +
		"Encode To String,Encode To String,Encode To String\n")
	for i := n; i > 0; i-- {
		fmt.Fprintf(&b, "15 nov 2026 18:%02d:58 CST,aa110470-0000-0000-0000-%012d,local:|station:|slot:/Drivers/Net/D%d,"+
			"Offnormal,Unacked,defaultAlarmClass,255,\"Ping Failed, retry\",2026-11-15T18:%02d:58.000-06:00,"+
			"1969-12-31T18:00:00.000-06:00,2026-11-15T19:%02d:00.000-06:00\n", i, i, i, i, i)
	}
	return b.String()
}

func benchStates(n int) string {
	return "Encode To String,Encode To String\n" + strings.Repeat("offnormal,unacked\n", n)
}

// BenchmarkToolsCallRoundTrip is one tools/call of n4_read_alarms through Server.HandleLine, the in-process
// JSON-RPC path of `mcp-n4` minus the pipe: decode the request line, look the tool up, validate the arguments
// against its schema, run the handler on a connected session over the fake station (readtoolstest), and encode
// the reply (text and structuredContent). It is a baseline for the per-call JSON cost (server_io.go HandleLine,
// server.go Dispatch), not a CI gate: no workflow runs it.
//
// Baseline (from go/: env -u TMPDIR go test ./internal/mcpn4/jsonrpc -run '^$' -bench ToolsCallRoundTrip
// -benchmem -count=3; linux/amd64, 12th Gen Intel i7-12650H, 2026-12-14, host under load, 25 alarm records):
// about 1.29 ms/op (1.24-1.29 ms over three runs), 301.9 KB/op, 8907 allocs/op. Allocs/op is stable across runs;
// compare it first, ns/op moves with the host load.
func BenchmarkToolsCallRoundTrip(b *testing.B) {
	s := readtoolstest.NewServer(readtoolstest.NewStation(), session.Config{})
	s.Connect(b)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "select count(*)", Body: fmt.Sprintf("count(toString)\n%d\n", benchAlarms)},
		{Needle: "sourceState.encodeToString", Body: benchStates(benchAlarms)},
		{Needle: "order by timestamp desc", Body: benchRecords(benchAlarms)},
	}
	line := []byte(`{"jsonrpc": "2.0", "id": 1, "method": "tools/call", ` +
		`"params": {"name": "n4_read_alarms", "arguments": {"open_only": true}}}`)
	if reply, ok := s.HandleLine(line); !ok || strings.Contains(string(reply), `"isError"`) ||
		!strings.Contains(string(reply), "structuredContent") {
		b.Fatalf("the call does not answer a result: %s", reply)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := s.HandleLine(line); !ok {
			b.Fatal("no reply")
		}
	}
}
