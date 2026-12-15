package nonexistentapi

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestRowsParse: every embedded row is well formed and carries evidence (issue #1576).
func TestRowsParse(t *testing.T) {
	rows, err := loadRows(rulesFS, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 3 {
		t.Fatalf("got %d rows, want BJobs, BICollection and BIList at least", len(rows))
	}
	for _, r := range rows {
		if !strings.Contains(r.evidence, "[ev: ") {
			t.Errorf("%s: row %q has no [ev: ...] evidence", r.where, r.pattern)
		}
	}
}

// TestMalformedRowNamesFileAndLine: a bad row fails with its file and line, never silently.
func TestMalformedRowNamesFileAndLine(t *testing.T) {
	cases := map[string]string{
		"few columns":   "BX .\tremoved\tuse Y\n",
		"bad kind":      "BX .\tgone\tuse Y\t[ev: corpus B1]\tFAIL\n",
		"bad severity":  "BX .\tremoved\tuse Y\t[ev: corpus B1]\tERROR\n",
		"no evidence":   "BX .\tremoved\tuse Y\t-\tFAIL\n",
		"empty pattern": "\tremoved\tuse Y\t[ev: corpus B1]\tFAIL\n",
	}
	for name, body := range cases {
		fs := fstest.MapFS{"rules/common.tsv": {Data: []byte("# header\n" + body)}}
		_, err := loadRows(fs, "")
		if err == nil || !strings.Contains(err.Error(), "rules/common.tsv:2") {
			t.Errorf("%s: err = %v, want rules/common.tsv:2", name, err)
		}
	}
}

// TestVersionFileAddsRows: <version>.tsv rows apply only when the target version starts with that version.
func TestVersionFileAddsRows(t *testing.T) {
	fs := fstest.MapFS{
		"rules/common.tsv": {Data: []byte("BA .\tremoved\tuse A\t[ev: corpus B1]\tFAIL\n")},
		"rules/4.15.tsv":   {Data: []byte("BB .\tdeprecated\tuse B\t[ev: corpus B2]\tWARN\n")},
	}
	for ver, want := range map[string]int{"": 1, "4.14.0.162": 1, "4.15.6.20": 2} {
		rows, err := loadRows(fs, ver)
		if err != nil || len(rows) != want {
			t.Errorf("version %q: %d rows, err %v; want %d", ver, len(rows), err, want)
		}
	}
}
