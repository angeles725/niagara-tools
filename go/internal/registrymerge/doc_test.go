package registrymerge

import (
	"fmt"
	"strings"
)

// entry renders one tool the way registry.json spells it (2-space block, 3-space members).
func entry(name, desc string) string {
	return fmt.Sprintf("  {\n   \"name\": %q,\n   \"description\": %q\n  }", name, desc)
}

// registry renders a minimal registry document: server and cli members, then the two tool lists.
func registry(server, cli string, read, write []string) string {
	list := func(blocks []string) string {
		if len(blocks) == 0 {
			return ""
		}
		return strings.Join(blocks, ",\n") + "\n"
	}
	return "{\n \"server\": {\n  \"version\": \"" + server + "\"\n },\n \"cli\": {\n  \"usage\": \"" + cli + "\"\n },\n" +
		" \"read_tools\": [\n" + list(read) + " ],\n \"write_tools\": [\n" + list(write) + " ]\n}\n"
}

// reg is registry with fixed server and cli and no write tools; tools is "name" or "name:description".
func reg(tools ...string) string {
	var blocks []string
	for _, t := range tools {
		name, desc, _ := strings.Cut(t, ":")
		blocks = append(blocks, entry(name, desc))
	}
	return registry("1", "u", blocks, nil)
}
