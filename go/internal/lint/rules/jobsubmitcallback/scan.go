// The token scans of lint-job-submit-in-callback: which receivers are jobs and which methods are callbacks (the rule itself
// is in jobsubmitcallback.go).

package jobsubmitcallback

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

var jobBases = []string{"BJob", "BSimpleJob", "BRunnableJob"}

// jobs knows the job types of one file and its variables typed as one.
type jobs struct {
	types map[string]bool
	vars  map[string]bool
}

func newJobs(toks []javasrc.Token) jobs {
	j := jobs{types: javasrc.Descendants(javasrc.Classes(toks), jobBases...), vars: map[string]bool{}}
	for k := 0; k+2 < len(toks); k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Kind != javasrc.TokIdent {
			continue
		}
		switch toks[k+2].Text {
		case "=", ";", ",", ")", ":":
			if j.isType(toks[k].Text) {
				j.vars[toks[k+1].Text] = true
			}
		}
	}
	// var name = new <Job>(...)
	for k := 0; k+4 < len(toks); k++ {
		if toks[k].Text == "var" && toks[k+2].Text == "=" && toks[k+3].Text == "new" && j.isType(toks[k+4].Text) {
			j.vars[toks[k+1].Text] = true
		}
	}
	return j
}

func (j jobs) isType(name string) bool {
	for _, b := range jobBases {
		if name == b {
			return true
		}
	}
	return j.types[name] || strings.HasSuffix(name, "Job") && len(name) > 3
}

// submit: the token at k is the name of a one-argument .submit( call on a job.
func (j jobs) submit(body []javasrc.Token, k int) bool {
	if body[k].Text != "submit" || k < 2 || k+1 >= len(body) || body[k-1].Text != "." || body[k+1].Text != "(" || linescan.Args(body, k+1) != 1 {
		return false
	}
	recv := body[k-2]
	if recv.Kind == javasrc.TokIdent {
		return j.vars[recv.Text]
	}
	if recv.Text != ")" { // new <Job>(...).submit(
		return false
	}
	open := k - 2
	for depth := 0; open >= 0; open-- {
		if body[open].Text == ")" {
			depth++
		} else if body[open].Text == "(" {
			if depth--; depth == 0 {
				break
			}
		}
	}
	if open < 1 || body[open-1].Kind != javasrc.TokIdent || !j.isType(body[open-1].Text) {
		return false
	}
	n := open - 1
	for n >= 2 && body[n-1].Text == "." && body[n-2].Kind == javasrc.TokIdent {
		n -= 2
	}
	return n >= 1 && body[n-1].Text == "new"
}
