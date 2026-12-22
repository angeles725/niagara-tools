package schemarisk

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestEachTypeIsComparedWithItself: a slot of the same name in another type hides no change, and a type that is
// gone takes its saved components with it.
func TestEachTypeIsComparedWithItself(t *testing.T) {
	t.Parallel()
	prop := func(typ string) string { return `@NiagaraProperty(name = "sp", type = "` + typ + "\")\n" }
	side := func(types map[string]string) string { // type name -> its annotations
		dir, xml := t.TempDir(), "<types>"
		for name, slots := range types {
			xml += `<type class="p.B` + name + `" name="` + name + `"/>`
			write(t, filepath.Join(dir, "p", "B"+name+".java"), slots+"public class B"+name+" {}\n")
		}
		write(t, filepath.Join(dir, "module-include.xml"), xml+"</types>\n")
		return dir
	}
	both := map[string]string{"Pan": prop("double"), "Fan": prop("double")}
	for name, c := range map[string]struct {
		after map[string]string
		code  int
		row   string
	}{
		"slot removed from one type": {map[string]string{"Pan": "", "Fan": prop("double")}, ExitLossy, "LOSSY  remove_slot_simple  Pan.sp: "},
		"slot retyped in one type":   {map[string]string{"Pan": prop("int"), "Fan": prop("double")}, ExitOutage, "OUTAGE  retype_simple  Pan.sp: "},
		"type removed":               {map[string]string{"Fan": prop("double")}, ExitLossy, "LOSSY  remove_type  Pan: "},
		"nothing changed":            {both, ExitSafe, "verdict=SAFE\n"},
		"type added":                 {map[string]string{"Pan": prop("double"), "Fan": prop("double"), "New": prop("int")}, ExitSafe, "SAFE  add_slot  New.sp: "},
	} {
		code, out, errs := run(side(both), side(c.after))
		if code != c.code || !strings.HasPrefix(out, c.row) || strings.Count(out, "\n") > 2 || errs != "" {
			t.Errorf("%s: exit %d out %q err %q", name, code, out, errs)
		}
	}
}
