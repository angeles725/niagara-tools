package runtimelab

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Statuses of one experiment.
const (
	stObserved     = "observed"
	stInconclusive = "inconclusive"
	stSkipped      = "skipped"
	stFailed       = "failed"
	stChecklist    = "checklist"
)

// report is the JSON file of one experiment: the raw observations, and the sessions they were read from.
type report struct {
	N        int            `json:"experiment"`
	Gap      string         `json:"gap"`
	Title    string         `json:"title"`
	Status   string         `json:"status"`
	Note     string         `json:"note,omitempty"`
	Obs      map[string]any `json:"observations"`
	Sessions []*session     `json:"sessions"`
}

func newReport(e experiment) *report {
	return &report{N: e.n, Gap: e.gap(), Title: e.title, Status: stObserved, Obs: map[string]any{}}
}

// headline is the one line the summary shows for a report.
func (rp *report) headline() string {
	switch {
	case rp.Note != "":
		return rp.Note
	case rp.Obs["reading"] != nil:
		return fmt.Sprint(rp.Obs["reading"])
	}
	return ""
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// summaryRow maps one experiment to its gap and report file.
type summaryRow struct {
	Experiment int    `json:"experiment"`
	Gap        string `json:"gap"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Report     string `json:"report,omitempty"`
	Headline   string `json:"headline,omitempty"`
}

// files writes the report of every experiment run, the checklist of the others and summary.json, and prints the
// summary table. endState says whether the station ended as it started.
func (r *run) files(reps []*report, endState string) error {
	if err := os.MkdirAll(r.o.out, 0o755); err != nil {
		return err
	}
	var rows []summaryRow
	var checklist []string
	for _, e := range catalog(&r.o) {
		if !r.o.wants(e.n) {
			continue
		}
		row := summaryRow{Experiment: e.n, Gap: e.gap(), Title: e.title, Status: stChecklist,
			Headline: "operator checklist: " + e.manual}
		if e.manual != "" {
			checklist = append(checklist, checklistText(e))
		}
		for _, rp := range reps {
			if rp.N != e.n {
				continue
			}
			name := fmt.Sprintf("exp-%d.json", e.n)
			if err := writeJSON(filepath.Join(r.o.out, name), rp); err != nil {
				return err
			}
			row.Status, row.Report, row.Headline = rp.Status, name, rp.headline()
		}
		rows = append(rows, row)
		fmt.Fprintf(r.s.Out, "%s  %-12s %s\n", row.Gap, row.Status, row.Headline)
	}
	if len(checklist) > 0 {
		text := "# Operator checklist (experiments the runner cannot run)\n\n" + strings.Join(checklist, "\n")
		if err := os.WriteFile(filepath.Join(r.o.out, "checklist.md"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	fmt.Fprintf(r.s.Out, "end state: %s\nreports: %s\n", endState, r.o.out)
	return writeJSON(filepath.Join(r.o.out, "summary.json"), map[string]any{"station": r.o.station,
		"lab_parent": r.o.parent, "experiments": rows, "end_state": endState})
}

func checklistText(e experiment) string {
	b := fmt.Sprintf("## %s  %s\n\nNeeds: %s.\n\n", e.gap(), e.title, e.manual)
	for i, s := range e.steps {
		b += fmt.Sprintf("%d. %s\n", i+1, s)
	}
	return b + "\nFile the result as `[CERT-live]` evidence (build-n4-module-kit/labs/README.md).\n"
}
