package servlet

import (
	"reflect"
	"strings"
	"testing"
)

// denyOn refuses without the write permission on the object the expression x names.
func denyOn(x string) string {
	return "if (!" + x + ".getPermissions(op).hasOperatorWrite()) return;\n"
}

// TestSilentWrites: a check guards a write only when both name the same object. Each body gives both rows.
func TestSilentWrites(t *testing.T) {
	ot := "OrdTarget ot = ord.resolve(base, Context.nullContext);\n"
	for _, body := range []string{
		denyOn("getService()") + w, denyOn("Sys.getStation()") + w, denyOn("SERVICE") + w,
		"if (!op.getUser().getPermissionsFor(getComponent()).hasOperatorWrite()) return;\n" + w,
		deny + "getOther().set(p, v, op);", deny + "set(p, v, op);", deny + "SERVICE.set(p, v, op);",
		denyOn("pair.source") + "pair.dest.set(p, v, op);",
		denyOn("service.getConfig()") + "service.getAlarms().set(p, v, op);",
		denyOn("src[i]") + "dst[i].set(p, v, op);", denyOn("getService(op)") + "resolve(path, op).set(p, v, op);",
		denyOn("points.get(name)") + "configs.get(name).set(p, v, op);",
		denyOn("BOrd.make(a).get(base, op)") + "BOrd.make(b).get(base, op).set(p, v, op);",
		denyOn("folder") + "((BComponent) folder.get(n)).set(p, v, op);",
		denyOn("t.getParent().asComponent()") + w, deny + "t.get(n).asComponent().set(p, v, op);",
		deny + "((BComponent) t.getParent()).remove(p, op);",
		"if (!t.getPermissions(Context.nullContext).hasOperatorWrite()) return;\n" + w,
		"if (!t.getPermissions((Context) null).hasOperatorWrite()) return;\n" + w,
		"if (!t.getPermissions((javax.baja.sys.Context) null).hasOperatorWrite()) return;\n" + w,
		ot + "if (!ot.canWrite()) return;\nBComponent t = (BComponent) ot.get();\n" + w,
		"if (!t.getPermissions(op).hasOperatorInvoke()) return;\n" + w,
		"op.getUser().checkInvoke(t, a);\n" + w, "if (!t.canInvoke()) return;\n" + w,
		"if (!t.getPermissions(op).has(BPermissions.make(\"r\"))) return;\n" + w,
		"audit.checkWrite(t, v);\n" + w, "this.checkWrite(op, t);\nresolve(op).set(p, v, op);",
		"audit.check(t, BPermissions.operatorWrite);\n" + w, "op.getUser().check(t, BPermissions.operatorRead);\n" + w,
		denyOn("root.get(\"alarm\")") + "alarm.set(p, v, op);", "if (!getLogFile().canWrite()) return;\n" + w,
		"if (!role.getPermissions().has(BPermissions.operatorWrite)) return;\n" + w,
		deny + "getOther().forEach(x);\nnames.forEach(o::remove);", "names.forEach(t::remove);",
		// a name is not an object
		denyOn("t") + "pair.t.set(p, v, op);", denyOn("pair.t") + w,
		"BComponent x = (BComponent) it.next();\n" + denyOn("x") + "BComponent y = (BComponent) it.next();\ny.set(p, v, op);",
		"BComponent t = (BComponent) obj;\nt = other;\n" + denyOn("obj") + w,
		denyOn("obj") + "if (quick) {\nBComponent t = (BComponent) obj;\n}\n" + w,
		"BUser u = find(name);\nu.check(t, BPermissions.operatorWrite);\n" + w,
		// a try that may go on after a refusal
		"try { op.getUser().check(t, BPermissions.operatorWrite); }\ncatch (PermissionException e) { return; }\ncatch (Exception e) { }\n" + w,
		"try { op.getUser().check(t, BPermissions.operatorWrite); }\ncatch (PermissionException e) { return; }\nfinally { " + w + " }",
		"try { if (t.getPermissions(op).hasOperatorWrite()) log(); }\ncatch (Exception e) { return; }\n" + w,
		"try { if (strict) { op.getUser().check(t, BPermissions.operatorWrite); } }\ncatch (PermissionException e) { return; }\n" + w,
		"if (t.getPermissions(op).hasOperatorWrite() == false) log();\n" + w,
		"if (t.getPermissions(op).hasOperatorWrite() == true) return;\n" + w,
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, both) {
			t.Errorf("rows %v, want %v\n%s", got, both, body)
		}
	}
}

// TestSameObject: the correct forms of the same rules.
func TestSameObject(t *testing.T) {
	caught := "try { op.getUser().check(t, BPermissions.operatorWrite); }\n" +
		"catch (PermissionException e) { op.getResponse().sendError(403); return; }\n"
	for _, body := range []string{
		caught + w, strings.Replace(caught, "try {", "try { try {", 1) + "} finally { done(); }\n" + w,
		"try { " + deny + "} finally { done(); }\n" + w,
		"OrdTarget ot = ord.resolve(base, op);\nif (!ot.canWrite()) return;\nBComponent t = (BComponent) ot.get();\n" + w,
		denyOn("obj") + "BComponent t = (BComponent) obj;\n" + w, "BComponent t = obj.asComponent();\n" + denyOn("t") + "obj.set(p, v, op);",
		"BComponent t = ref.getComponent();\n" + denyOn("ref") + w,
		denyOn("((BComponent) this.t)") + "this.t.set(p, v, op);", deny + "((BComponent) t).set(p, v, op);",
		denyOn("pair.dest") + "pair.dest.set(p, v, op);", denyOn("folder.get(n)") + "((BComponent) folder.get(n)).set(p, v, op);",
		denyOn("root.get(\"alarm\")") + "root.get(\"alarm\").set(p, v, op);",
		"OrdTarget ot = ord.resolve(base, op);\nif (!ot.canWrite()) return;\n((BComponent) ot.get()).set(p, v, op);",
		"BUser u = op.getUser();\nBPermissions need = BPermissions.operatorWrite;\nu.check(t, need);\n" + w, "BUser u = (BUser) op.getUser();\nu.checkWrite(t, p);\n" + w,
		"op.getUser().check(t, BPermissions.operatorWrite);\n" + w,
		"op.getUser().checkInvoke(t, a);\nt.invoke(a, null, op);", "if (!t.canInvoke()) return;\nt.invoke(a, null, op);",
		"if (!t.getPermissions(op).hasOperatorInvoke()) return;\nt.invoke(a, null, op);",
		"if (!t.getPermissions(op).has(BPermissions.make(\"rw\"))) return;\n" + w,
		"if (t.getPermissions(op).hasOperatorWrite() == false) return;\n" + w,
		"if (false == t.getPermissions(op).hasOperatorWrite()) return;\n" + w,
		"if (t.getPermissions(op).hasOperatorWrite() == true) { " + w + " }",
		deny + "names.forEach(t::remove);", "List<String> l = new ArrayList<>();\nnames.forEach(l::add);\nnames.forEach(ArrayList::add);",
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, none) {
			t.Errorf("rows %v, want none\n%s", got, body)
		}
	}
}
