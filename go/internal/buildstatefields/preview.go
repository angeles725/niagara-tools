package buildstatefields

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// PreviewTargetValue returns the current literal version (including unknown),
// or "" for an absent field. Unlike ModuleTarget, a preview must identify one
// unambiguous module in the entire file. Never return a diagnostic containing
// another field's value or a malformed line from the input.
func PreviewTargetValue(text, field string) (string, bool) {
	if field != TargetField && field != PluginField {
		return "", false
	}
	text = strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n")
	if !utf8.ValidString(text) || strings.ContainsAny(text, "\r\x00\ufeff") || !singleEnvelope(text) || CheckState(text) != "" {
		return "", false
	}
	envs := fieldEnvelopes(text, "module", "retro_required", "retro_pending", field)
	if len(envs) != 1 {
		return "", false
	}
	values := envs[0].values
	for _, key := range []string{"module", "retro_required", "retro_pending"} {
		if len(values[key]) != 1 {
			return "", false
		}
	}
	module := values["module"][0]
	if strings.EqualFold(module, "kit") || !previewModule.MatchString(module) {
		return "", false
	}
	if len(values[field]) == 0 {
		return "", true
	}
	return values[field][0], true
}

var (
	previewModule = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	previewKey    = regexp.MustCompile(`^(module|retro_required|retro_pending|` + TargetField + `|` + PluginField + `|` + SignerKey + `)\b`)
)

// CheckState permits multiple envelopes and ignores lines without a colon.
// Don't mistake a broken declaration for an invitation to add a second one.
func singleEnvelope(text string) bool {
	opened, closed := false, false
	for _, line := range Lines(text) {
		switch line {
		case OpenMarker:
			if opened {
				return false
			}
			opened = true
		case CloseMarker:
			if !opened || closed {
				return false
			}
			closed = true
		default:
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "<!-- build-state.") || strings.HasPrefix(trimmed, "<!-- /build-state.") {
				return false
			}
			if opened && !closed {
				if key := previewKey.FindString(trimmed); key != "" && !strings.HasPrefix(line, key+":") {
					return false
				}
			}
		}
	}
	return closed
}
