package registry_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

var update = flag.Bool("update", false, "rewrite ../testdata/tools/<read tool>.json from the registry's listing")

// TestListingMatchesTheToolsListGoldens pins the bytes tools/list sends for each read tool to
// ../testdata/tools/<name>.json, so a description or schema edit is made deliberately in both
// places. After an intended edit of registry.json run: go test ./internal/mcpn4/registry -run
// TestListingMatchesTheToolsListGoldens -update, and review the diff of the goldens.
func TestListingMatchesTheToolsListGoldens(t *testing.T) {
	for _, tool := range registry.Default().Read {
		want, err := pyjson.Marshal(tool.Listing, pyjson.Options{})
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join("..", "testdata", "tools", tool.Name+".json")
		if *update {
			if err := os.WriteFile(file, append(want, '\n'), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("%s: %v", tool.Name, err)
		} else if string(got) != string(want)+"\n" {
			t.Errorf("%s: %s differs from the registry's listing (run with -update after a deliberate edit)", tool.Name, file)
		}
	}
}
