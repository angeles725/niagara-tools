package stubgen

import (
	"encoding/binary"
	"errors"
	"math"
	"unicode/utf16"
)

var errShort = errors.New("class file ends early")

// reader reads big-endian values; the first short read sticks in err and every later read returns zero.
type reader struct {
	b   []byte
	err error
}

func (r *reader) take(n int) []byte {
	if r.err != nil || n < 0 || len(r.b) < n {
		r.err = errShort
		return make([]byte, n&0xffff)
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out
}

func (r *reader) u1() int    { return int(r.take(1)[0]) }
func (r *reader) u2() int    { return int(binary.BigEndian.Uint16(r.take(2))) }
func (r *reader) u4() uint32 { return binary.BigEndian.Uint32(r.take(4)) }

// A constant pool entry: a string for Utf8, an index for Class/String, a number for the numeric tags.
type cpEntry struct {
	tag  int
	idx  int      // Class, String: the Utf8 index; NameAndType: name
	idx2 int      // NameAndType: descriptor
	utf  []uint16 // Utf8, as UTF-16 code units
	num  uint64   // Integer, Float, Long, Double: the raw bits
}

type pool []cpEntry

// readPool reads the constant pool; entry 0 is unused and a Long or Double takes two slots.
func readPool(r *reader) pool {
	n := r.u2()
	p := make(pool, n)
	for i := 1; i < n && r.err == nil; i++ {
		tag := r.u1()
		p[i].tag = tag
		switch tag {
		case 1:
			p[i].utf = decodeMUTF8(r.take(r.u2()))
		case 3, 4:
			p[i].num = uint64(r.u4())
		case 5, 6:
			p[i].num = uint64(r.u4())<<32 | uint64(r.u4())
			i++
		case 7, 8, 16, 19, 20:
			p[i].idx = r.u2()
		case 9, 10, 11, 12, 17, 18:
			p[i].idx, p[i].idx2 = r.u2(), r.u2()
		case 15:
			r.take(3)
		default:
			r.err = errors.New("unknown constant pool tag")
		}
	}
	return p
}

// decodeMUTF8 decodes the modified UTF-8 of class files (a NUL is C0 80, a supplementary character two 3-byte units).
func decodeMUTF8(b []byte) []uint16 {
	out := make([]uint16, 0, len(b))
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c < 0x80:
			out, i = append(out, uint16(c)), i+1
		case c&0xE0 == 0xC0 && i+1 < len(b):
			out, i = append(out, uint16(c&0x1F)<<6|uint16(b[i+1]&0x3F)), i+2
		case c&0xF0 == 0xE0 && i+2 < len(b):
			out, i = append(out, uint16(c&0x0F)<<12|uint16(b[i+1]&0x3F)<<6|uint16(b[i+2]&0x3F)), i+3
		default:
			out, i = append(out, 0xFFFD), i+1
		}
	}
	return out
}

func (p pool) str(i int) string {
	if i <= 0 || i >= len(p) {
		return ""
	}
	return string(utf16.Decode(p[i].utf))
}

// className is the internal name ("a/b/C") a Class entry points at.
func (p pool) className(i int) string {
	if i <= 0 || i >= len(p) {
		return ""
	}
	return p.str(p[i].idx)
}

func (p pool) float(i int) float64  { return float64(math.Float32frombits(uint32(p[i].num))) }
func (p pool) double(i int) float64 { return math.Float64frombits(p[i].num) }
