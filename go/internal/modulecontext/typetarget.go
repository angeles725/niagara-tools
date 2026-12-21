package modulecontext

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/niagaraversion"
	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// target is a Niagara version and where it was read; the zero value is none.
type target struct{ version, from string }

// The Gradle plugin a release ships, as scaffold-module pins it; and build.sh's pattern of the settings default.
var (
	pluginTarget  = map[string]string{"7.3.40": "4.13", "7.6.17": "4.14", "7.6.22": "4.15"}
	pluginDefault = regexp.MustCompile(`niagaraPluginVersion(?:"\))?[^)]*getOrElse\("([0-9][0-9.]+)"\)`)
)

// statedTarget is the target the module's own files state, the most authoritative statement first.
func statedTarget(root string) (target, error) {
	for _, read := range []func(string) (target, error){stateTarget, listedTarget, gradleHomeTarget, pluginPinTarget} {
		if t, err := read(root); err != nil || t.version != "" {
			return t, err
		}
	}
	return target{}, nil
}

// stateTarget is the niagara_target <root>/BUILD-STATE.md records for the module (named as its directory or as its
// parts).
func stateTarget(root string) (target, error) {
	text, err := os.ReadFile(filepath.Join(root, "BUILD-STATE.md"))
	if errors.Is(err, fs.ErrNotExist) {
		return target{}, nil
	}
	if err != nil {
		return target{}, fmt.Errorf("BUILD-STATE.md: %w", err)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return target{}, err
	}
	var parts []string
	for name := range indexed.ReadOwn(root).Types {
		parts = append(parts, name)
	}
	slices.Sort(parts)
	for _, name := range append([]string{filepath.Base(abs)}, parts...) {
		rec, err := buildstatefields.ModuleTarget(string(text), name)
		if err != nil {
			return target{}, fmt.Errorf("BUILD-STATE.md: %w", err)
		}
		if rec.Version != "" {
			return target{rec.Version, "niagara_target in BUILD-STATE.md"}, nil
		}
	}
	return target{}, nil
}

// listedTarget is what the blocks of <root>/.build-targets agree on: their niagara_target, else their niagara_home.
func listedTarget(root string) (target, error) {
	const file = buildstatefields.BuildTargetsFile
	text, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, fs.ErrNotExist) {
		return target{}, nil
	}
	if err != nil {
		return target{}, fmt.Errorf("%s: %w", file, err)
	}
	blocks, err := buildstatefields.ParseBuildTargets(string(text))
	if err != nil {
		return target{}, fmt.Errorf("%s: %w", file, err)
	}
	var versions, homes []string
	for _, b := range blocks {
		if b.Version != "" {
			versions = append(versions, b.Version)
		}
		if v := homeVersion(b.Home); v != "" {
			homes = append(homes, v)
		}
	}
	key := "niagara_target"
	if len(versions) == 0 {
		key, versions = "niagara_home", homes
	}
	if len(versions) == 0 {
		return target{}, nil
	}
	var releases []string
	for _, v := range versions {
		releases = append(releases, niagaraversion.MajorMinor(v))
	}
	slices.Sort(releases)
	if releases = slices.Compact(releases); len(releases) > 1 {
		return target{}, fmt.Errorf("%s records %s (%s): record one in BUILD-STATE.md",
			file, strings.Join(releases, " and "), key)
	}
	version := versions[0]
	if slices.ContainsFunc(versions, func(v string) bool { return v != version }) {
		version = releases[0]
	}
	return target{version, key + " in " + file}, nil
}

func gradleHomeTarget(root string) (target, error) {
	home := property(filepath.Join(root, "gradle.properties"), "niagara_home")
	home = strings.NewReplacer(`\\`, `\`, `\:`, ":").Replace(home)
	return target{homeVersion(home), "niagara_home in gradle.properties"}, nil
}

// pluginPinTarget reads the release from the pinned Gradle plugin: all a fresh scaffold records.
func pluginPinTarget(root string) (target, error) {
	file := "gradle.properties"
	plugin := property(filepath.Join(root, file), "niagaraPluginVersion")
	if plugin == "" {
		file = "settings.gradle.kts"
		text, _ := os.ReadFile(filepath.Join(root, file)) // absent or unreadable: it states nothing
		for _, line := range strings.Split(string(text), "\n") {
			if m := pluginDefault.FindStringSubmatch(line); m != nil && !strings.HasPrefix(strings.TrimSpace(line), "//") {
				plugin = m[1]
				break
			}
		}
	}
	return target{pluginTarget[plugin], "the Gradle plugin " + plugin + " pinned in " + file}, nil
}

// property is the last value path gives key, "" when it gives none or cannot be read.
func property(path, key string) string {
	text, _ := os.ReadFile(path)
	value := ""
	for _, line := range strings.Split(string(text), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && strings.TrimSpace(k) == key {
			value = strings.TrimSpace(v)
		}
	}
	return value
}

// homeVersion is the version of the installation dir names (a drive path is read under the WSL mount), "" when there
// is none to read.
func homeVersion(dir string) string {
	path, _, err := winpath.ToWSL(dir)
	if err != nil || !filepath.IsAbs(path) {
		return ""
	}
	version, _, err := niagaraversion.InstallVersion(path)
	if err != nil {
		return ""
	}
	return version
}
