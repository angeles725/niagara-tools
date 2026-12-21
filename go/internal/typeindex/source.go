package typeindex

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// docSource Java files carry the slots of a BComponent subclass as annotations (@NiagaraProperty, @NiagaraAction,
// @NiagaraTopic), with the default as a Java expression in a string. Only the annotation attributes name, type,
// parameterType, eventType, defaultValue and flags are read, as the strings they are.

var (
	pkgRe   = regexp.MustCompile(`(?m)^\s*package\s+([\w.]+)\s*;`)
	annoRe  = regexp.MustCompile(`@Niagara(Property|Action|Topic)\s*\(`)
	attrKey = regexp.MustCompile(`^\s*(\w+)\s*=\s*`)
	kinds   = map[string]string{"Property": Property, "Action": Action, "Topic": Topic}
)

// Annotation is one @NiagaraProperty, @NiagaraAction or @NiagaraTopic of Java text: its kind, its attributes as
// strings and the byte offset of its "@".
type Annotation struct {
	Kind   string
	Attrs  map[string]string
	Offset int
}

// Annotations lists the slot annotations of code (Java with its comments blanked, as javasrc.Strip leaves it), in
// source order. An annotation whose parentheses never close is left out.
func Annotations(code string) []Annotation {
	var out []Annotation
	for _, loc := range annoRe.FindAllStringSubmatchIndex(code, -1) {
		if args, ok := balanced(code, loc[1]-1); ok {
			out = append(out, Annotation{Kind: kinds[code[loc[2]:loc[3]]], Attrs: attrs(args), Offset: loc[0]})
		}
	}
	return out
}

// parseSource adds to x the slot declarations and defaults of one docSource file named name (BFoo.java). A slot with
// no bajadoc entry is added; one with an entry takes the default, and the flags its bajadoc does not state. It returns the number of defaults read.
func parseSource(name string, lines []string, x *Index) int {
	stripped, _ := javasrc.Strip(lines)
	code := strings.Join(stripped, "\n")
	m := pkgRe.FindStringSubmatch(code)
	if m == nil || !strings.Contains(code, "@Niagara") {
		return 0
	}
	class := m[1] + "." + strings.TrimSuffix(name, ".java")
	n := 0
	for _, an := range Annotations(code) {
		at, slotName := an.Attrs, an.Attrs["name"]
		if slotName == "" {
			continue
		}
		c := x.Classes[class]
		if c.Slots == nil {
			c.Slots = map[string]Slot{}
		}
		s, had := c.Slots[slotName]
		if !had {
			s.Kind = an.Kind
		}
		if s.Type == "" {
			s.Type = at["type"] + at["parameterType"] + at["eventType"]
		}
		if d, ok := at["defaultValue"]; ok && s.Kind != Topic {
			s.Default = d
			n++
		}
		if s.Flags == "" {
			s.Flags = sourceFlags(at["flags"])
		}
		c.Slots[slotName] = s
		x.Classes[class] = c
	}
	return n
}

// balanced is the text between the "(" at code[open] and its matching ")", string literals skipped.
func balanced(code string, open int) (string, bool) {
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '"':
			for i++; i < len(code) && code[i] != '"'; i++ {
				if code[i] == '\\' {
					i++
				}
			}
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return code[open+1 : i], true
			}
		}
	}
	return "", false
}

// attrs splits an annotation's argument text at its top-level commas into key = value; a string literal value (or a
// "a" + "b" chain of them) is unquoted, anything else is kept as written.
func attrs(args string) map[string]string {
	out := map[string]string{}
	for _, part := range splitTop(args) {
		m := attrKey.FindStringSubmatch(part)
		if m == nil {
			continue
		}
		out[m[1]] = value(strings.TrimSpace(part[len(m[0]):]))
	}
	return out
}

func splitTop(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			for i++; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '(', '{', '[':
			depth++
		case ')', '}', ']':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

var litChain = regexp.MustCompile(`^"(?:[^"\\]|\\.)*"(?:\s*\+\s*"(?:[^"\\]|\\.)*")*$`)

func value(v string) string {
	if !litChain.MatchString(v) {
		return v
	}
	var b strings.Builder
	for _, lit := range regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`).FindAllStringSubmatch(v, -1) {
		b.WriteString(strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(lit[1]))
	}
	return b.String()
}
