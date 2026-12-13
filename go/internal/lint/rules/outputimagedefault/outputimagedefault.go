// Package outputimagedefault is lint-output-image-default (issue #1249, corpus B1481 §1481.2 to §1481.4): a driver that keeps its outputs as
// an image in memory and sends the whole image must not start that image at zero. The stock NRIO driver does: the output image fields are
// initialised to 0 (BNrio16Module.java:906-907), a point write only sets its bit or value in the image (:672-689), and the whole image is sent
// when forced or changed, and forced at start (:718-735, :915, :705-709), so an output nobody wrote yet goes out as OFF or 0 V after a restart
// (inferred, not run: gap B1481-G2). A custom driver that copies the pattern commands equipment off without any command.
// toolbelt/lint-output-image-default.sh is the wrapper and its header is the user-facing contract; the guide is types/driver-authoring.md § 4.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. A row is on a field of a class that
// is (1) an output buffer: a primitive array initialised by `new T[n]` or a `{...}` list, or an int, long, short or byte whose name says it is an
// output image (out, image, buffer, bits, coil, relay) initialised to a number; not static; (2) sent whole from a periodic callback: passed, by its
// bare name and not as an element, to a call named send, write, transmit, push, flush, put, emit, output, publish, post or update in a ticket
// handler a Clock.schedule* call names, a poll or ping callback, run(), or a same-class method one of them calls; (3) with no per-channel mark:
// no identifier named written, known, unknown, valid, touched, seeded, isset, hasvalue, present or initialized before the send in that method or
// anywhere in the callback it is reached from; and (4) never seeded: no assignment of the field outside its initialiser and no Arrays.fill of it.
// A `// output-image-ok: <reason>` comment line directly above the field waives a row; a marker with no reason, one that trails code and one
// further up do not.
//
// Limits: names only, no types are resolved; a send inside a lambda or through a helper of another class is not seen; whether the image is
// seeded from the device at run time is not judged beyond the assignment.
package outputimagedefault

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-output-image-default"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-output-image-default.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`output-image-ok:[ \t]+\S`)

const tail = ": after a restart a channel nobody wrote yet goes out as OFF or 0 V, and a device command is made without any command " +
	"(the stock NRIO driver does it, BNrio16Module.java:906-907, :718-735) -- seed the image from the device or mark each channel unknown, " +
	"never zero, and test the mark before the send, or put \"// output-image-ok: <reason>\" on the line above (types/driver-authoring.md § 4)"

// Check reports each output image of a class that is initialised to zero and sent whole from a periodic callback.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	periodic := periodicDecls(toks, decls)
	if len(periodic) == 0 {
		return nil, nil
	}
	var out []lint.Finding
	for _, c := range javasrc.Classes(toks) {
		for _, fl := range javasrc.Fields(toks, c.Body) {
			if !isImage(toks, fl) || seeded(toks, c.Body, fl) {
				continue
			}
			s, ok := sentFrom(toks, decls, periodic, c.Body, fl.Name)
			if !ok || linescan.WaivedAbove(f, fl.Line, marker, true) {
				continue
			}
			out = append(out, lint.Finding{Line: fl.Line + 1, Msg: "output-image-default: field " + fl.Name + " is initialised to a constant and sent whole at line " +
				itoa(toks[s.at].Line+1) + ", from " + s.where + ", with no per-channel written mark tested before the send" + tail})
		}
	}
	return out, nil
}
