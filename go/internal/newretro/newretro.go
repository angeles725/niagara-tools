// Package newretro is new-retro (toolbelt/new-retro.sh): it writes a retro stub, regenerates retros/INDEX.md
// through internal/retroindex and flips retro_pending to true in the named module's BUILD-STATE.src.md
// envelope, in that order, so a generator failure lands nothing.
package newretro

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
	"github.com/angeles725/niagara-tools/go/internal/retroindex"
	"github.com/angeles725/niagara-tools/go/internal/retroissues"
)

// Exit codes of new-retro (unchanged from the bash tool).
const (
	ExitOK    = 0 // stub written, index regenerated, envelope flipped
	ExitWrite = 1 // a write or the index regeneration failed
	ExitUsage = 3 // usage/env error or the retro already exists; nothing written
)

// DefaultRootEnv names the kit root used when neither $KIT nor a leading <kit-root> argument gives one; the
// toolbelt/new-retro.sh wrapper exports it as its own ../ directory (the bash script's BASH_SOURCE parent).
const DefaultRootEnv = "NEW_RETRO_DEFAULT_ROOT"

const usage = "usage: new-retro.sh <module|kit> <slug> [--date YYYY-MM-DD] [--deltas N]\n"

// Main is new-retro with today's local date as the default --date.
func Main(args []string, s cli.Stdio) int {
	return Command(func() string { return time.Now().Format("2006-01-02") })(args, s)
}

// Command is new-retro with today as the source of the default --date.
func Command(today func() string) cli.Main {
	return func(args []string, s cli.Stdio) int {
		root, args, noIssues := kitRootAndFlags(args, s)
		r, msg := parse(args, today)
		if msg != "" {
			fmt.Fprint(s.Err, msg)
			return ExitUsage
		}
		return r.writeAndFile(root, s, !noIssues)
	}
}

// kitRoot is $KIT when it is a directory, else a first argument holding retros/ (made absolute and
// consumed), else DefaultRootEnv, else the cwd.
func kitRoot(args []string, s cli.Stdio) (string, []string) {
	if k := s.Env("KIT"); k != "" && gen.IsDir(k) {
		return k, args
	}
	if len(args) > 0 && gen.IsDir(args[0]) && gen.IsDir(args[0]+"/retros") {
		if abs, err := filepath.Abs(args[0]); err == nil {
			return abs, args[1:]
		}
	}
	if d := s.Env(DefaultRootEnv); d != "" {
		return d, args
	}
	wd, _ := os.Getwd()
	return wd, args
}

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

// write lands the stub, then the regenerated index, then the flipped envelope (both through a temporary
// file and a rename), and prints the three PASS rows, all under the retros/ lock so concurrent runs serialise. A failure at any step undoes the earlier ones: the
// stub is removed and INDEX.md restored (or removed when there was none), so nothing lands.
func (r retro) write(root string, s cli.Stdio) int {
	retros, state := root+"/retros", root+"/BUILD-STATE.src.md"
	file := retros + "/" + r.date + "-" + r.slug + ".md"
	if !gen.IsDir(retros) {
		fmt.Fprintf(s.Err, "new-retro: retros dir not found: %s\n", retros)
		return ExitUsage
	}
	// Mutation: NR-lock -- without the lock two concurrent runs both read the envelope and the later rename drops the other's flip
	unlock, err := lock(retros)
	if err != nil {
		fmt.Fprintf(s.Err, "new-retro: cannot lock %s: %v\n", retros, err)
		return ExitWrite
	}
	defer unlock()
	switch {
	case !gen.IsRegular(state):
		fmt.Fprintf(s.Err, "new-retro: BUILD-STATE.src.md not found: %s\n", state)
		return ExitUsage
	case gen.IsRegular(file):
		fmt.Fprintf(s.Err, "new-retro: retro already exists: %s\n", file)
		return ExitUsage
	}
	src, err := os.ReadFile(state)
	if err != nil {
		fmt.Fprint(s.Err, "new-retro: failed to stage BUILD-STATE.src.md\n")
		return ExitWrite
	}
	afterRead()
	// Mutation: NR-nosection -- printing the envelope PASS row when no section names the module reports a flip that never happened
	flipped, outcome := Flip(string(src), r.module)
	switch outcome {
	case NoSection:
		fmt.Fprintf(s.Err, "new-retro: no build-state.v1 section for module %s in %s\n", r.module, state)
		return ExitUsage
	case NoPending:
		fmt.Fprintf(s.Err, "new-retro: the build-state.v1 section of %s in %s has no retro_pending line\n", r.module, state)
		return ExitUsage
	}
	index := retros + "/INDEX.md"
	oldIndex, indexErr := os.ReadFile(index)
	if err := create(file, render(r)); err != nil {
		fmt.Fprint(s.Err, "new-retro: failed to write retro file\n")
		return ExitWrite
	}
	quiet := cli.Stdio{Out: io.Discard, Err: s.Err}
	content, code := retroindex.Generate(root, s.Err)
	if code == retroindex.ExitOK {
		code = retroindex.Output("gen-retro-index", root, content).Write(quiet)
	}
	if code != retroindex.ExitOK {
		_ = os.Remove(file)
		fmt.Fprint(s.Err, "new-retro: gen-retro-index.sh failed; retro removed, INDEX.md and BUILD-STATE.src.md unchanged\n")
		return ExitWrite
	}
	// Mutation: NR-rollback -- keeping the stub and the new INDEX.md when the envelope write fails lands half a run
	envelope := "retro_pending: true"
	if outcome == AlreadyTrue {
		envelope = "retro_pending: already true"
	} else if (gen.File{Tool: "new-retro", Path: state, Content: flipped}).Write(quiet) != gen.ExitOK {
		_ = os.Remove(file)
		if indexErr == nil {
			_ = (gen.File{Tool: "new-retro", Path: index, Content: string(oldIndex)}).Write(quiet)
		} else if errors.Is(indexErr, fs.ErrNotExist) {
			_ = os.Remove(index)
		}
		fmt.Fprint(s.Err, "new-retro: failed to update BUILD-STATE.src.md; retro removed, INDEX.md restored\n")
		return ExitWrite
	}
	fmt.Fprintf(s.Out, "retro    PASS  %s  written\n", file)
	fmt.Fprintf(s.Out, "index    PASS  %s  regenerated\n", retros+"/INDEX.md")
	fmt.Fprintf(s.Out, "envelope  PASS  BUILD-STATE.src.md  %s\n", envelope)
	return ExitOK
}

// create writes a new file; an existing path is an error, never overwritten, and a failed write removes it.
func create(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(path) // never leave a truncated stub behind
	}
	return err
}

// afterRead runs just after BUILD-STATE.src.md is read; a test makes it a barrier to force concurrent runs to
// interleave.
var afterRead = func() {}

// render is the stub renderer; a test swaps it to prove a refused run never renders.
var render = retro.stub

// stub is the retro template with the header block on lines 1-3 and one placeholder row per delta.
func (r retro) stub() string {
	var rows strings.Builder
	for i := 1; i <= min(r.rows, maxDeltas); i++ {
		fmt.Fprintf(&rows, "| Δ%d | %s | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n", i, retroissues.PlaceholderDelta)
	}
	row := "| " + r.date + "-" + r.slug + ".md | " + r.module + " | " + r.date + " | pending | " + r.deltas + " |"
	return "<!-- review-status: pending -->\n<!-- module: " + r.module + " -->\n<!-- deltas: " + r.deltas + " -->\n" +
		"# " + r.date + " · " + r.module + " · " + r.slug + "\n\n" +
		"**Session**: <campaign/PR context — one line>\n**Delta count**: " + r.deltas + "\n\n" +
		"## What happened\n<one paragraph: the TRIGGER — what run/change/defect produced this retro>\n\n" +
		"## Evidence\n- <console row / test name / commit / file:line>, each with a token: `[ev: corpus B<n>]` / " +
		"`[ev: <console file>]` / `[ev: <commit sha>]`\n\n" +
		"## Proposed kit deltas (propose-never-apply)\n<!-- every kit/mcp-n4 delta becomes a GitHub issue: toolbelt/retro-issues.sh --apply --write-back <this retro> appends its #N to the row (CONTRIBUTING.md § 6.3) -->\n| Δ | Delta | Target file / § | Token |\n|---|---|---|---|\n" +
		rows.String() + "\n## Lessons\n- <≤5 bullets; each a durable rule, not a narration>\n\n" +
		"---\n**Status**: PENDING — INDEX row generated from the header: `" + row + "`\n"
}
