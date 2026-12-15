// Package kitdoctor is the one doctor command of the developer environment: it runs the kit's existing checks
// (preflight, host-budget, install-hooks --check, check-skill-drift, the Niagara version reader) and a stat-only
// look at the signing configuration and `gh auth status`, and normalises each to one PASS, WARN or FAIL row
// with the fix. Private material (signing profiles, keys, tokens) is never opened, read, hashed or printed.
package kitdoctor

import (
	"errors"
	"sync"
	"time"
)

// Status is the verdict of one row.
type Status string

// The three verdicts of a row.
const (
	Pass Status = "PASS"
	Warn Status = "WARN"
	Fail Status = "FAIL"
)

// Row is one check: what it looked at, what it found and, when it is not a PASS, the way out.
type Row struct {
	ID     string `json:"id"`
	Check  string `json:"check"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// Result is what a subprocess did: its exit code and, when output was captured, its stdout and stderr. Err is
// set when it did not run to an exit: it was not found or it timed out.
type Result struct {
	Exit int
	Out  string
	Err  error
}

// Runner runs argv with a time limit. With capture false the output is discarded, never read.
type Runner func(argv []string, timeout time.Duration, capture bool) Result

// Errors a Runner reports in Result.Err.
var (
	errTimeout  = errors.New("timed out")
	errNotFound = errors.New("not found")
)

// Host is everything the checks touch, so a test passes its own.
type Host struct {
	Kit     string        // the kit checkout whose scripts are run
	Home    string        // the user's home, where the signing profiles live
	JvmDir  string        // --jvm-dir for the JDK 8 search; "" keeps preflight's default
	Homes   []string      // Niagara installations named by flag or $NIAGARA_HOME
	Roots   []string      // directories whose subdirectories are searched for installations
	Timeout time.Duration // limit of each subprocess
	Run     Runner
}

// CheckAll runs every check, concurrently, and returns the rows in the fixed order of the table.
func CheckAll(h Host) []Row {
	checks := []func(Host) Row{checkJava, checkInstalls, checkSigning, checkDisk, checkHooks, checkSkills, checkGh}
	rows := make([]Row, len(checks))
	var wg sync.WaitGroup
	for i, c := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows[i] = c(h)
		}()
	}
	wg.Wait()
	return rows
}

// ExitCode follows the kit table: 0 every row passes (WARN rows too, unless strict), 1 any FAIL row.
func ExitCode(rows []Row, strict bool) int {
	for _, r := range rows {
		if r.Status == Fail || (strict && r.Status == Warn) {
			return 1
		}
	}
	return 0
}
