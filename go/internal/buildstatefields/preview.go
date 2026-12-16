package buildstatefields

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// InventoryField records the API summary, not a build gate.
const InventoryField = "api_inventory"

// ValidPreviewValue accepts versions and the summary shapes produced by
// api-inventory.sh --state-line. This is not a sweep rule: module authors
// can still keep a free-text inventory note outside the editor.
func ValidPreviewValue(field, value string) bool {
	switch field {
	case TargetField, PluginField:
		return value == SignerUnknown || ValidVersion(value)
	case InventoryField:
		return value == SignerUnknown || inventorySummary.MatchString(value)
	}
	return false
}

// Keep in sync with the summary in lint/rules/apiinventory/report.go.
var inventorySummary = regexp.MustCompile(`^imports=[0-9]+ packages=[0-9]+ tridium=` +
	`(0|[1-9][0-9]* \(not in README: [0-9]+\)) ` +
	`deprecated=(not checked|[0-9]+( next=[0-9]+)?) reflection=[0-9]+$`)

// PreviewTargetValue returns the current version or inventory summary,
// or "" for an absent field. Unlike ModuleTarget, a preview must identify one
// unambiguous module in the entire file. Never return a diagnostic containing
// another field's value or a malformed line from the input.
func PreviewTargetValue(text, field string) (string, bool) {
	if field != TargetField && field != PluginField && field != InventoryField {
		return "", false
	}
	text = strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n")
	if !utf8.ValidString(text) || strings.ContainsAny(text, "\r\x00\ufeff") || !singleEnvelope(text, field) || CheckState(text) != "" {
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
	if len(values[field]) != 1 || !ValidPreviewValue(field, values[field][0]) {
		return "", false
	}
	return values[field][0], true
}

var (
	inventoryKey  = regexp.MustCompile(`^` + InventoryField + `\b`)
	previewModule = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	previewKey    = regexp.MustCompile(`^(module|retro_required|retro_pending|` + TargetField + `|` + PluginField + `|` + SignerKey + `)\b`)
)

// CheckState permits multiple envelopes and ignores lines without a colon.
// Don't mistake a broken declaration for an invitation to add a second one.
func singleEnvelope(text, field string) bool {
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
				if field == InventoryField && inventoryKey.MatchString(trimmed) && !strings.HasPrefix(line, field+":") {
					return false
				}
				if key := previewKey.FindString(trimmed); key != "" && !strings.HasPrefix(line, key+":") {
					return false
				}
			}
		}
	}
	return closed
}
