package hotwrite_test

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/hotwrite"
)

func TestScanChecksOnlyCandidatesWithAllAccumulatorNames(t *testing.T) {
	var calls []string
	s := hotwrite.Scan{Check: func(f *javasrc.File, acc map[string]bool) []lint.Finding {
		if len(acc) != 4 || !acc["hours"] || !acc["total"] || !acc["left"] || !acc["balance"] {
			t.Fatalf("%s: accumulators %v", f.Path, acc)
		}
		calls = append(calls, f.Path)
		return nil
	}}
	s.Add(javasrc.NewFile("A.java", []string{"Property x = newProperty(0, 0d, null);"}))
	s.Add(javasrc.NewFile("B.java", []string{"// Property z = newProperty(0, 0d, null);", "hours[k] += dt; count += 1;"}))
	s.Add(javasrc.NewFile("C.java", []string{"Property\ty=newProperty(0, false, null);"}))
	s.Add(javasrc.NewFile("D.java", []string{"total = total + step;", "left -= delta;", "balance = balance - step;"}))
	if len(calls) != 0 {
		t.Fatal("checked a candidate before the last file")
	}
	if _, err := s.Finish(); err != nil || len(calls) != 2 || calls[0] != "A.java" || calls[1] != "C.java" {
		t.Fatalf("calls %v, error %v", calls, err)
	}
}
