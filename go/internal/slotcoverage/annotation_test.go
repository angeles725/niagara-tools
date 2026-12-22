package slotcoverage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// TestPerSlotCountsOnCode: a "(" inside a literal or a comment opens nothing, a commented-out annotation is
// no slot, and an annotation whose "(" is on the next line is one.
func TestPerSlotCountsOnCode(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"module-include.xml": "<types>\n<type name=\"Thing\" class=\"com.x.BThing\"/>\n</types>\n",
		"module.lexicon":     "label=Label\ngone=Gone\n",
		"src/BThing.java": "@NiagaraProperty(name = \"label\", defaultValue = \"Mode (\", flags = Flags.OPERATOR)\n" +
			"// @NiagaraProperty(name = \"gone\")\n" +
			"@NiagaraProperty(name = \"fanMode\", flags = Flags.OPERATOR)\n" +
			"@NiagaraProperty\n(name = \"setpoint\", flags = Flags.OPERATOR)\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var o, e bytes.Buffer
	code := Main([]string{"per-slot", dir + "/module-include.xml", dir + "/module.lexicon", dir + "/src"}, cli.Stdio{Out: &o, Err: &e})
	want := "pct=33.3 (per-slot)\nMISSING fanMode\nMISSING setpoint\nSTALE gone\n"
	if code != 1 || o.String() != want || e.String() != "" {
		t.Errorf("exit %d out %q err %q, want 1, %q", code, o.String(), e.String(), want)
	}
}
