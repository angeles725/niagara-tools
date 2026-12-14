package readtools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A cell of an export that starts with a formula character is prefixed with ', so a spreadsheet
// shows it as text; a cell that is a plain number is left as it is.
func TestCsvLinePrefixesACellThatStartsWithAFormulaCharacter(t *testing.T) {
	for _, c := range []struct {
		cells []string
		want  string
	}{
		{[]string{"=1+1", "ok"}, "'=1+1,ok\r\n"},
		{[]string{"+SUM(A1)", "-cmd", "@x"}, "'+SUM(A1),'-cmd,'@x\r\n"},
		{[]string{"\tx", "\rx"}, "'\tx,\"'\rx\"\r\n"},
		{[]string{"=a,b", "=\"q\""}, "\"'=a,b\",\"'=\"\"q\"\"\"\r\n"},
		{[]string{"-3.5", "+2", "-1e3", ".5", "-.5", "-7"}, "-3.5,+2,-1e3,.5,-.5,-7\r\n"},
		{[]string{"-", "+", "-1-1", "-inf", "-3.5x", "1,5"}, "'-,'+,'-1-1,'-inf,'-3.5x,\"1,5\"\r\n"},
		{[]string{"a=b", "x-y", "", "/Plant/a"}, "a=b,x-y,,/Plant/a\r\n"},
	} {
		if got := csvLine(c.cells); got != c.want {
			t.Errorf("csvLine(%q) = %q, want %q", c.cells, got, c.want)
		}
	}
}

func TestExportLineAndWriteRowsPrefixAFormulaCell(t *testing.T) {
	if got, want := exportLine("/S/T", "t", "=1+1", "-2.5"), "/S/T,t,'=1+1,-2.5\r\n"; got != want {
		t.Errorf("exportLine = %q, want %q", got, want)
	}
	path := filepath.Join(t.TempDir(), "state", "results", "r.csv")
	row := pyjson.NewObject()
	row.Set("name", "@cmd")
	row.Set("value", "-3.5")
	if err := writeRows(path, "b", "q", []string{"name", "value"}, []*pyjson.Object{row}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if want := "name,value\r\n'@cmd,-3.5\r\n"; string(data) != want {
		t.Errorf("writeRows wrote %q, want %q", data, want)
	}
}
