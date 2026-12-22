package lint

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

// event is one held output line: a row on stdout or, when err is set, a message on stderr.
type event struct {
	err  bool
	text string
}

// report prints the first spec's output as it comes and holds every other spec's until release.
type report struct {
	name                 string
	out                  *bufio.Writer
	err                  io.Writer
	held                 [][]event
	envErr, rows, failed bool
	strict               bool // --strict: a Spec.StrictFails rule prints WARN rows as FAIL
}

func (r *report) emit(i int, e event) {
	if i > 0 {
		r.held[i] = append(r.held[i], e)
		return
	}
	if !e.err {
		fmt.Fprintln(r.out, e.text)
		return
	}
	r.out.Flush() // keep stdout and stderr in the order the bash lint printed them
	fmt.Fprintln(r.err, r.name+": "+e.text)
}

func (r *report) envError(i int, msg string) {
	r.envErr = true
	r.emit(i, event{err: true, text: msg})
}

// finish prints what a tree, root or joined check returned over roots. A *RowError is its row on stdout and any
// other error "<lint>: <error>" on stderr; either fails the scan closed (exit 3). ErrEmptyRoot is each root's
// ERROR row only, and finish reports it: the rule stops.
func (r *report) finish(i int, sp Spec, fds []Finding, err error, roots ...string) (empty bool) {
	if errors.Is(err, ErrEmptyRoot) {
		for _, root := range roots {
			r.empty(i, sp, root)
		}
		return true
	}
	r.findings(i, sp, "", fds)
	var re *RowError
	switch {
	case errors.As(err, &re):
		r.envErr = true
		r.emit(i, event{text: re.Row})
	case err != nil:
		r.envError(i, err.Error())
	}
	return false
}

// findings fills each finding's Rule, an Unset Severity and an empty Path, then emits its row.
func (r *report) findings(i int, sp Spec, path string, fds []Finding) {
	for _, fd := range fds {
		fd.Rule = sp.ID()
		if fd.Path == "" {
			fd.Path = path
		}
		if fd.Severity == Unset {
			fd.Severity = sp.severity()
		}
		if fd.Severity == Warn && r.strict && sp.StrictFails {
			fd.Severity = Fail
		}
		r.failed = r.failed || fd.Severity == Fail
		r.rows = r.rows || fd.Severity == Warn || fd.Severity == Fail
		r.emit(i, event{text: fd.row(sp.BarePathRow, sp.CheckFirst)})
	}
}

// empty prints the EmptyError row of a root where spec i selects no file.
func (r *report) empty(i int, sp Spec, root string) {
	check := sp.EmptyError.Check
	if check == "" {
		check = sp.ID()
	}
	r.envErr = true
	r.emit(i, event{text: "ERROR  " + check + "  " + root + "  " + sp.emptyMsg()})
}

// release prints the held output of every spec after the first, in spec order.
func (r *report) release() {
	for i := 1; i < len(r.held); i++ {
		for _, e := range r.held[i] {
			r.emit(0, e)
		}
	}
}
