package stubgen

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// constLit renders pool entry i as a Java literal of the type desc names (a field descriptor).
func constLit(p pool, i int, desc string) string {
	if i <= 0 || i >= len(p) {
		return ""
	}
	e := p[i]
	switch desc {
	case "Z":
		return strconv.FormatBool(int32(e.num) != 0)
	case "B":
		return fmt.Sprintf("(byte) %d", int32(e.num))
	case "S":
		return fmt.Sprintf("(short) %d", int32(e.num))
	case "C":
		return fmt.Sprintf("(char) %d", int32(e.num))
	case "I":
		return strconv.FormatInt(int64(int32(e.num)), 10)
	case "J":
		return strconv.FormatInt(int64(e.num), 10) + "L"
	case "F":
		return floatLit(p.float(i), 32)
	case "D":
		return floatLit(p.double(i), 64)
	}
	if e.tag == 8 { // a String constant points at its Utf8 entry
		return javaString(p[e.idx].utf)
	}
	return ""
}

func floatLit(f float64, bits int) string {
	cls, suffix := "Double", "d"
	if bits == 32 {
		cls, suffix = "Float", "f"
	}
	switch {
	case math.IsNaN(f):
		return cls + ".NaN"
	case math.IsInf(f, 1):
		return cls + ".POSITIVE_INFINITY"
	case math.IsInf(f, -1):
		return cls + ".NEGATIVE_INFINITY"
	}
	text := strconv.FormatFloat(f, 'g', -1, bits)
	if bits == 64 && strings.ContainsAny(text, ".eE") {
		return text // already a double literal
	}
	return text + suffix
}

// javaString quotes UTF-16 code units as a Java string literal; anything but printable ASCII becomes a \u escape.
func javaString(u []uint16) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range u {
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(c))
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c >= 0x20 && c < 0x7f:
			b.WriteByte(byte(c))
		default:
			fmt.Fprintf(&b, `\u%04x`, c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
