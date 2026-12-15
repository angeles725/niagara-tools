// Package vendorfloor implements lint-vendor-floor: every vendored browser library under
// <rc-dir>/vendor and under each third-party root of the rc dir (package thirdparty) is parsed at the Chromium 83 panel floor and its tokens are scanned for APIs above
// that floor. node + acorn are external tools (driver.js); everything else is decided here.
//
// One responsibility per file: apis.go the API table, messages.go every printed text, walk.go the
// vendored-file list, tools.go node/acorn resolution, driver.go + driver.js the acorn protocol,
// classify.go the verdicts, command.go the command line and exit codes.
package vendorfloor

import (
	"bufio"
	"errors"
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/thirdparty"
)

// Exit codes of lint-vendor-floor (unchanged from the bash tool).
const (
	ExitOK          = 0 // no FAIL row (WARN-only is still 0)
	ExitFail        = 1 // any FAIL row
	ExitUsage       = 2 // usage: no <rc-dir>, an unknown option or a second root
	ExitEnv         = 3 // a root that is not a directory, a vendor/ that cannot be listed whole, or an unfinished run
	ExitUnavailable = 4 // node or acorn is missing: one SKIP row, never a pass (K20)
)

// Main implements `lint-vendor-floor <rc-dir> [--strict]` with the shipped API table.
func Main(args []string, s cli.Stdio) int { return run(args, s, Default) }

// run is Main over any API table. An rc dir with no vendored library needs no tool and is clean; a
// vendor/ that could not be looked for or listed whole (an rc dir the process may not search, a link that
// leads nowhere, an unreadable sub-directory) is ExitEnv before any tool is asked; a missing tool is one SKIP row and ExitUnavailable.
func run(args []string, s cli.Stdio, apis APIs) int {
	a, err := lint.ParseValued(lint.Valued, tool, usage, lint.ValueOptions{Strict: true}, dropLeadingEmpty(args))
	if err != nil {
		fmt.Fprint(s.Err, err.Error())
		if ue := new(lint.UsageError); errors.As(err, &ue) {
			return ExitUsage
		}
		return ExitEnv // a root that is not a directory
	}
	rc := a.Roots[0]
	vendor := rc + "/vendor"
	present, fault := vendorDir(rc, vendor)
	if fault != "" {
		fmt.Fprintf(s.Err, envFaultLine, fault)
		return ExitEnv
	}
	roots := thirdparty.Roots(rc)
	if !present && len(roots) == 0 {
		fmt.Fprintf(s.Err, noVendorNote, rc)
		return ExitOK
	}
	files, faults := listAll(rc, present, roots)
	for _, f := range faults {
		fmt.Fprintf(s.Err, envFaultLine, f)
	}
	if len(faults) > 0 {
		// Mutation: VF-unreadable -- scanning on over the files that were listed passes libraries nobody parsed
		return ExitEnv
	}
	if len(files) == 0 {
		note := noFilesNote
		if len(roots) > 0 {
			note = noRootFilesNote
		}
		fmt.Fprintf(s.Err, note, rc)
		return ExitOK
	}
	node, ok := nodeBinary(s)
	if !ok {
		// Mutation: VF3 -- treat a missing node as a clean pass (exit 0) so VF3 no longer sees exit 4
		fmt.Fprintln(s.Out, skipRow(rc, nodeMissing))
		return ExitUnavailable
	}
	if err := apis.Validate(); err != nil {
		fmt.Fprintf(s.Err, envFaultLine, err)
		return ExitEnv
	}
	return scan(scanJob{rc: rc, files: files, node: node, acorn: acornSpec(s), apis: apis, strict: a.Strict}, s)
}

// scanJob is one resolved run: what to scan, with which tools and table.
type scanJob struct {
	rc, node, acorn string
	files           []string
	apis            APIs
	strict          bool
}

// scan runs the driver and prints each file's rows as they arrive. Row paths are relative to the rc dir.
func scan(j scanJob, s cli.Stdio) int {
	out := bufio.NewWriter(s.Out)
	defer out.Flush()
	failed := false
	req := request{Acorn: j.acorn, ECMAVersion: FloorECMAVersion, Names: j.apis.Names()}
	end, err := drive(j.node, req, j.files, s.Err, func(rec record) {
		if rec.Index < 0 || rec.Index >= len(j.files) {
			return
		}
		for _, f := range classify(rec, j.files[rec.Index][len(j.rc)+1:], j.apis, j.strict) {
			fmt.Fprintln(out, f.Row())
			failed = failed || f.Severity == lint.Fail
		}
	})
	out.Flush() // rows first: a caller that merges the streams reads them before the stderr line
	switch {
	case err != nil:
		fmt.Fprintf(s.Err, envFaultLine, err)
		return ExitEnv
	case end.Type == recFault:
		fmt.Fprintf(s.Err, envFaultLine, end.Message)
		return ExitEnv
	case end.Type == recUnavailable:
		fmt.Fprintln(out, skipRow(j.rc, fmt.Sprintf(acornMissing, j.acorn)))
		return ExitUnavailable
	case failed:
		return ExitFail
	}
	return ExitOK
}

// dropLeadingEmpty drops the empty arguments before the first directory, as the bash tool's
// `[ -z "$RC" ] || usage; RC="$1"` did: an empty argument leaves the directory unset.
func dropLeadingEmpty(args []string) []string {
	var kept []string
	seen := false
	for _, arg := range args {
		if arg == "" && !seen {
			continue
		}
		seen = seen || (arg != "" && arg[0] != '-')
		kept = append(kept, arg)
	}
	return kept
}
