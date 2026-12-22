package bogaudit

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// TestEmptyAction: <a ...></a> is the same XML as <a .../>, so the audit says the same of both: the component
// stays open (CHECK5 reads its slots) and the action keeps its saved flags (CHECK25).
func TestEmptyAction(t *testing.T) {
	const bog = `<?xml version='1.0' encoding='UTF-8'?>
<bajaObjectGraph version='4.0'>
 <p h='1' m='b=baja CRP=ModuleA c=conv' t='b:Station'>
  <p n='Unit' h='a1' t='CRP:Unit'>
   <p n='Room' h='a2' t='CRP:Room'>
    ACTION
    <p n="sp" v="1"/>
    <p n='L' t='b:ConversionLink'><p n='converter' t='c:StatusNumericToDouble'/><p n="sourceOrd" v="h:a1"/><p n="sourceSlotName" v="out"/><p n="targetSlotName" v="go"/></p>
   </p>
  </p>
 </p>
</bajaObjectGraph>
`
	audit := func(action string) string {
		dir := t.TempDir()
		writeTree(t, dir, map[string]string{
			"s.bog (zip)":    strings.Replace(bog, "ACTION", action, 1),
			"src/BUnit.java": "public class BUnit extends BComponent {}\n",
			"src/BRoom.java": "@NiagaraProperty(name = \"sp\", type = \"double\")\npublic class BRoom extends BComponent {}\n",
		})
		t.Chdir(dir)
		var out, errb bytes.Buffer
		Main([]string{"s.bog", "--module", "ModuleA", "--source-dir", "src"}, cli.Stdio{Out: &out, Err: &errb})
		return parseTime.ReplaceAllString(out.String()+errb.String(), "")
	}
	plain := audit(`<a n="go" f="h"/>`)
	if !strings.Contains(plain, "CHECK25  WARN") || strings.Contains(plain, "CHECK5  FAIL") {
		t.Fatalf("plain form:\n%s", plain)
	}
	if got := audit(`<a n="go" f="h"></a>`); got != plain {
		t.Errorf("got:\n%s\nwant:\n%s", got, plain)
	}
}
