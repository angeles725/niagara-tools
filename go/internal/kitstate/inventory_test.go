package kitstate

import (
	"strings"
	"testing"
)

func TestPreviewInventory(t *testing.T) {
	t.Parallel()
	const noVersion = "imports=2 packages=2 tridium=1 (not in README: 1) deprecated=not checked reflection=0"
	const version = "imports=1 packages=1 tridium=0 deprecated=0 reflection=1"
	const next = "imports=3 packages=2 tridium=2 (not in README: 0) deprecated=1 next=2 reflection=0"
	with := func(line string) string {
		return strings.Replace(moduleState, "module: Demo", "module: Demo\n"+line, 1)
	}
	for _, tc := range []struct{ text, old, value string }{
		{moduleState, "(absent)", noVersion},
		{with("api_inventory: " + noVersion + " # private note"), noVersion, version},
		{with("api_inventory: " + version), version, next},
	} {
		root := t.TempDir()
		out := "dry run: api_inventory: " + tc.old + " -> " + tc.value + "\n"
		checkPreview(t, root, tc.text, 0, out, "", "set-field", root, "api_inventory", tc.value)
	}
	for _, value := range []string{version + "\nmodule: Other", version + " # note", "api_inventory: " + version, "imports=1", ""} {
		root := t.TempDir()
		checkPreview(t, root, moduleState, 2, "", previewHelp, "set-field", root, "api_inventory", value)
	}
	for _, line := range []string{
		"api_inventory: private note", "api_inventory:", " api_inventory: " + version,
		"api_inventory " + version, "api_inventory: " + version + "\napi_inventory: " + next,
	} {
		root := t.TempDir()
		checkPreview(t, root, with(line), 1, "", badState, "set-field", root, "api_inventory", noVersion)
	}
	// A handwritten note is still valid when previewing another field.
	root := t.TempDir()
	checkPreview(t, root, with("api_inventory: private note"), 0, "dry run: plugin_version: (absent) -> 7.6\n", "",
		"set-field", root, "plugin_version", "7.6")
}
