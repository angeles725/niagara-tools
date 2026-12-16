package n4report

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = `Usage: n4-report --before FILE --after FILE [--links FILE] [--users FILE] [--audit FILE]
Compare saved n4_inventory_snapshot exports offline. Optional JSON results:
n4_list_links, n4_users_audit with permissions_on, n4_read_audit (AuditHistory).
Print JSON to stdout; null means missing or not comparable. Limit: 16 MiB per file.
`

// Main emits one report only after validating every supplied input. Diagnostics
// name the flag, never file contents, paths or parser errors.
func Main(args []string, s cli.Stdio) int {
	fs := flag.NewFlagSet("n4-report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	before := fs.String("before", "", "")
	after := fs.String("after", "", "")
	links := fs.String("links", "", "")
	users := fs.String("users", "", "")
	audit := fs.String("audit", "", "")
	err := fs.Parse(args)
	if err == flag.ErrHelp {
		fmt.Fprint(s.Out, usage)
		return 0
	}
	if err != nil || fs.NArg() != 0 || *before == "" || *after == "" {
		fmt.Fprint(s.Err, usage)
		return 2
	}
	invalid := func(name string) int {
		fmt.Fprintf(s.Err, "n4-report: unreadable, invalid or incompatible --%s file\n", name)
		return 1
	}
	// A supplied but empty path must not silently remove an evidence section.
	var empty string
	fs.Visit(func(f *flag.Flag) {
		if empty == "" && f.Value.String() == "" {
			empty = f.Name
		}
	})
	if empty != "" {
		return invalid(empty)
	}
	pair, err := Load(*before, *after)
	if err == ErrBefore {
		return invalid("before")
	}
	if err != nil {
		return invalid("after")
	}
	r := report{Comparison: pair.Compare()}
	if *links != "" {
		if r.Links = readLinks(*links, pair.after); r.Links == nil {
			return invalid("links")
		}
	}
	if *users != "" {
		if r.Permissions = readPermissions(*users, pair.after); r.Permissions == nil {
			return invalid("users")
		}
	}
	if *audit != "" {
		if r.Audit = readAudit(*audit, pair.before, pair.after); r.Audit == nil {
			return invalid("audit")
		}
	}
	if err := json.NewEncoder(s.Out).Encode(r); err != nil {
		fmt.Fprintln(s.Err, "n4-report: cannot write report")
		return 1
	}
	return 0
}

type report struct {
	Comparison
	Links       *wiring      `json:"links"`
	Permissions *permissions `json:"permissions"`
	Audit       *trail       `json:"audit"`
}
