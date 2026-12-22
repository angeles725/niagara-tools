package adaptercfgdefault

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// value is an evaluated default: a number or a boolean.
type value struct {
	num    float64
	isBool bool
	b      bool
}

func (v value) String() string {
	if v.isBool {
		return strconv.FormatBool(v.b)
	}
	return strconv.FormatFloat(v.num, 'f', -1, 64)
}

// fieldDefault is a field's default: its literal initializer, or 0/false for a numeric/boolean field with none.
func fieldDefault(toks []javasrc.Token, fd javasrc.Field) (value, bool) {
	if fd.Init[0] >= fd.Init[1] {
		switch fd.Type {
		case "boolean":
			return value{isBool: true}, true
		case "int", "long", "double", "float", "short", "byte":
			return value{}, true
		}
		return value{}, false
	}
	init := toks[fd.Init[0]:fd.Init[1]]
	var b strings.Builder
	for _, t := range init {
		if t.Text == "," {
			return value{}, false // several declarators: the range is every declarator's
		}
		b.WriteString(t.Text)
	}
	return literal(b.String())
}

var (
	propName = regexp.MustCompile(`\bname\s*=\s*"([^"]+)"`)
	propDef  = regexp.MustCompile(`\bdefaultValue\s*=\s*"((?:[^"\\]|\\.)*)"`)
	relTime  = regexp.MustCompile(`^BRelTime\.make(|Seconds|Minutes|Hours)\((-?[0-9]+)L?\)$`)
)

// relScale is the milliseconds per unit of each BRelTime factory.
var relScale = map[string]float64{"": 1, "Seconds": 1000, "Minutes": 60000, "Hours": 3600000}

// property is the name and evaluated default of one @NiagaraProperty annotation text.
func property(text string) (slot, string, bool) {
	n, d := propName.FindStringSubmatch(text), propDef.FindStringSubmatch(text)
	if n == nil || d == nil {
		return slot{}, "", false
	}
	def := strings.TrimSpace(d[1])
	if m := relTime.FindStringSubmatch(def); m != nil {
		x, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return slot{}, "", false
		}
		return slot{def: value{num: x * relScale[m[1]]}, rel: true}, n[1], true
	}
	v, ok := literal(def)
	return slot{def: v}, n[1], ok
}

// literal evaluates a Java number literal (sign, suffix and underscores allowed) or true/false.
func literal(s string) (value, bool) {
	switch s {
	case "true", "false":
		return value{isBool: true, b: s == "true"}, true
	}
	t := strings.ReplaceAll(s, "_", "")
	if strings.HasPrefix(t, "0x") || strings.HasPrefix(t, "-0x") {
		n, err := strconv.ParseInt(strings.TrimRight(t, "lL"), 0, 64)
		return value{num: float64(n)}, err == nil
	}
	t = strings.TrimRight(t, "lLdDfF")
	n, err := strconv.ParseFloat(t, 64)
	return value{num: n}, err == nil && t != ""
}

// convert is the slot default as the adapter hands it to the field: a BRelTime only through getMillis (ms) or
// getSeconds (s), any other slot only as read.
func convert(s slot, conv string) (value, bool) {
	switch {
	case s.rel && conv == "getMillis":
		return s.def, true
	case s.rel && conv == "getSeconds":
		return value{num: float64(int64(s.def.num) / 1000)}, true
	case !s.rel && conv == "":
		return s.def, true
	}
	return value{}, false
}
