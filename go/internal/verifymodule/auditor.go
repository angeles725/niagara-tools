package verifymodule

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jarversion"
)

const auditorCheck = "auditor-tamper"

// auditorRefs are the members that switch the station's auditor off or replace it from inside the VM (the
// three names of lint-auditor-tamper, which reads source; this reads the constant pool, so a jar nobody here
// wrote is checked too, #1209): the general auditor has no permission check and Nre.auditor is a public static.
var auditorRefs = []struct {
	ref  jarversion.MemberRef
	name string
}{
	{jarversion.MemberRef{Class: "javax/baja/sys/Sys", Name: "setAuditor"}, "Sys.setAuditor"},
	{jarversion.MemberRef{Class: "com/tridium/sys/Nre", Name: "auditor"}, "Nre.auditor"},
	{jarversion.MemberRef{Class: "com/tridium/sys/Nre", Name: "setSecurityAuditor"}, "Nre.setSecurityAuditor"},
}

const auditorRule = " -- the general auditor has no permission check, so a module that switches it off leaves no audit trail" +
	" (types/security.md § 1.4)"

// auditorNames is the names of auditorRefs that class bytes refer to, "" for none or for bytes that are no
// class file (the bytecode row reports those).
func auditorNames(class []byte) string {
	refs, err := jarversion.MemberRefs(class)
	if err != nil {
		return ""
	}
	var names []string
	for _, a := range auditorRefs {
		for _, r := range refs {
			if r == a.ref {
				names = append(names, a.name)
				break
			}
		}
	}
	return strings.Join(names, ", ")
}

// auditorTamper reports every class of the jar whose constant pool refers to Sys.setAuditor, Nre.auditor or
// Nre.setSecurityAuditor, by class name and names. A clean jar prints no row, as rcbackup does. The row is a
// WARN (a class may be unreachable code or a test harness inside a vendor jar), a FAIL under --strict.
// Reflection and other indirect ways to the auditor are not seen.
func (r *run) auditorTamper() bool {
	var hits []string
	for _, c := range r.jar.classes() {
		data, err := jarversion.Read(r.jar.first[c])
		if err != nil {
			continue
		}
		if names := auditorNames(data); names != "" {
			hits = append(hits, strings.ReplaceAll(strings.TrimSuffix(c, ".class"), "/", ".")+" ("+names+")")
		}
	}
	if len(hits) == 0 {
		return true
	}
	noun := "class references"
	if len(hits) > 1 {
		noun = "classes reference"
	}
	detail := fmt.Sprintf("%d %s the station auditor setters: %s%s", len(hits), noun, strings.Join(hits, ", "), auditorRule)
	if r.strict {
		r.row("FAIL", auditorCheck, detail)
		return false
	}
	r.row("WARN", auditorCheck, detail)
	return true
}
