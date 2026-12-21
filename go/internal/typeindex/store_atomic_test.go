package typeindex_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// A save that fails leaves nothing behind: two builds may write the index of one version at once,
// so the temporary file cannot have a fixed name that both share (#1794).
func TestSaveThatFailsLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "4.15.6.20.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := typeindex.Save(dir, &typeindex.Index{Version: "4.15.6.20"}); err == nil {
		t.Fatal("a folder was replaced by an index")
	}
	left, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 {
		t.Errorf("left behind: %v", left)
	}
}
