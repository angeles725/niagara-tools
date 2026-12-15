package stubcompile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// checkSnippets compiles the java fences of types/*.md and returns the failing ones, the number of snippets and
// the number of pseudo fences skipped.
func checkSnippets(root string, r *Runner) (failed []result, n, pseudo int, err error) {
	guides, _ := filepath.Glob(filepath.Join(root, kitDir, "types", "*.md"))
	sort.Strings(guides)
	var all []Snippet
	for _, g := range guides {
		md, err := os.ReadFile(g)
		if err != nil {
			return nil, 0, 0, err
		}
		rel, _ := filepath.Rel(root, g)
		sn, ps := Extract(filepath.ToSlash(rel), string(md))
		all, pseudo = append(all, sn...), pseudo+ps
	}
	reasons, err := compileSnippets(r, all)
	if err != nil {
		return nil, 0, 0, err
	}
	for i, sn := range all {
		if msgs, bad := reasons[i]; bad {
			failed = append(failed, result{ID: sn.ID(), Where: fmt.Sprintf("%s:%d", sn.File, sn.Line), Msgs: msgs})
		}
	}
	return failed, len(all), pseudo, nil
}

// compileSnippets tries each snippet as its first variant, then the failures as the next, and returns the reason of
// every snippet that fails as all of them (keyed by its index in sns).
func compileSnippets(r *Runner, sns []Snippet) (map[int][]string, error) {
	texts := make([]string, len(sns))
	for i, sn := range sns {
		texts[i] = sn.Text
	}
	names, err := IndexStubs(r.Src).WithoutJDK(r, texts)
	if err != nil {
		return nil, err
	}
	pre := Preamble(r.Src)
	variants := make([][]Source, len(sns))
	pending := make([]int, len(sns))
	for i, sn := range sns {
		variants[i], pending[i] = Variants(sn, i, pre+names.Imports(sn.Text)), i
	}
	reasons := map[int][][]string{}
	for v := 0; v < 2 && len(pending) > 0; v++ {
		var next []int
		var tried []int
		for _, i := range pending {
			if v < len(variants[i]) {
				tried = append(tried, i)
			} else {
				next = append(next, i) // its only variant failed: a snippet that declares a type has no other shape
			}
		}
		bs := batches(tried, variants, v)
		bad := make([]map[int][]string, len(bs))
		err := parallel(len(bs), func(k int) (err error) {
			bad[k], err = runBatch(r, bs[k], variants, v)
			return err
		})
		if err != nil {
			return nil, err
		}
		for k, batch := range bs {
			for _, i := range batch {
				if why, failed := bad[k][i]; failed {
					reasons[i] = append(reasons[i], why)
					next = append(next, i)
				}
			}
		}
		pending = next
	}
	out := map[int][]string{}
	for _, i := range pending {
		out[i] = pick(reasons[i])
	}
	return out, nil
}

// batches groups snippets so that no two files of a batch declare the same type.
func batches(idx []int, variants [][]Source, v int) [][]int {
	var out [][]int
	var used []map[string]bool
next:
	for _, i := range idx {
		for b := range out {
			clash := false
			for _, f := range variants[i][v].FQNs {
				clash = clash || used[b][f]
			}
			if !clash {
				out[b] = append(out[b], i)
				for _, f := range variants[i][v].FQNs {
					used[b][f] = true
				}
				continue next
			}
		}
		set := map[string]bool{}
		for _, f := range variants[i][v].FQNs {
			set[f] = true
		}
		out, used = append(out, []int{i}), append(used, set)
	}
	return chunks(out, batchSize)
}

// batchSize bounds the files of one javac run, so the runs of a large guide set can go in parallel.
const batchSize = 30

func chunks(bs [][]int, n int) [][]int {
	var out [][]int
	for _, b := range bs {
		for len(b) > n {
			out, b = append(out, b[:n]), b[n:]
		}
		out = append(out, b)
	}
	return out
}

func runBatch(r *Runner, batch []int, variants [][]Source, v int) (map[int][]string, error) {
	dir, err := os.MkdirTemp(r.Work, "snip")
	if err != nil {
		return nil, err
	}
	byFile := map[string]int{}
	var files []string
	for _, i := range batch {
		p := filepath.Join(dir, variants[i][v].Path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, []byte(variants[i][v].Text), 0o644); err != nil {
			return nil, err
		}
		byFile[p], files = i, append(files, p)
	}
	failed, _, err := r.Compile(files)
	if err != nil {
		return nil, err
	}
	out := map[int][]string{}
	for f, fl := range failed {
		out[byFile[f]] = fl.Msgs
	}
	return out, nil
}

// pick chooses the messages to report for a snippet that failed every variant: those of the first variant that is
// not a syntax error (the wrong wrapper fails to parse; the right one reports the real problem), else the first.
func pick(variants [][]string) []string {
	for _, msgs := range variants {
		if len(msgs) > 0 && !syntaxish(msgs[0]) {
			return msgs
		}
	}
	return variants[0]
}

func syntaxish(msg string) bool {
	for _, w := range []string{"expected", "illegal start", "class, interface", "not a statement", "reached end of file",
		"invalid method declaration", "unclosed", "illegal character", "orphaned"} {
		if strings.Contains(msg, w) {
			return true
		}
	}
	return false
}
