package triageconsole

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const (
	summaryUsage = "usage: triage-console --summary --source station|workbench < console.txt   (see n4-platform/docs/CONSOLE-SUMMARY.md)\n"
	maxInput     = 8 << 20
	maxLines     = 200_000
	maxLine      = 16_384
	maxList      = 200
)

// Main runs triage-console. Exit: 0 no own row, 1 any own row, 3 usage/env.
// Only a leading --summary selects the separate stdin protocol (0 report, 1 rejection, 2 usage).
func Main(args []string, s cli.Stdio) int {
	if len(args) > 0 && args[0] == "--summary" {
		return summaryMain(args[1:], s, os.Stdin)
	}
	return fileMain(args, s)
}

func summaryMain(args []string, s cli.Stdio, stdin io.Reader) int {
	var source string
	switch {
	case len(args) == 1 && (args[0] == "-h" || args[0] == "--help"):
		fmt.Fprint(s.Out, summaryUsage)
		return 0
	case len(args) == 1 && strings.HasPrefix(args[0], "--source="):
		source = strings.TrimPrefix(args[0], "--source=")
	case len(args) == 2 && args[0] == "--source":
		source = args[1]
	}
	if source != "station" && source != "workbench" {
		fmt.Fprint(s.Err, summaryUsage)
		return 2
	}
	data, err := io.ReadAll(io.LimitReader(stdin, maxInput+1))
	if err != nil {
		fmt.Fprintln(s.Err, "console_summary: cannot read input")
		return 1
	}
	report, reason := summarize(data, source)
	if reason != "" {
		fmt.Fprintln(s.Err, "console_summary:", reason)
		return 1
	}
	enc := json.NewEncoder(s.Out)
	enc.SetIndent("", "  ")
	if enc.Encode(report) != nil {
		fmt.Fprintln(s.Err, "console_summary: cannot write report")
		return 1
	}
	return 0
}

type summaryItem struct {
	Count     int   `json:"count"`
	Lines     []int `json:"lines"`
	Truncated bool  `json:"truncated"`
}

func newItem() *summaryItem { return &summaryItem{Lines: []int{}} }

func (i *summaryItem) add(n int) {
	i.Count++
	if len(i.Lines) < maxList {
		i.Lines = append(i.Lines, n)
	} else {
		i.Truncated = true
	}
}

// The triage scanner keeps raw messages and tolerates partial headers. Summary
// instead keeps only counters and the line of the pending (not yet traced) header.
func summarize(data []byte, source string) (map[string]any, string) {
	if len(data) > maxInput {
		return nil, "input too large"
	}
	if len(data) == 0 {
		return nil, "empty input"
	}
	data = bytes.TrimSuffix(data, []byte("\n"))
	total := bytes.Count(data, []byte("\n")) + 1
	if total > maxLines {
		return nil, "too many lines"
	}

	levels := map[string]*summaryItem{"info": newItem(), "warning": newItem(), "error": newItem(), "fine": newItem()}
	traces, unknown, signatures, timeouts := newItem(), newItem(), newItem(), newItem()
	starts, stops, last := newItem(), newItem(), "none"
	markers := lifecycleMarkers[source]
	var headers, continuations, blank, frames, causes, pending, n int
	var enc captureEncoding
	for raw := range bytes.SplitSeq(data, []byte("\n")) {
		n++
		line, reason := enc.decode(bytes.TrimSuffix(raw, []byte("\r")))
		if reason != "" {
			return nil, fmt.Sprintf("line %d: %s", n, reason)
		}
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		level, rest, bracket := strings.Cut(line, " [")
		if label := summaryLevel(level); bracket && label != "" {
			m := summaryHeader.FindStringSubmatch(rest)
			if m == nil {
				return nil, fmt.Sprintf("line %d: malformed header", n)
			}
			headers++
			levels[label].add(n)
			pending = n
			msg := strings.Map(markerRune, m[2])
			if signatureWarning.MatchString(msg) {
				signatures.add(n)
			}
			if strings.HasPrefix(lint.ASCIILower(m[1]), "bacnet") && bacnetTimeout.MatchString(msg) {
				timeouts.add(n)
			}
			if markers.start.MatchString(msg) {
				starts.add(n)
				last = "startup"
			} else if markers.stop.MatchString(msg) {
				stops.add(n)
				last = "shutdown"
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			blank++
			continue
		}
		switch {
		case headers == 0:
			unknown.add(n)
			continue
		case frameLine.MatchString(line):
			frames++
		case causeLine.MatchString(line):
			causes++
		case !moreLine.MatchString(line) && !throwableLine.MatchString(line):
			unknown.add(n)
			continue
		}
		continuations++
		if pending != 0 {
			traces.add(pending)
			pending = 0
		}
	}
	if headers == 0 {
		return nil, "no Niagara log header"
	}
	return map[string]any{
		"schema":   "n4-console-summary/1",
		"source":   source,
		"encoding": enc.name(),
		"lines": map[string]int{
			"total": total, "headers": headers, "continuations": continuations, "blank": blank,
		},
		"levels":             levels,
		"exceptions":         map[string]any{"traces": traces, "frames": frames, "causes": causes},
		"unknown":            unknown,
		"signature_warnings": signatures,
		"bacnet_timeouts":    timeouts,
		"lifecycle": map[string]any{
			"startup": starts, "shutdown": stops, "last_marker": last,
			"live": "not_determined", "module_load": "not_evidenced",
		},
	}, ""
}
