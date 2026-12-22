package buildstatefields

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

const DefaultMaxAge = 30 // the --age escalation threshold in days

const (
	usageText    = "usage: sweep-build-state.sh <BUILD-STATE.md> <retros-dir> <INDEX.md>\n"
	ageUsageText = "usage: sweep-build-state.sh --age --today <YYYY-MM-DD> [--max-age N] [--strict] <retros-dir> <INDEX.md>\n"
)

// age implements the --age report: total pending rows (dispositioned 0-delta rows excluded), how
// many are older than --max-age days, and the oldest age, from each row's filename date.
func age(args []string, s cli.Stdio) int {
	today, maxAge, strict, args, ok := parseAgeFlags(args)
	if !ok {
		fmt.Fprint(s.Err, ageUsageText)
		return ExitUsage
	}
	if today == "" {
		fmt.Fprint(s.Err, "sweep-build-state: --today <YYYY-MM-DD> is required\n")
		return ExitUsage
	}
	if len(args) != 2 {
		fmt.Fprint(s.Err, ageUsageText)
		return ExitUsage
	}
	retrodir, index := args[0], args[1]
	if !gen.IsDir(retrodir) {
		fmt.Fprintf(s.Err, "sweep-build-state: no retros dir: %s\n", retrodir)
		return ExitEnv
	}
	if !gen.IsRegular(index) {
		fmt.Fprintf(s.Err, "sweep-build-state: no INDEX file: %s\n", index)
		return ExitEnv
	}
	day, ok := parseDay(today)
	if !ok {
		fmt.Fprintf(s.Err, "sweep-build-state: --today is not a YYYY-MM-DD date: %s\n", today)
		return ExitUsage
	}
	limit, err := strconv.Atoi(maxAge)
	if err != nil {
		fmt.Fprintf(s.Err, "sweep-build-state: --max-age is not a whole number: %s\n", maxAge)
		return ExitUsage
	}
	text, err := os.ReadFile(index)
	if err != nil {
		fmt.Fprintf(s.Err, "sweep-build-state: cannot read INDEX file: %s: %v\n", index, err)
		return ExitEnv
	}

	total, escalated, oldest := pendingAges(string(text), day, limit)
	fmt.Fprintf(s.Out, "total_pending=%d\nescalated_count=%d\n", total, escalated)
	if total == 0 {
		fmt.Fprint(s.Out, "oldest_age=N/A\n")
	} else {
		fmt.Fprintf(s.Out, "oldest_age=%d\n", oldest)
	}
	// Mutation: AGE-strict -- ignoring --strict keeps exit 0 over escalated retro debt
	if strict && escalated > 0 {
		fmt.Fprintf(s.Err, "sweep-build-state: --strict: %d pending retro(s) older than %d days\n", escalated, limit)
		return ExitFail
	}
	return ExitOK
}

// parseAgeFlags reads the --age flags (--today, --max-age, --strict, a closing --) and returns the
// operands after them; ok is false on an unknown flag or a flag missing its value.
func parseAgeFlags(args []string) (today, maxAge string, strict bool, rest []string, ok bool) {
	maxAge = strconv.Itoa(DefaultMaxAge)
	for len(args) > 0 {
		switch a := args[0]; {
		case a == "--strict":
			strict = true
			args = args[1:]
		case a == "--today" || a == "--max-age":
			if len(args) < 2 {
				return "", "", false, nil, false
			}
			if a == "--today" {
				today = args[1]
			} else {
				maxAge = args[1]
			}
			args = args[2:]
		case a == "--":
			return today, maxAge, strict, args[1:], true
		case strings.HasPrefix(a, "-"):
			return "", "", false, nil, false
		default:
			return today, maxAge, strict, args, true
		}
	}
	return today, maxAge, strict, args, true
}

// pendingAges counts the INDEX's pending rows (dispositioned 0-delta rows excluded), how many were
// filed more than limit days before day, and the oldest age in days (-1 when no row has a date).
func pendingAges(indexText string, day time.Time, limit int) (total, escalated, oldest int) {
	oldest = -1
	for _, line := range Lines(indexText) {
		r, ok := ParseIndexRow(line)
		if !ok || r.Status != "pending" || DispositionSkips(line) {
			continue
		}
		total++
		filed, ok := parseDay(prefix(r.File, 10))
		if !ok {
			continue // counted as pending, but a name without a valid date prefix has no age
		}
		days := int(day.Sub(filed).Hours() / 24)
		if days > oldest {
			oldest = days
		}
		if days > limit {
			escalated++
		}
	}
	return total, escalated, oldest
}

// parseDay reads a YYYY-MM-DD calendar date (UTC midnight).
func parseDay(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

func prefix(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}
