package stubcompile

import (
	"regexp"
	"strings"
)

const (
	throws  = " { throw new UnsupportedOperationException(); }"
	sysPkg  = "javax.baja.sys."
	slotMod = "public static final " + sysPkg
)

// primitive is how slotomatic types the accessors of a @NiagaraProperty whose type is a Baja value wrapper: the
// primitive (or String) the wrapper holds, `getDouble(p)` and `setDouble(p, v, null)` underneath. Every other type
// stays as written. (An action's parameterType and returnType are never
// mapped: `BBoolean ackAlarm(BRecord parameter)`.)
var primitive = map[string]string{"boolean": "boolean", "BBoolean": "boolean", "int": "int", "BInteger": "int",
	"long": "long", "BLong": "long", "float": "float", "BFloat": "float", "double": "double", "BDouble": "double",
	"String": "String", "BString": "String"}

// bType reads a slot type as slotomatic does: `baja:RelTime` and `RelTime` are BRelTime, `BRelTime` is itself.
func bType(t string) string {
	if i := strings.IndexByte(t, ':'); i >= 0 {
		return "B" + t[i+1:]
	}
	return t
}

func upper(name string) string { return strings.ToUpper(name[:1]) + name[1:] }

// members is the source slotomatic would write for t, less what the class body (masked) already declares by hand.
func members(t *target, body string) string {
	var b strings.Builder
	has := func(re string) bool { return regexp.MustCompile(re).MatchString(body) }
	method := func(name string) bool {
		return has(`[\w>\]]\s+` + name + `\s*\([^()]*\)\s*(?:throws\s+[\w.,\s]+)?\{`)
	}
	field := func(kind, name string) {
		if !has(`\b` + kind + `\s+` + name + `\s*[=;]`) {
			b.WriteString(" " + slotMod + kind + " " + name + " = null;")
		}
	}
	add := func(name, sig string) {
		if !method(name) {
			b.WriteString(" public " + sig + throws)
		}
	}
	for _, s := range t.slots {
		name := s.args["name"]
		if name == "" {
			continue
		}
		n := upper(name)
		switch s.kind {
		case "Property":
			typ := bType(s.args["type"])
			if p, ok := primitive[typ]; ok {
				typ = p
			} else if typ == "" {
				typ = sysPkg + "BValue"
			}
			field("Property", name)
			add("get"+n, typ+" get"+n+"()")
			add("set"+n, "void set"+n+"("+typ+" v)")
		case "Action":
			ret, param := "void", ""
			if r := s.args["returnType"]; r != "" {
				ret = bType(r)
			}
			if p := s.args["parameterType"]; p != "" {
				param = bType(p) + " parameter"
			}
			field("Action", name)
			add(name, ret+" "+name+"("+param+")")
		case "Topic":
			ev := sysPkg + "BValue"
			if e := s.args["eventType"]; e != "" {
				ev = bType(e)
			}
			field("Topic", name)
			add("fire"+n, "void fire"+n+"("+ev+" event)")
		}
	}
	if t.typed {
		if !has(`\bType\s+TYPE\b`) {
			b.WriteString(" " + slotMod + "Type TYPE = null;")
		}
		add("getType", sysPkg+"Type getType()")
	}
	return b.String()
}
