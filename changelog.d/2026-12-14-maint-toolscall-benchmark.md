### Added — BenchmarkToolsCallRoundTrip for mcp-n4 tools/call

- `go/internal/mcpn4/jsonrpc/bench_test.go` measures one `n4_read_alarms` `tools/call` through `Server.HandleLine` over the fake station; baseline about 1.29 ms/op, 301.9 KB/op, 8907 allocs/op (25 alarms), recorded in the benchmark's comment. It is not run in CI (#1553).
