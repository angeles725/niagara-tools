package buildstatefields

import (
	"fmt"
	"strings"
)

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// listItem is the shell pattern `[[:space:]]*-[[:space:]]*`: the line starts with whitespace and
// holds a '-' followed by whitespace after that first character (an open_issues list item).
func listItem(line string) bool {
	if line == "" || !isSpace(line[0]) {
		return false
	}
	for i := 1; i+1 < len(line); i++ {
		if line[i] == '-' && isSpace(line[i+1]) {
			return true
		}
	}
	return false
}

// fieldValue is a field's value without its `# comment` and the whitespace around it.
func fieldValue(val string) string {
	val, _, _ = strings.Cut(val, "#")
	return strings.TrimSpace(val)
}

// envelope is what CheckEnvelopes keeps of one envelope's required fields.
type envelope struct {
	module, req, pend          string
	haveMod, haveReq, havePend bool
}

func (e *envelope) set(key, val string) {
	switch key {
	case "module":
		e.module = val
		if val != "" {
			e.haveMod = true
		}
	case "retro_required":
		e.req, e.haveReq = val, true
	case "retro_pending":
		e.pend, e.havePend = val, true
	}
}

// violation is what a close marker reports for the fields read ("" = none).
// Mutation: BSF-pending -- dropping a required-field check lets an envelope without retro_pending pass
// (Go TestCheckEnvelopes; bats S4 alone does not flip: the boolean check also rejects the empty value)
func (e envelope) violation() string {
	switch {
	case !e.haveMod:
		return "envelope missing required field: module"
	case !e.haveReq:
		return fmt.Sprintf("envelope (%s) missing required field: retro_required", e.module)
	case !e.havePend:
		return fmt.Sprintf("envelope (%s) missing required field: retro_pending", e.module)
	case e.req != "true" && e.req != "false":
		return fmt.Sprintf("envelope (%s) retro_required not boolean: '%s'", e.module, e.req)
	case e.pend != "true" && e.pend != "false":
		return fmt.Sprintf("envelope (%s) retro_pending not boolean: '%s'", e.module, e.pend)
	}
	return ""
}

// moduleFields are the DECLARED fields every module envelope carries (BUILD-STATE.src.md § How to read), with
// the shape named in the WARN. The kit's own envelope (module: kit) has no module tree and is exempt.
var moduleFields = []struct{ key, shape string }{
	{"module_root", "the module's absolute root"},
	{"source_of_truth", "<path>@<branch>@<commit> or unknown"},
}

// EnvelopeWarnings returns one WARN text per module envelope field of moduleFields that is missing or empty
// (`unknown` is a value), in envelope order (audit A4). Envelopes are read as CheckEnvelopes reads them;
// call it on a text CheckEnvelopes accepted.
func EnvelopeWarnings(text string) []string {
	var warns []string
	inside := false
	var fields map[string]string
	for _, line := range Lines(text) {
		switch line {
		case OpenMarker:
			inside, fields = true, map[string]string{}
			continue
		case CloseMarker:
			if inside && fields["module"] != "kit" {
				for _, f := range moduleFields {
					// Mutation: SOT1-warn -- dropping this check lets an envelope lose its source_of_truth silently
					if fields[f.key] == "" {
						warns = append(warns, fmt.Sprintf("envelope (%s) has no %s (required for every module: %s)", fields["module"], f.key, f.shape))
					}
				}
			}
			inside = false
			continue
		}
		if !inside || strings.TrimSpace(line) == "" || listItem(line) {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[key] = fieldValue(val)
	}
	return warns
}
