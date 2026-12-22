package servlet

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/servletwriteguard"
)

// rows are the checks that both servlet rules report on src about the write itself: auth (lint-servlet) and
// no-target-permission (lint-servlet-write-guards).
func rows(t *testing.T, src string) []string {
	t.Helper()
	f := javasrc.NewFile("M/src/A.java", strings.Split(src, "\n"))
	a, err := Spec().Rule.Check(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := servletwriteguard.Spec().Tree.CheckTree([]*javasrc.File{f})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, fd := range append(a, b...) {
		if fd.Check == "auth" || fd.Check == "no-target-permission" {
			got = append(got, fd.Check)
		}
	}
	return got
}

var (
	none   = []string{}
	both   = []string{"auth", "no-target-permission"}
	target = []string{"no-target-permission"}
)

// post is a servlet whose doPost holds body; extra is more members of the class.
func post(body, extra string) string {
	return "public class A extends BWebServlet {\n  public void doPost(WebOp op) throws Exception {\n" + body + "\n  }\n" + extra + "\n}"
}

const (
	deny = "if (!t.getPermissions(op).hasOperatorWrite()) { op.getResponse().sendError(403); return; }\n"
	w    = "t.set(p, v, op);"
)

// TestAuthIsADecision: issue #1798. Only a permission check that stops the request before the write counts.
func TestAuthIsADecision(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       []string
	}{
		{"403 unless the target allows", deny + w, none},
		{"no brace", "if (!t.getPermissions(op).hasOperatorWrite()) return;\n" + w, none},
		{"throws", "if (!t.getPermissions(op).hasOperatorWrite()) throw new PermissionException();\n" + w, none},
		{"write inside the check", "if (t.getPermissions(op).hasOperatorWrite()) {\n" + w + "\n}", none},
		{"else of the refusal", "if (!t.getPermissions(op).hasOperatorWrite()) { op.getResponse().sendError(403); }\nelse { " + w + " }", none},
		{"refusal in the else", "if (t.getPermissions(op).hasOperatorWrite()) { ok(); } else { return; }\n" + w, none},
		{"one of several refusals", "if (t == null || !t.getPermissions(op).hasOperatorWrite()) return;\n" + w, none},
		{"kept in a boolean", "boolean may = t.getPermissions(op).hasOperatorWrite();\nif (!may) return;\n" + w, none},
		{"kept as permissions", "BPermissions p = t.getPermissions(op);\nif (p == null || !p.hasOperatorWrite()) return;\n" + w, none},
		{"the user's check on the target", "op.getUser().check(t, BPermissions.operatorWrite);\n" + w, none},
		{"the user's checkWrite on the target", "op.getUser().checkWrite(t, p);\n" + w, none},
		{"the user's permissions for the target", "if (!op.getUser().getPermissionsFor(t).hasOperatorWrite()) return;\n" + w, none},
		{"two refusals in one condition", "if (!t.getPermissions(op).hasOperatorWrite() || !ready) return;\n" + w, none},
		{"a superuser or the target", "if (!su.isSuperUser() && !t.getPermissions(op).hasOperatorWrite()) return;\n" + w, both},
		{"a parameter that may start true", "if (strict) may = t.getPermissions(op).hasOperatorWrite();\nif (!may) return;\n" + w, both},
		{"a check of a declared local", "BComponent t = find(op);\n" + deny + w, none},
		{"an unreadable check and a named one", "if (!find().getPermissions(op).hasOperatorWrite() || !o.getPermissions(op).hasOperatorWrite()) return;\n" + w, both},
		{"continue in a loop", "for (BComponent t : all) {\nif (!t.getPermissions(op).hasOperatorWrite()) continue;\n" + w + "\n}", none},
		{"the user's global bit", "if (!op.getUser().getPermissions().has(BPermissions.operatorWrite)) return;\n" + w, target},
		{"checkCanWrite", "if (!rbac.checkCanWrite(op)) { op.getResponse().sendError(403); return; }\n" + w, target},

		{"the user is only logged", "LOG.info(op.getUser().getUsername());\n" + w, both},
		{"a bare user test", "if (op.getUser() == null) { op.getResponse().sendError(401); return; }\n" + w, both},
		{"the check is only logged", "LOG.fine(\"\" + t.getPermissions(op).hasOperatorWrite());\n" + w, both},
		{"the check stops nothing", "if (!t.getPermissions(op).hasOperatorWrite()) { op.getResponse().sendError(403); }\n" + w, both},
		{"a conditional return", "if (!t.getPermissions(op).hasOperatorWrite()) { if (strict) return; }\n" + w, both},
		{"the check comes late", w + "\n" + deny, both},
		{"weakened by and", "if (strict && !t.getPermissions(op).hasOperatorWrite()) return;\n" + w, both},
		{"widened by or", "if (admin || t.getPermissions(op).hasOperatorWrite()) {\n" + w + "\n}", both},
		{"inverted", "if (t.getPermissions(op).hasOperatorWrite()) return;\n" + w, both},
		{"only on one path", "if (strict) {\n" + deny + "}\n" + w, both},
		{"else if", "if (quick) { a(); } else if (!t.getPermissions(op).hasOperatorWrite()) { return; }\n" + w, both},
		{"the boolean is overwritten", "boolean may = t.getPermissions(op).hasOperatorWrite();\nmay = true;\nif (!may) return;\n" + w, both},
		{"a swallowed refusal", "try { op.getUser().check(t, BPermissions.operatorWrite); }\ncatch (PermissionException e) { LOG.fine(\"no\"); }\n" + w, both},
		{"a read bit", "if (!t.getPermissions(op).hasOperatorRead()) return;\n" + w, both},
		{"a null Context", "if (!t.getPermissions(null).hasOperatorWrite()) return;\n" + w, both},
		{"the servlet's own", "if (!getPermissions(op).hasOperatorWrite()) return;\n" + w, both},
		{"check of this", "op.getUser().check(this, BPermissions.operatorWrite);\n" + w, both},
		{"a check the lint cannot read", "if (!Gate.allows(t.getPermissions(op))) return;\n" + w, both},
		{"a boolean that starts true", "boolean may = true;\nif (strict) may = t.getPermissions(op).hasOperatorWrite();\nif (!may) return;\n" + w, both},
		{"a boolean that starts false", "boolean may = false;\ntry { may = t.getPermissions(op).hasOperatorWrite(); } catch (Exception e) { }\nif (!may) return;\n" + w, both},
		{"another case of a switch", "switch (k) {\ncase 1:\n" + deny + "break;\ncase 2:\n" + w + "\n}", both},
		{"one of two targets", "if (!a.getPermissions(op).hasOperatorWrite() && !b.getPermissions(op).hasOperatorWrite()) return;\na.set(p, v, op);", both},
		{"the user's bit and another target", "if (!op.getUser().getPermissions().has(BPermissions.operatorWrite) || !o.getPermissions(op).hasOperatorWrite()) return;\n" + w, target},
		{"a write in a lambda", "run(() -> set(p, v));", both},
	} {
		if got := rows(t, post(c.body, "")); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: rows %v, want %v\n%s", c.name, got, c.want, c.body)
		}
	}
}

// TestEveryWriteCall: issue #1798. One list of write calls serves both rules.
func TestEveryWriteCall(t *testing.T) {
	for _, body := range []string{
		"t.setBoolean(p, true, op);", "t.invoke(action, null, op);", "t.remove(p, op);", "t.remove(\"name\");",
		"t.add(\"name\", BString.make(v), op);", "t.add(\"name\", v);", "t.setString(p, v, op);", "t\n.set(p,\nv, op);",
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, both) {
			t.Errorf("%q: rows %v, want %v", body, got, both)
		}
		if got := rows(t, post(deny+body, "")); !reflect.DeepEqual(got, none) {
			t.Errorf("checked %q: rows %v, want none", body, got)
		}
	}
	for _, body := range []string{
		"List<String> l = new ArrayList<>();\nl.add(v);", "Map<String, List<String>> m = new HashMap<>();\nm.remove(v);",
		"Set<String> s = new HashSet<>();\ns.remove(v);", "rows.add(read(path, op));", "it.remove();", "list.add(0, v);",
		"ref.set(v);", "ps.setInt(1, 5);",
	} {
		if got := rows(t, post(body, "")); !reflect.DeepEqual(got, none) {
			t.Errorf("%q: rows %v, want none", body, got)
		}
	}
}

// TestUnqualifiedWrite: an unqualified call writes the servlet itself. It counts in a method that takes the
// request, not in a generated slot setter or another of the component's own methods.
func TestUnqualifiedWrite(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"its value returned", "Property make(WebOp op, String n) { return add(n, v); }", target},
		{"a generated setter", "public void setServletName(String v) { setString(servletName, v, null); }", none},
		{"a declaration", "List<String> add(String a, String b) { return null; }", none},
		{"the list of a plain type", "void a(WebOp op) { AgentList list = views(op); list.remove(v); list.add(i, v); }", none},
	} {
		src := "public class A extends BWebServlet {\n" + c.src + "\n}"
		if got := rows(t, src); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: rows %v, want %v", c.name, got, c.want)
		}
	}
}

// TestHelpers: a gate helper declared in the file counts only when it cannot answer yes without the check.
func TestHelpers(t *testing.T) {
	call := "if (!requireTargetWrite(t, p, op)) return;\n" + w
	helper := func(body string) string {
		return "  static boolean requireTargetWrite(BComponent x, Property p, Context cx) {\n" + body + "\n  }"
	}
	for _, c := range []struct {
		name, helper string
		want         []string
	}{
		{"returns the check", "return cx != null && x.getPermissions(cx).hasOperatorWrite();", none},
		{"refuses first", "if (!x.getPermissions(cx).hasOperatorWrite()) { return false; }\nreturn (x.getFlags(p) & Flags.OPERATOR) != 0;", none},
		{"always yes", "LOG.fine(\"\" + x.getPermissions(cx).hasOperatorWrite());\nreturn true;", both},
		{"yes on one path", "if (cx == admin) return true;\nreturn x.getPermissions(cx).hasOperatorWrite();", both},
		{"checks another object", "return other.getPermissions(cx).hasOperatorWrite();", both},
	} {
		if got := rows(t, post(call, helper(c.helper))); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: rows %v, want %v", c.name, got, c.want)
		}
	}
}

// TestGuideTemplate: the code of types/servlet-write.md passes both rules, and stops passing without its check.
func TestGuideTemplate(t *testing.T) {
	md, err := os.ReadFile("../../../../../build-n4-module-kit/types/servlet-write.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(md), "```java\n")
	code, _, ok2 := strings.Cut(rest, "\n```")
	if !ok || !ok2 {
		t.Fatal("no java block in the guide")
	}
	if got := rows(t, code); !reflect.DeepEqual(got, none) {
		t.Errorf("the template: rows %v, want none", got)
	}
	for name, cut := range map[string]string{
		"no call of the gate": "if (!requireTargetWrite(target, prop, op)) {",
		"a gate that allows":  "if (!target.getPermissions(cx).hasOperatorWrite()) {",
	} {
		mutated := strings.Replace(code, cut, "if (prop == null) {", 1)
		if mutated == code {
			t.Fatalf("%s: the template has no %q", name, cut)
		}
		if got := rows(t, mutated); !reflect.DeepEqual(got, both) {
			t.Errorf("%s: rows %v, want %v", name, got, both)
		}
	}
}
