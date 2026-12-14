package buildstatefields

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// BuildTargetsFile is the module root's list of build targets (#1486): one [name] block per Niagara install a
// module is built and delivered for, so one name, --target <name>, names both the deploy record of
// .deploy-targets and the build target. build.sh and ng-deploy.sh read it; neither writes it.
//
// A comment is a whole line starting with "#"; a "#" inside a value is part of it. Keys, each optional:
//
//	[v414]
//	niagara_home      = /n4/mirror-4.14      the Niagara home the build runs against (a mirror)
//	niagara_user_home = /n4/user-4.14        NIAGARA_USER_HOME of ng-deploy.sh
//	jdk               = /usr/lib/jvm/java-8  the JDK 8 (build.sh $JAVA8, ng-deploy.sh JAVA_HOME)
//	modules_dir       = /mnt/c/N4/modules    the station's modules folder (STATION_MODULES_DIR)
//	niagara_target    = 4.14.0.162           the niagara_target of BUILD-STATE.md, for this target
//	plugin_version    = 7.6.17               the plugin_version of BUILD-STATE.md, for this target
//	expected_signer   = acme-sign            the expected_signer of BUILD-STATE.md, for this target (`unknown` is none)
const BuildTargetsFile = ".build-targets"

// The keys of a block, in the order the messages list them.
var buildTargetKeys = []string{"niagara_home", "niagara_user_home", "jdk", "modules_dir", TargetField, PluginField, SignerKey}

// BuildTarget is one block; a key the block lacks is "". The version fields are "" for `unknown` too.
type BuildTarget struct {
	Name, Home, UserHome, JDK, ModulesDir string
	Version, Plugin                       string // niagara_target, plugin_version
	Signer                                string // expected_signer: the signing alias of this install's jars, "" for none
}

var targetBlockName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ParseError is a line of the file that does not read.
type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

// ParseBuildTargets reads the text of a .build-targets file, the blocks in file order. The first line that does
// not read is a *ParseError: a key outside a block, a block that is not a name or is given twice, an unknown key
// or one given twice, a value that is empty, is written with ~ or $ (the file is read as it is), or is not a
// version where one is due.
func ParseBuildTargets(text string) ([]BuildTarget, error) {
	var blocks []BuildTarget
	firstLine, seen := map[string]int{}, map[string]bool{}
	for i, line := range strings.Split(strings.TrimPrefix(text, "\xef\xbb\xbf"), "\n") {
		n, line := i+1, strings.TrimSpace(line)
		fail := func(format string, a ...any) ([]BuildTarget, error) {
			return nil, &ParseError{n, fmt.Sprintf(format, a...)}
		}
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "["):
			name := strings.TrimSuffix(strings.TrimPrefix(line, "["), "]")
			if !strings.HasSuffix(line, "]") || !targetBlockName.MatchString(name) {
				return fail("%q is not a target name (letters, digits, '.', '_' and '-', starting with a letter or a digit)", line)
			}
			if first, dup := firstLine[name]; dup {
				return fail("target %q is given twice (first at line %d)", name, first)
			}
			firstLine[name], seen = n, map[string]bool{}
			blocks = append(blocks, BuildTarget{Name: name})
		case len(blocks) == 0:
			return fail("%q is outside a [target] block", line)
		default:
			key, value, ok := strings.Cut(line, "=")
			key, value = strings.TrimSpace(key), strings.TrimSpace(value)
			if !ok {
				return fail("%q is not \"key = value\"", line)
			}
			if err := setBlockKey(&blocks[len(blocks)-1], key, value, seen); err != "" {
				return fail("%s", err)
			}
		}
	}
	return blocks, nil
}

// setBlockKey stores one key of the open block, and says what is wrong ("" when nothing is).
func setBlockKey(t *BuildTarget, key, value string, seen map[string]bool) string {
	fields := map[string]*string{"niagara_home": &t.Home, "niagara_user_home": &t.UserHome, "jdk": &t.JDK,
		"modules_dir": &t.ModulesDir, TargetField: &t.Version, PluginField: &t.Plugin, SignerKey: &t.Signer}
	switch dst := fields[key]; {
	case dst == nil:
		return fmt.Sprintf("unknown key %q (want %s)", key, strings.Join(buildTargetKeys, ", "))
	case seen[key]:
		return fmt.Sprintf("%s is given twice in target %q", key, t.Name)
	case value == "":
		return key + " has no value"
	case (key == TargetField || key == PluginField) && value != SignerUnknown && !ValidVersion(value):
		pattern := TargetPattern
		if key == PluginField {
			pattern = PluginPattern
		}
		return fmt.Sprintf("%s %q is not %s", key, value, pattern)
	case key == SignerKey && value != SignerUnknown && !ValidSigner(value):
		return fmt.Sprintf("%s %q is not %s", key, value, SignerPattern)
	case key != TargetField && key != PluginField && key != SignerKey && (strings.HasPrefix(value, "~") || strings.Contains(value, "$")):
		return fmt.Sprintf("%s %q must be written out in full (no ~ and no $VARIABLE: the file is read as it is)", key, value)
	default:
		seen[key] = true
		if value != SignerUnknown || (key != TargetField && key != PluginField && key != SignerKey) {
			*dst = value
		}
		return ""
	}
}

// ReadBuildTarget is the block of target in <root>/.build-targets. found is false, with no error, when the module
// has no such file (it builds as before); a file that is there and cannot be read, does not read, or has no block
// of that name is an error naming it (and, for an unknown name, the targets it has).
func ReadBuildTarget(root, target string) (t BuildTarget, found bool, err error) {
	path := filepath.Join(root, BuildTargetsFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return t, false, nil
	}
	if err != nil {
		return t, true, fmt.Errorf("%s: %w", path, err)
	}
	blocks, err := ParseBuildTargets(string(data))
	var parse *ParseError
	if errors.As(err, &parse) {
		return t, true, fmt.Errorf("%s:%d: %s", path, parse.Line, parse.Msg)
	}
	var names []string
	for _, b := range blocks {
		if b.Name == target {
			return b, true, nil
		}
		names = append(names, b.Name)
	}
	has := "has no target"
	if len(names) > 0 {
		has = "has: " + strings.Join(names, ", ")
	}
	return t, true, fmt.Errorf("%s: no target %q (the file %s)", path, target, has)
}
