package stubgen

import (
	"strconv"
	"strings"
)

// zero is the initializer a stub gives a final field that has no constant value.
func zero(desc string) string {
	switch desc[0] {
	case 'Z':
		return "false"
	case 'L', '[':
		return "null"
	}
	return "0"
}

func (e *emitter) fields(c *Class, k kind, ind string) {
	iface := k == kInterface || k == kAnnotation
	for _, f := range c.Fields {
		if f.Access&(accSynthetic|accEnum|accPrivate) != 0 || (!iface && f.Access&(accPublic|accProtected) == 0) {
			continue
		}
		e.annots(f.Annots, ind)
		mods := ""
		if !iface {
			mods = visibility(f.Access)
			if f.Access&accStatic != 0 {
				mods += "static "
			}
			if f.Access&accFinal != 0 {
				mods += "final "
			}
		}
		line := ind + mods + FieldType(orDesc(f.Sig, f.Desc)) + " " + f.Name
		switch {
		case f.Const != "":
			line += " = " + f.Const
		case f.Access&accFinal != 0 || iface:
			line += " = " + zero(f.Desc)
		}
		e.b.WriteString(line + ";\n")
	}
}

func orDesc(sig, desc string) string {
	if sig != "" {
		return sig
	}
	return desc
}

// params renders a parameter list with generated names; a varargs method's last array becomes T....
func params(types []string, varargs bool) string {
	out := make([]string, len(types))
	for i, t := range types {
		if varargs && i == len(types)-1 && strings.HasSuffix(t, "[]") {
			t = t[:len(t)-2] + "..."
		}
		out[i] = t + " p" + strconv.Itoa(i)
	}
	return strings.Join(out, ", ")
}

func throwsClause(sig []string, attr []string) string {
	if len(sig) == 0 {
		for _, t := range attr {
			sig = append(sig, javaName(t))
		}
	}
	if len(sig) == 0 {
		return ""
	}
	return " throws " + strings.Join(sig, ", ")
}

func (e *emitter) methods(c *Class, k kind, ind string) {
	iface := k == kInterface || k == kAnnotation
	for _, m := range c.Methods {
		if m.Name == "<init>" || m.Name == "<clinit>" || m.Access&(accSynthetic|accBridge|accPrivate) != 0 {
			continue
		}
		if !iface && m.Access&(accPublic|accProtected) == 0 || k == kEnum && isEnumBuiltin(c, m) {
			continue
		}
		ms := ParseMethod(orDesc(m.Sig, m.Desc))
		e.annots(m.Annots, ind)
		abstract := m.Access&accAbstract != 0 && k != kEnum
		mods := ""
		if !iface {
			mods = visibility(m.Access)
		}
		if m.Access&accStatic != 0 {
			mods += "static "
		} else if iface && !abstract {
			mods += "default "
		}
		if !iface && abstract {
			mods += "abstract "
		}
		if !iface && m.Access&accFinal != 0 {
			mods += "final "
		}
		if ms.TypeParams != "" {
			mods += ms.TypeParams + " "
		}
		head := ind + mods + ms.Ret + " " + m.Name + "(" + params(ms.Params, m.Access&accVarargs != 0) + ")"
		head += throwsClause(ms.Throws, m.Throws)
		switch {
		case m.Default != nil:
			v, _ := e.value(*m.Default)
			e.b.WriteString(head + " default " + v + ";\n")
		case abstract:
			e.b.WriteString(head + ";\n")
		default:
			e.b.WriteString(head + " " + throwBody + "\n")
		}
	}
}

// isEnumBuiltin: values() and valueOf(String) are synthesized by the compiler for every enum.
func isEnumBuiltin(c *Class, m Member) bool {
	return m.Access&accStatic != 0 && (m.Name == "values" && strings.HasPrefix(m.Desc, "()[L") ||
		m.Name == "valueOf" && strings.HasPrefix(m.Desc, "(Ljava/lang/String;)L"+c.Name+";"))
}
