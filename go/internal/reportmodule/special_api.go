package reportmodule

import "strings"

// apiInventory is toolbelt/api-inventory.sh on the module root with the build's target version (issue #1266): its SUMMARY row is
// relayed as one ADVISORY row, the module's API summary line; the other rows (the packages, every com.tridium use, the reflection
// uses) stay with the tool. It reads and fixes nothing and never changes the verdict. A module with no *.java under a part's src/
// is a SKIP row, any other exit 3 an env fault.
func (r *report) apiInventory(a artifact) {
	const check = "api-inventory"
	out, code, ok := r.x.member(check, "--version", r.o.targetVersion, a.dir)
	if r.truncated(a.name, check, check+".sh", ok) {
		return
	}
	switch {
	case code == 3 && strings.Contains(out, "no *.java under a part's src/"):
		r.emit(a.name, skip, check, "no *.java under a part's src/")
	case code != 0:
		r.envFault(a.name, check, envDetail(code, out, "INFO  |ADVISORY  |SUMMARY  |ERROR  "))
	default:
		for _, w := range parseRows(out, filter{sel: "SUMMARY", mode: whole}) {
			r.emit(a.name, advisory, check, w.detail)
		}
	}
}
