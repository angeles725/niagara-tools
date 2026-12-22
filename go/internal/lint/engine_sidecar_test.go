package lint

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// mapRule reads the module map the two ways a per-file lint does: ModuleMode and PersistenceAbove.
type mapRule struct{}

func (mapRule) ID() string         { return "lint-map" }
func (mapRule) Severity() Severity { return Warn }
func (mapRule) Check(f *javasrc.File) ([]Finding, error) {
	persists, err := PersistenceAbove(f.Path)
	if err != nil {
		return nil, err
	}
	m := ModuleMode(f.Path)
	return []Finding{{Line: 1, Msg: fmt.Sprintf("mode %d persists %t", m, persists)}}, nil
}

// #1567 F4: the MODULE-MAP.md a per-file lint walks up to is read from disk once per run, however many files and
// lints ask for it, and the rows are those of a read per call; a later run reads it again and sees an edit.
func TestModuleMapIsReadOnceAPerRun(t *testing.T) {
	const strict = "modularity: strict\npersistence: flash\n\n| a | b |\n"
	root := tree(t, map[string]string{".git/HEAD": "x\n", "MODULE-MAP.md": strict,
		"m/A.java": "a\n", "m/B.java": "b\n", "m/C.java": "c\n"})
	var mu sync.Mutex
	reads := 0
	orig := SidecarOpen
	SidecarOpen = func(p string) ([]byte, error) {
		if strings.HasSuffix(p, MapFile) {
			mu.Lock()
			reads++
			mu.Unlock()
		}
		return os.ReadFile(p)
	}
	t.Cleanup(func() { SidecarOpen = orig })
	run := func() string {
		s, o, _ := stdio()
		Run([]Spec{manyRoots(javaSpec(mapRule{}))}, "lint-map", Args{Roots: []string{root + "/m"}}, s)
		return o.String()
	}
	want := fmt.Sprintf("mode %d persists true", ModularityStrict)
	if out := run(); strings.Count(out, want) != 3 || reads != 1 {
		t.Fatalf("first run: %d map reads, out\n%s\nwant 1 read and three %q rows", reads, out, want)
	}
	if err := os.WriteFile(root+"/MODULE-MAP.md", []byte("modularity: strict\n\n| a | b |\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := run(); !strings.Contains(out, "persists false") || reads != 2 {
		t.Errorf("second run: %d map reads, out\n%s\nwant a fresh read and no persistence", reads, out)
	}
}
