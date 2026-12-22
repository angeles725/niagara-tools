package lint

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// Run scans every root in order: it lists the files any spec selects (pruning only the directories
// every spec prunes) with one walk, reads each file once, feeds it to every per-file Rule that selects
// it, in spec order. A TreeRule can accumulate files during the walk or receive its selection
// as an ordered slice afterward. Each spec's rows stay contiguous: the first prints as it goes and the
// others are held and printed after it, each with its own stderr lines in place. An incomplete walk
// stops every spec that does not set ContinueOnWalkError (no rows from that root or any later one; the
// run ends once no spec is left) and the others scan the files listed. An incomplete walk or
// an unreadable file is reported on stderr when it happens with the texts of the former toolbelt/lib/awk-lint.sh,
// a file a per-file rule could not analyze as "cannot scan <path>: <rule>: <error>", a TreeRule error as
// its own text, and the scan goes on. Exit: 3 when anything could not be scanned (it wins over 1), else
// 1 when a FAIL row was printed or a WARN/FAIL row was printed under a.Strict, else 0 (PASS, ADVISORY
// and INFO rows never count). A spec prints its EmptyError row on a root where it selects no file and stops like
// a walk error (exit 3); so does a TreeRule or a RootRule that returns ErrEmptyRoot. A RootRule takes no part in the walk: it gets each root after the others' scan.
func Run(specs []Spec, name string, a Args, s cli.Stdio) int {
	r := &report{name: name, out: bufio.NewWriter(s.Out), err: s.Err, held: make([][]event, len(specs)), strict: a.Strict}
	defer r.flushAnd(beginSidecars())
	sel, walks := union(specs)
	p := &pass{report: r, specs: specs, stopped: make([]bool, len(specs)), joined: joinedScans(specs), live: len(specs)}
	for _, root := range a.Roots {
		files := p.list(root, sel, walks)
		if p.live == 0 {
			break // every rule exited: no file is scanned and no later root is walked
		}
		trees := rootScans(specs, p.stopped)
		for _, path := range files {
			p.scan(root, path, trees)
		}
		p.finishRoot(root, trees)
	}
	for i, sp := range specs {
		if sp.Joined && !p.stopped[i] {
			fds, err := p.joined[i].Finish()
			r.finish(i, sp, fds, err, a.Roots...)
		}
	}
	r.release()
	switch {
	case r.envErr:
		return 3
	case r.failed, r.rows && a.Strict:
		return 1
	}
	return 0
}

// pass is the state one Run keeps across its roots.
type pass struct {
	*report
	specs   []Spec
	stopped []bool // rules a walk error has stopped (Spec.ContinueOnWalkError unset)
	live    int    // how many specs are not stopped
	joined  []JoinedScan
}

func (p *pass) stop(i int) { p.stopped[i], p.live = true, p.live-1 }

// list walks root for the files any spec selects, and stops the specs an incomplete walk or an empty selection
// ends; an incomplete walk still returns what it listed.
func (p *pass) list(root string, sel Selection, walks bool) []string {
	var files []string
	var err error
	if walks {
		files, err = Walk(root, sel)
	}
	if err != nil {
		p.envError(0, fmt.Sprintf("cannot list every file under %s: %s", root, err))
		for i, sp := range p.specs {
			if sp.Root == nil && !sp.ContinueOnWalkError && !p.stopped[i] {
				p.stop(i)
			}
		}
		return files
	}
	// a walk error wins: scan_files_or_exit exits before the K20 check
	for i, sp := range p.specs {
		if sp.Root == nil && !p.stopped[i] && !sp.EmptyOK && !selectsAny(sp.Select, root, files) {
			p.empty(i, sp, root)
			p.stop(i)
		}
	}
	return files
}

// scan reads one listed file and feeds it to every running spec that selects it.
func (p *pass) scan(root, path string, trees []JoinedScan) {
	f, ok := p.load(p.specs, root, path)
	if !ok {
		return
	}
	for i, sp := range p.specs {
		switch {
		case p.stopped[i] || sp.Root != nil || !sp.Select.keeps(root, path):
		case sp.Joined:
			p.joined[i].Add(f)
		case sp.Tree != nil:
			trees[i].Add(f)
		default:
			p.check(i, sp, root, f, path)
		}
	}
}

// check prints the rows of the per-file rule of spec i on f, and the error that stopped it.
func (p *pass) check(i int, sp Spec, root string, f *javasrc.File, path string) {
	fds, err := sp.Rule.Check(f)
	shown := path
	if sp.RelPaths {
		shown = strings.TrimPrefix(path, root+"/")
	}
	p.findings(i, sp, shown, fds)
	if err == nil {
		return
	}
	var xe *xmlsrc.Error
	if errors.As(err, &xe) { // it names its own path:line:col: print it once
		p.envError(i, xe.Error())
	} else {
		p.envError(i, fmt.Sprintf("cannot scan %s: %s: %s", path, sp.ID(), err))
	}
}

// finishRoot finishes the tree and root rules on root.
func (p *pass) finishRoot(root string, trees []JoinedScan) {
	for i, sp := range p.specs {
		if p.stopped[i] || sp.Joined {
			continue
		}
		var fds []Finding
		var err error
		switch {
		case sp.Tree != nil:
			fds, err = trees[i].Finish()
		case sp.Root != nil:
			fds, err = sp.Root.CheckRoot(root)
		default:
			continue
		}
		if p.finish(i, sp, fds, err, root) {
			p.stop(i)
		}
	}
}
