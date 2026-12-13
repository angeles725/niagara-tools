// The token scans of lint-power-safe-write: the station-file anchor, the write calls and the three steps of a safe replace (the
// rule is in powersafewrite.go).

package powersafewrite

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

var anchors = map[string]bool{"getStationHome": true, "BIFile": true, "BFileSpace": true, "BDirectory": true}

// stationFile: the file names a station-file anchor.
func stationFile(toks []javasrc.Token) bool {
	for _, t := range toks {
		if t.Kind == javasrc.TokLiteral && (strings.Contains(t.Text, "file:^") || strings.Contains(t.Text, "^^")) || anchors[t.Text] {
			return true
		}
	}
	return false
}

// write is one write call: its line (0-based) and how a row writes it.
type write struct {
	line int
	call string
}

// writeCalls lists the plain write calls of toks in source order.
func writeCalls(toks []javasrc.Token) []write {
	files := map[string]bool{}
	for name, typ := range linescan.Declared(toks) {
		files[name] = typ == "BIFile" || typ == "BFile"
	}
	var out []write
	for k := 1; k+1 < len(toks); k++ {
		if toks[k+1].Text != "(" {
			continue
		}
		switch t := toks[k]; {
		case (t.Text == "FileOutputStream" || t.Text == "FileWriter") && toks[k-1].Text == "new":
			out = append(out, write{t.Line, "new " + t.Text + "("})
		case (t.Text == "write" || t.Text == "writeString" || t.Text == "newOutputStream") && toks[k-1].Text == "." && k >= 2 && toks[k-2].Text == "Files":
			out = append(out, write{t.Line, "Files." + t.Text + "("})
		case t.Text == "getOutputStream" && toks[k-1].Text == "." && k >= 2 && files[toks[k-2].Text]:
			out = append(out, write{t.Line, toks[k-2].Text + ".getOutputStream("})
		}
	}
	return out
}

// missingSteps names the steps of a safe replace the class does not hold (a temp file, a sync, a move), each as it follows "no ";
// powerSafeSave is the platform's whole recipe.
func missingSteps(toks []javasrc.Token) []string {
	var temp, sync, move bool
	for k, t := range toks {
		call := k+1 < len(toks) && toks[k+1].Text == "("
		switch {
		case t.Text == "powerSafeSave":
			return nil
		case t.Kind == javasrc.TokLiteral && (strings.Contains(strings.ToLower(t.Text), "tmp") || strings.Contains(strings.ToLower(t.Text), "temp")),
			t.Text == "createTempFile":
			temp = true
		case call && (t.Text == "sync" || t.Text == "force"):
			sync = true
		case call && (t.Text == "move" || t.Text == "renameTo"), t.Text == "ATOMIC_MOVE":
			move = true
		}
	}
	var out []string
	for _, s := range []struct {
		have bool
		name string
	}{{temp, "temp file"}, {sync, "sync"}, {move, "atomic move"}} {
		if !s.have {
			out = append(out, s.name)
		}
	}
	return out
}
