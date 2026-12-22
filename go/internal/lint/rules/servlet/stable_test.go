package servlet

import (
	"reflect"
	"testing"
)

// #1798: a name is an object only while it keeps one value, and the user is only the request's caller.
func TestStableNames(t *testing.T) {
	const bit, k = "BPermissions.operatorWrite", "op.getUser().check(t, BPermissions.operatorWrite);\n"
	gate := denyOn("t")
	for _, body := range []string{
		gate + "t = other;\n" + w,
		denyOn("all[i]") + "i++;\nall[i].set(p, v, op);",
		denyOn("all[i]") + "all[++i].set(p, v, op);",
		"this.point = other;\nBComponent c = this.point;\n" + denyOn("t") + "c.set(p, v, op);",
		denyOn("((BComponent) c.get())") + "c.next();\n((BComponent) c.get()).set(p, v, op);",
		gate + "all.forEach(t -> t.set(p, v, op));",
		gate + "for (BComponent t : all) t.set(p, v, op);",
		"for (BComponent x : all) {\n" + denyOn("x") + "x = other;\nx.set(p, v, op);\n}",
		"records.forEach(r -> { r.getUser().check(t, " + bit + ");\n" + w + " });",
		"record.getUser().check(t, " + bit + ");\n" + w,
		"if (!owner.getPermissionsFor(t).hasOperatorWrite()) return;\n" + w,
		"op.getUser().check(t, need);\n" + w,
		"BPermissions need = BPermissions.operatorRead;\nif (!t.getPermissions(op).has(need)) return;\n" + w,
		"if (!t.getPermissions(new BasicContext()).hasOperatorWrite()) return;\n" + w,
		"Context cx = null;\nif (!t.getPermissions(cx).hasOperatorWrite()) return;\n" + w,
		"if (a) { {\n" + k + "} }\n" + w,
		gate + "u.rename(p, name, op);", "t.setFlags(p, 0, op);", "t.reorder(order, op);",
		"out: { if (a) break out; " + k + "}\n" + w,
		"out: synchronized (lock) { if (a) break out; " + k + "}\n" + w,
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, both) {
			t.Errorf("rows %v, want %v\n%s", got, both, body)
		}
	}
	for _, body := range []string{
		"int id = t.nextTicket();\n" + gate + w,
		"BUser u;\nu = op.getUser();\nu.check(t, " + bit + ");\n" + w,
		"getRequest().getUser().check(t, " + bit + ");\n" + w,
		"BPermissions need = BPermissions.make(\"rw\");\nif (!t.getPermissions(op).has(need)) return;\n" + w,
		"Context c = new BasicContext(op.getUser());\nif (!t.getPermissions(c).hasOperatorWrite()) return;\n" + w,
		"{\n" + k + "}\n" + w,
		"synchronized (lock) {\n" + k + "}\n" + w,
		"switch (m) { case 1: " + k + w + " break; }",
		"if (t.getPermissions(op).hasOperatorWrite()) { ok(); } else { return; }\n" + w,
		"if (a) {\nBComponent c = x;\n" + denyOn("c") + "c.set(p, v, op);\n} else {\nBComponent c = y;\n" + denyOn("c") + "c.set(p, v, op);\n}",
		"BComponent pt = find(op);\nBComponent c = pt;\n" + denyOn("c") + "pt.set(p, v, op);",
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, none) {
			t.Errorf("rows %v, want none\n%s", got, body)
		}
	}
}
