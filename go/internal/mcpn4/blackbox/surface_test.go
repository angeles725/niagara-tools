package blackbox

// What the server under test reports and enforces (data only). Each literal is checked against
// the binary's own output by a test, so it cannot drift silently: the version and the protocol
// set against initialize, the tool list (derived from the registry) against tools/list.

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"

const serverVersion = "0.9.5"

// supportedProtocols are newest first.
var supportedProtocols = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// readTools are the tools a read-only server lists, in tools/list order. They are the registry's
// read tools in registry order, not a second hand-kept list: tools/list follows registry order, and a
// parallel list drifted whenever two batches each added a tool. The tests below still pin what the
// binary lists against it.
var readTools = toolNames(registry.Default().Read)

func toolNames(tools []registry.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}
