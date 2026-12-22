package servlet

import (
	"reflect"
	"testing"
)

// #1798 recheck: an alias of a reused name is not the new object; repeated and case-label user checks count.
func TestRecheck1798(t *testing.T) {
	gate := "OrdTarget ot = a;\nBComponent t = ot.get().asComponent();\not = b;\nif (!ot.canWrite()) return;\n"
	for _, body := range []string{
		gate + w,
		"BObject o = a;\nBComponent t = (BComponent) o;\no = b;\n" + denyOn("((BComponent) o)") + w,
		"BPermissions need = BPermissions.operatorRead;\nop.getUser().check(t, need);\n" + w,
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, both) {
			t.Errorf("rows %v, want %v\n%s", got, both, body)
		}
	}
	chk := "BUser user = op.getUser();\nuser.check(t, BPermissions.operatorWrite);\n" + w
	for _, body := range []string{
		"if (a) {\n" + chk + "\n} else {\n" + chk + "\n}",
		"switch (m) { case 1: op.getUser().check(t, BPermissions.operatorWrite); " + w + " break; }",
		"BComponent c = t;\n" + denyOn("t") + "c.set(p, v, op);",
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, none) {
			t.Errorf("rows %v, want none\n%s", got, body)
		}
	}
}
