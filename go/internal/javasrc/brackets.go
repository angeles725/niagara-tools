package javasrc

// closers pairs an opening bracket with the one that closes it; openers is the reverse.
var (
	closers = map[string]string{"(": ")", "[": "]", "{": "}", "<": ">"}
	openers = map[string]string{")": "(", "]": "[", "}": "{", ">": "<"}
)

// CloseOf is the index of the bracket that closes the (, [, { or < at toks[open], counting that pair alone, or
// len(toks) when it never closes.
func CloseOf(toks []Token, open int) int {
	if open >= len(toks) {
		return len(toks)
	}
	opener := toks[open].Text
	closer := closers[opener]
	depth := 0
	for k := open; k < len(toks); k++ {
		switch toks[k].Text {
		case opener:
			depth++
		case closer:
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(toks)
}

// OpenOf is the index of the bracket that opens the ), ], } or > at toks[shut], counting that pair alone, or -1 when
// none does.
func OpenOf(toks []Token, shut int) int {
	if shut < 0 {
		return -1
	}
	closer := toks[shut].Text
	opener := openers[closer]
	depth := 0
	for k := shut; k >= 0; k-- {
		switch toks[k].Text {
		case closer:
			depth++
		case opener:
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}

// MatchByte is the offset of the r that closes the l found at or after s[open], len(s) when it never closes.
func MatchByte(s string, open int, l, r byte) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case l:
			depth++
		case r:
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(s)
}
