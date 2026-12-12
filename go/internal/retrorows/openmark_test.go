package retrorows

import "testing"

func TestOpenMark(t *testing.T) {
	for text, want := range map[string]string{
		"OPEN. a gap":                         "OPEN",
		"**OPEN.** a gap":                     "OPEN",
		"**OPEN** a gap":                      "OPEN",
		"OPEN":                                "OPEN",
		"OPEN (#710 verifier A4). many":       "OPEN",
		"DEFERRED 2026-11-23 (needs a bench)": "DEFERRED",
		"**DEFERRED 2026-11-23 (x)** more":    "DEFERRED",
		"PARTLY APPLIED 2026-11-17 (Δ9)":      "PARTLY APPLIED",
		"**PARTLY APPLIED 2026-11-17**":       "PARTLY APPLIED",
		"OPENED a thing":                      "",
		"OPEN-ended question":                 "",
		"DEFERREDX":                           "",
		"APPLIED 2026-01-02. ok":              "",
		"An OPEN question in the middle":      "",
		"open. lowercase is prose":            "",
		"":                                    "",
	} {
		if got := OpenMark(text); got != want {
			t.Errorf("OpenMark(%q) = %q, want %q", text, got, want)
		}
	}
}

// PARTLY APPLIED is open, never done: doneRe must not read the APPLIED inside it.
func TestPartlyAppliedIsNotDone(t *testing.T) {
	rows := Parse("## Deltas\n| Δ | Delta | Target | Token |\n|---|---|---|---|\n" +
		"| Δ1 | PARTLY APPLIED 2026-11-17. half | x | t |\n| Δ2 | APPLIED 2026-11-17. all | x | t |\n")
	if len(rows) != 2 || rows[0].Done != "" || rows[1].Done != "APPLIED" {
		t.Fatalf("rows %+v: want Δ1 not done, Δ2 APPLIED", rows)
	}
}

func TestWithoutOpenLeadStartsTheTitleWithTheChange(t *testing.T) {
	for in, want := range map[string]string{
		"PARTLY APPLIED 2026-11-15. The title states the range":                  "The title states the range",
		"OPEN (split out of #985 on 2026-12-11: no script yet). Ship a PoC":      "Ship a PoC",
		"**DEFERRED 2026-11-23 (needs a live station: (a) and b)** Integrator x": "Integrator x",
		"OPEN. `golden.Runner` has no re-record mode":                            "`golden.Runner` has no re-record mode",
		"Add a lint": "Add a lint",
		"OPEN":       "OPEN",
	} {
		if got := WithoutOpenLead(in); got != want {
			t.Errorf("WithoutOpenLead(%q) = %q, want %q", in, got, want)
		}
	}
}
