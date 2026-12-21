package modulecontext

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

const (
	notVerified = "type facts: not verified: "
	noTarget    = "the module states no target Niagara version (niagara_target in BUILD-STATE.md or " +
		".build-targets, niagara_home or the plugin pin in its gradle files) and "
	buildIndex = "build-n4-module-kit/toolbelt/type-index.sh build --niagara-home <niagara-home> " +
		"(add --source <docSource-dir> for defaults)"
)

// typeFacts is the types section of req.Module: the framework types it names, with their slots from the index of the
// Niagara version it states, or the only one installed. Anything that keeps it from being built is one "not verified"
// line.
func typeFacts(req Request) []string {
	t, err := statedTarget(req.Module)
	if err != nil {
		return []string{notVerified + err.Error()}
	}
	installed := indexedVersions(req.IndexDir)
	if t.version == "" {
		if len(installed) != 1 {
			return []string{notVerified + noTarget + howMany(installed)}
		}
		t = target{installed[0], "the only installed type index; the module states no target"}
	}
	x, err := typeindex.Open(req.IndexDir, t.version)
	if err != nil {
		why := "no type index for Niagara " + t.version + " (from " + t.from + ")"
		if len(installed) > 0 {
			why += " (indexed: " + strings.Join(installed, ", ") + ")"
		}
		if !errors.Is(err, typeindex.ErrNotAvailable) {
			why = "the type index for Niagara " + t.version + " (from " + t.from + ") cannot be read"
		}
		return []string{notVerified + why + "; build it: " + buildIndex}
	}
	uses, err := typeUses(req.Module, x)
	switch {
	case errors.Is(err, lint.ErrEmptyRoot):
		return []string{notVerified + "no Java, script or module-include.xml under the module root"}
	case err != nil:
		return []string{notVerified + err.Error()}
	}
	return renderTypes(x, header(x, t, installed), uses)
}

// header says which version the facts are for, where it was read, and what a slot line holds.
func header(x *typeindex.Index, t target, installed []string) string {
	matching := 0
	for _, v := range installed {
		if v == t.version || strings.HasPrefix(v, t.version+".") {
			matching++
		}
	}
	index := "type index " + x.Version
	if matching > 1 {
		index += fmt.Sprintf(", the newest of %d that match %s", matching, t.version)
	}
	holds := "Each slot: kind, type, default and [flags] as the index holds them; no brackets: the source states no flag."
	if !x.Flags {
		holds = "Each slot: kind, type and default; this index has no slot flags (unknown), rebuild it: " + buildIndex
	}
	return "Type facts for Niagara " + t.version + " (" + t.from + "), " + index + ", most used first. " + holds
}

func howMany(installed []string) string {
	if len(installed) == 0 {
		return "no type index is installed; build it: " + buildIndex
	}
	return fmt.Sprintf("%d type indexes are installed (%s)", len(installed), strings.Join(installed, ", "))
}

// indexedVersions names the versions dir holds.
func indexedVersions(dir string) []string {
	if dir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for i, f := range files {
		files[i] = strings.TrimSuffix(filepath.Base(f), ".json")
	}
	return files
}
