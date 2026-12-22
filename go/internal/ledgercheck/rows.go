package ledgercheck

import (
	"slices"
	"strings"
)

// checkRow is LC4-LC10 over one data row of the Versions table that has the header's cell count.
func checkRow(c contract, r, sample []string, col map[string]int, classes map[string]bool, add func(sev, msg string)) {
	get := func(h string) string { return r[col[h]] }
	// Mutation: LC9-placeholder -- the template's sample row left in place reads as a real version
	// Mutation: LC9-failopen -- skipping every row with angle-bracket text leaves a real row unchecked
	if untouched := sameCells(r, sample); untouched || c.placeholderCell(r, sample) {
		add("WARN", "LC9: template placeholder left in the row (replace or delete it)")
		if untouched {
			return
		}
	}
	if get("Module") == "" || get("Version") == "" {
		add("FAIL", "LC4: empty Module or Version cell")
		return
	}
	// Mutation: LC5-status -- a free-text status hides a jar that was never deployed
	if st := get("Status"); !slices.Contains(c.statuses, st) {
		add("FAIL", "LC5: status "+st+" is not one of "+strings.Join(c.statuses, ", "))
	}
	if v, ok := col[niagaraCol]; ok && !niagaraOK(r[v], sample[v]) {
		add("FAIL", "LC10: niagara version "+r[v]+niagaraForm)
	}
	if d := get("Date"); !isoDate.MatchString(d) || !realDate(d) {
		add("FAIL", "LC6: date "+d+" is not a YYYY-MM-DD date")
	}
	// Mutation: LC7-class -- a class the ledger does not declare escapes the repeated-class escalation
	if cl := get("Class"); cl != none && !classes[cl] {
		add("FAIL", "LC7: class "+cl+" is not in the Root-cause classes table")
	}
	// Mutation: LC8-defect -- a defect with no class never counts toward a repeated class
	if get("Defect found") != none && (get("Root cause") == none || get("Class") == none) {
		add("FAIL", "LC8: a defect found with no Root cause and Class")
	}
}

// placeholderCell reports a cell that is still the template sample row's <...> placeholder of its column.
func (c contract) placeholderCell(r, sample []string) bool {
	for i, x := range r {
		if i < len(sample) && x == sample[i] && placeholder.MatchString(x) {
			return true
		}
	}
	return false
}
