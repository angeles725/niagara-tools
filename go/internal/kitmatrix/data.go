package kitmatrix

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	modulesStem  = "matrices/module-types"
	versionsStem = "matrices/niagara-versions"
)

type proof struct {
	Level    string `json:"level"` // offline or live
	What     string `json:"what"`
	File     string `json:"file"`     // repository-relative record; required for live
	Contains string `json:"contains"` // text of File that says it
}

type moduleRow struct {
	Type      string   `json:"type"`
	Scaffold  string   `json:"scaffold"`  // "" = no scaffold
	Templates []string `json:"templates"` // kit-relative
	Guides    []string `json:"guides"`    // kit-relative
	Tests     []string `json:"tests"`     // repository-relative
	Proof     proof    `json:"proof"`
	Gap       string   `json:"gap"`
}

type moduleData struct {
	Rows []moduleRow `json:"rows"`
}

type cite struct {
	File     string `json:"file"` // kit-relative card
	Contains string `json:"contains"`
}

type lineRow struct {
	Line   string `json:"line"`
	Java   string `json:"java"`
	Plugin string `json:"plugin"`
	Target string `json:"target"`
	Cites  []cite `json:"cites"`
}

type difference struct {
	Since  string `json:"since"`
	Change string `json:"change"`
	Action string `json:"action"`
	Cites  []cite `json:"cites"`
}

type affected struct {
	Line   string `json:"line"`   // version prefix: 4.14, 4.0, 3
	Before string `json:"before"` // first version that is not affected
	Fixed  string `json:"fixed"`  // "" = the source names no fix on this line; Note says so
	Note   string `json:"note"`
}

type cve struct {
	ID      string     `json:"id"`
	Summary string     `json:"summary"`
	Ranges  []affected `json:"ranges"`
	Sources []string   `json:"sources"`
	Checked string     `json:"checked"`
}

type versionData struct {
	Checked     string       `json:"checked"`
	Lines       []lineRow    `json:"lines"`
	Differences []difference `json:"differences"`
	CVEs        []cve        `json:"cves"`
}

// load reads <root>/<stem>.json into v. missing says the file could not be read; otherwise err is its content.
func load(root, stem string, v any) (missing bool, err error) {
	b, err := os.ReadFile(filepath.Join(root, stem+".json"))
	if err != nil {
		return true, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return false, dec.Decode(v)
}
