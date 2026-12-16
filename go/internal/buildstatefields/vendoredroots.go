package buildstatefields

import (
	"slices"
	"strings"
)

// VendoredRootsField is an optional comma-separated list of paths below the UX artifact's src/rc.
const VendoredRootsField = "vendored_roots"

// ModuleVendoredRoots returns declarations only from one unambiguous envelope for module.
// A malformed declaration must not exempt application code from ESLint. The caller validates
// each path against the actual rc directory before using it.
func ModuleVendoredRoots(text, module string) []string {
	text = strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n")
	if module == "" || !strings.Contains(text, VendoredRootsField) || strings.ContainsRune(text, '\r') {
		return nil
	}
	// fieldEnvelopes matches marker prefixes; require exact markers in the correct order here.
	lines := Lines(text)
	open, close := slices.Index(lines, OpenMarker), slices.Index(lines, CloseMarker)
	if open < 0 || close <= open || CheckEnvelopes(text) != "" {
		return nil
	}
	// Request module as a field too, so a repeated module key cannot select the first name.
	envs := fieldEnvelopes(text, "module", VendoredRootsField)
	if len(envs) != 1 || len(envs[0].strays) != 0 {
		return nil
	}
	names, values := envs[0].values["module"], envs[0].values[VendoredRootsField]
	if len(names) != 1 || names[0] != module || len(values) != 1 || values[0] == SignerUnknown {
		return nil
	}
	roots := strings.Split(values[0], ",")
	for i, root := range roots {
		roots[i] = strings.TrimSpace(root)
		if roots[i] == "" {
			return nil
		}
	}
	return roots
}
