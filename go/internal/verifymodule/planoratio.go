package verifymodule

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	aspectRe   = rx(`aspect-ratio:[[:space:]]*[^;{}]+`)
	aspectHead = regexp.MustCompile(`aspect-ratio:[[:space:]]*`)
)

// ratioTolerance is the relative difference a*d vs b*c within which two ratios agree: float rounding
// only. The bash compared integers exactly, which a decimal viewBox (1920.5) cannot be.
const ratioTolerance = 1e-9

// unless prints a FAIL row with msg unless a/b == c/d (a*d == b*c in float, within ratioTolerance).
// Every operand is a number: digits (IMG_W/IMG_H, the PNG size, an aspect-ratio) or a viewBox value
// positive() accepted.
func (p *planoRun) unless(a, b, c, d, msg string) {
	var v [4]float64
	for i, x := range []string{a, d, b, c} {
		v[i], _ = strconv.ParseFloat(x, 64)
	}
	l, r := v[0]*v[1], v[2]*v[3]
	if math.Abs(l-r) > ratioTolerance*math.Max(math.Abs(l), math.Abs(r)) {
		p.row("FAIL", msg)
		p.fail = true
	}
}

// positive is whether s is an SVG viewBox width or height the check can use: a finite number > 0.
func positive(s string) bool {
	f, err := strconv.ParseFloat(s, 64)
	return err == nil && f > 0 && !math.IsInf(f, 0)
}

// aspect checks every aspect-ratio of one CSS line against Rc, as the bash read it: all of the line's
// values joined by newlines, blanks and tabs dropped, then cut at its first and last "/".
func (p *planoRun) aspect(ln, rcW, rcH string) {
	var vals []string
	for _, m := range newGrepText(ln).only(aspectRe) {
		k := aspectHead.FindStringIndex(m) // sed s/aspect-ratio:[[:space:]]*//: the first one only
		vals = append(vals, strings.TrimRight(m[:k[0]]+m[k[1]:], " \t\n\v\f\r"))
	}
	raw := subst(strings.Join(vals, "\n"))
	v := strings.NewReplacer(" ", "", "\t", "").Replace(raw)
	if raw == "" || v == "auto" {
		return
	}
	n, _, ratio := strings.Cut(v, "/")
	d := v[strings.LastIndexByte(v, '/')+1:]
	if !ratio || !allDigits(n) || !allDigits(d) {
		p.row("FAIL", "unparseable aspect-ratio: "+v)
		p.fail = true
		return
	}
	p.unless(n, d, rcW, rcH, fmt.Sprintf("aspect-ratio %s != Rc(%s/%s)", v, rcW, rcH))
}

const pngMagic = "\x89PNG\r\n\x1a\n"

// pngSize is the IHDR width and height of `base64 -d | od -N24`: coreutils decodes whole 4-character
// groups until the first bad one, and a header under 24 bytes or without the PNG magic and IHDR is 0 0.
func pngSize(b64 string) (uint32, uint32) {
	var data []byte
	for i := 0; i+4 <= len(b64); i += 4 {
		g, err := base64.StdEncoding.DecodeString(b64[i : i+4])
		if err != nil {
			break
		}
		data = append(data, g...)
	}
	if len(data) < 24 || string(data[:8]) != pngMagic || string(data[12:16]) != "IHDR" {
		return 0, 0
	}
	return binary.BigEndian.Uint32(data[16:20]), binary.BigEndian.Uint32(data[20:24])
}
