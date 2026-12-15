package kitdoctor

import (
	"encoding/json"
	"fmt"
	"io"
)

func count(rows []Row) (pass, warn, fail int) {
	for _, r := range rows {
		switch r.Status {
		case Pass:
			pass++
		case Warn:
			warn++
		default:
			fail++
		}
	}
	return
}

// RenderText prints one row per check, the fix on its own line under every row that is not a PASS, then a total.
func RenderText(w io.Writer, rows []Row) {
	for _, r := range rows {
		fmt.Fprintf(w, "%s  %-26s %s\n", r.Status, r.Check, r.Detail)
		if r.Status != Pass && r.Fix != "" {
			fmt.Fprintf(w, "      fix: %s\n", r.Fix)
		}
	}
	p, wn, f := count(rows)
	fmt.Fprintf(w, "doctor: %d checks: %d PASS, %d WARN, %d FAIL\n", len(rows), p, wn, f)
}

// RenderJSON prints {"rows": [...], "summary": {...}, "exit": N} with the exit code the run ends with.
func RenderJSON(w io.Writer, rows []Row, strict bool) error {
	p, wn, f := count(rows)
	doc := struct {
		Rows    []Row          `json:"rows"`
		Summary map[string]int `json:"summary"`
		Exit    int            `json:"exit"`
	}{rows, map[string]int{"pass": p, "warn": wn, "fail": f}, ExitCode(rows, strict)}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
