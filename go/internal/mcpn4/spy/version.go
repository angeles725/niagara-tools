package spy

import (
	"cmp"
	"strconv"
	"strings"
)

// VersionLess orders dotted versions totally (#1070): per component the leading number (none sorts
// first), then a release above a suffixed one (1.2 above 1.2-SNAPSHOT), then the suffix text; a
// missing component is 0, so 1.2 equals 1.2.0.
func VersionLess(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		p, q := "0", "0"
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if c := componentCompare(p, q); c != 0 {
			return c < 0
		}
	}
	return false
}

// componentCompare compares one version component: number, then no suffix above a suffix, then text.
func componentCompare(p, q string) int {
	np, sp := splitNumber(p)
	nq, sq := splitNumber(q)
	switch {
	case np != nq:
		return cmp.Compare(np, nq)
	case sp == sq:
		return 0
	case sp == "":
		return 1
	case sq == "":
		return -1
	}
	return strings.Compare(sp, sq)
}

// splitNumber is the leading number of a component (-1 when it has none) and the rest.
func splitNumber(c string) (int, string) {
	end := 0
	for end < len(c) && c[end] >= '0' && c[end] <= '9' {
		end++
	}
	n, err := strconv.Atoi(c[:end])
	if err != nil {
		return -1, c
	}
	return n, c[end:]
}
