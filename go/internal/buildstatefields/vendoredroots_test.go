package buildstatefields

import (
	"slices"
	"strings"
	"testing"
)

func TestModuleVendoredRoots(t *testing.T) {
	t.Parallel()
	const fields = "module: Demo\nretro_required: true\nretro_pending: false\n"
	const declaration = "vendored_roots: lib/a, lib/b # comment\n"
	const valid = OpenMarker + "\n" + fields + declaration + CloseMarker
	for _, text := range []string{valid, "\ufeff" + strings.ReplaceAll(valid, "\n", "\r\n")} {
		if got := ModuleVendoredRoots(text, "Demo"); !slices.Equal(got, []string{"lib/a", "lib/b"}) {
			t.Errorf("got %q, want both roots", got)
		}
	}
	for name, text := range map[string]string{
		"absent":      strings.Replace(valid, declaration, "", 1),
		"unknown":     strings.Replace(valid, declaration, "vendored_roots: unknown\n", 1),
		"empty item":  strings.Replace(valid, "lib/a,", "lib/a,,", 1),
		"unclosed":    strings.TrimSuffix(valid, CloseMarker),
		"wrong name":  strings.Replace(valid, "Demo", "Other", 1),
		"two names":   strings.Replace(valid, fields, fields+"module: Other\n", 1),
		"two fields":  strings.Replace(valid, declaration, declaration+declaration, 1),
		"two blocks":  valid + "\n" + valid,
		"not a block": strings.ReplaceAll(valid, " -->", " --> trailing"),
		"bare CR":     strings.Replace(valid, "\nvendored_roots", "\rvendored_roots", 1),
	} {
		if got := ModuleVendoredRoots(text, "Demo"); len(got) != 0 {
			t.Errorf("%s: unexpected roots %q", name, got)
		}
	}
}
