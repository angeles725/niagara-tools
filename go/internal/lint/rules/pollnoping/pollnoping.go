// Package pollnoping is lint-poll-no-ping (issue #1246): a driver poll path that fails its points on a timeout and never
// tells the device's health. In the driver framework a failed poll is not a failed ping: BProxyExt.readFail marks the point
// and nothing else, and during a timeout the single poll thread of the network waits (docSource driver-rt
// javax/baja/driver/util/BPollScheduler.java:826-866), so a dead device that stays "up" costs the full timeout on every request
// of every cycle. The BACnet driver pings on each poll timeout and calls readFail only after maxPollTimeouts
// (docSource bacnet-rt javax/baja/bacnet/BBacnetDevice.java:245-256, :1978-2000); Modbus counts every unanswered request toward
// down (modbusAsync BModbusAsyncNetwork.java:328-349). The BACnet timeout path is the same in 4.15.6.20 by bytecode (corpus
// B1480 §1480.5, §1480.8, tool proposal K1). toolbelt/lint-poll-no-ping.sh is the wrapper and its header is the user-facing
// contract; the guide is types/driver-authoring.md § 5.
//
// A lint.TreeRule over one source root (a module artifact's src/): every *.java under it, srcTest/ and a part's own test/
// and build/ not entered, read as javasrc tokens. The module is every file of the root. A poll class is a class that extends
// BProxyExt (or, across the files, a class that extends one) or that implements BIPollable. A row is each readFail( call in
// the body of a poll class that sits in the catch of a timeout or I/O exception (a type whose name holds Timeout, or
// IOException, InterruptedIOException, SocketException, ConnectException, UnknownHostException, EOFException,
// TransactionException) or in a branch on a null response (the then-branch of `if (... == null)`, the else of `if (... != null)`),
// when no class of the module calls pingFail( or ping() outside a method named doPing. The rule is per module, not per call path.
package pollnoping

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-poll-no-ping"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Tree:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-poll-no-ping.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const tail = ": no class of this module calls pingFail() or ping() outside doPing(), so a dead device stays up, keeps being polled and costs the full timeout" +
	" on every request of every cycle; call device.ping() or pingFail(cause) on a timeout and fail the points only after N consecutive timeouts" +
	" (types/driver-authoring.md § 5)"

// parsed is one file's tokens and the declarations the rule reads.
type parsed struct {
	file    *javasrc.File
	toks    []javasrc.Token
	classes []javasrc.Class
}

// CheckTree reads every file once, then reports the readFail calls of the poll classes when nothing in the module pings.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	var all []javasrc.Class
	ps := make([]parsed, len(files))
	for i, f := range files {
		toks := javasrc.Tokens(f.Stripped())
		ps[i] = parsed{f, toks, javasrc.Classes(toks)}
		all = append(all, ps[i].classes...)
	}
	proxy := javasrc.Descendants(all, "BProxyExt")
	for _, p := range ps {
		if pings(p) {
			return nil, nil
		}
	}
	var out []lint.Finding
	for _, p := range ps {
		for _, c := range p.classes {
			if !(proxy[c.Name] || c.Extends == "BProxyExt" || pollable(p.toks, c)) {
				continue
			}
			for _, line := range failsOnTimeout(p.toks, c) {
				out = append(out, lint.Finding{Path: p.file.Path, Line: line.line + 1, Msg: "readFail() " + line.where + tail})
			}
		}
	}
	return out, nil
}
