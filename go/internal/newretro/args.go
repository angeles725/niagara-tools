package newretro

import (
	"strconv"
	"strings"
	"time"
)

type retro struct {
	module, slug, date, deltas string
	rows                       int // the validated --deltas count (0..maxDeltas); only parse sets it
}

// maxDeltas caps --deltas: the stub renders one placeholder row per delta, so no input may size that loop.
const maxDeltas = 99

// parse reads `<module> <slug> [--date D] [--deltas N]...`; a non-empty message is a usage error.
func parse(args []string, today func() string) (retro, string) {
	if len(args) < 2 {
		return retro{}, usage
	}
	r := retro{module: args[0], slug: args[1], date: today(), deltas: "0"}
	if !slugOK(r.slug) {
		return r, "new-retro: slug must be [A-Za-z0-9][A-Za-z0-9._-]+ and >= 6 chars: " + r.slug + "\n"
	}
	for rest := args[2:]; len(rest) > 0; rest = rest[2:] {
		var dst *string
		var valid func(string) bool
		var want string
		switch rest[0] {
		case "--date":
			dst, valid, want = &r.date, isDate, "a YYYY-MM-DD date"
		case "--deltas":
			dst, valid, want = &r.deltas, isCount, "an integer from 0 to 99"
		default:
			return r, "new-retro: unknown option: " + rest[0] + "\n"
		}
		if len(rest) < 2 {
			return r, "new-retro: " + rest[0] + " requires a value\n"
		}
		// Mutation: NR-values -- accepting any value lets --date ../x write outside retros/ and --deltas -1 fail late
		if !valid(rest[1]) {
			return r, "new-retro: " + rest[0] + " must be " + want + ": " + rest[1] + "\n"
		}
		*dst = rest[1]
	}
	r.rows, _ = count(r.deltas) // validated above, or the default "0"
	return r, ""
}

// slugOK: an alphanumeric, then at least five of [A-Za-z0-9._-], and nothing else.
func slugOK(slug string) bool {
	if len(slug) < 6 || !alnum(slug[0]) {
		return false
	}
	for i := 1; i < len(slug); i++ {
		// Mutation: NR-slug -- checking only slug[1:6] (the bash glob) lets "abcdef/../../x" reach the write
		if c := slug[i]; !alnum(c) && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// isDate: a calendar date spelled YYYY-MM-DD (it names the retro file, so no path can hide in it).
func isDate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

// count is v as a delta count: decimal digits only (the deltas header gen-retro-index accepts), parsed with its
// overflow error checked, and at most maxDeltas.
// Mutation: NR-cap -- dropping the cap or the Atoi error lets an overflowing --deltas size the stub's row loop
func count(v string) (int, bool) {
	if v == "" || strings.Trim(v, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n > maxDeltas {
		return 0, false
	}
	return n, true
}

func isCount(v string) bool { _, ok := count(v); return ok }

func alnum(c byte) bool { return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
