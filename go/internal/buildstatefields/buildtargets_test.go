package buildstatefields

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const twoTargets = `# the installs this module runs on
[v414]
niagara_home = /n4/mirror-4.14
niagara_user_home = /n4/user-4.14
jdk = /usr/lib/jvm/java-8-openjdk-amd64
modules_dir = /mnt/c/Niagara/4.14/modules
niagara_target = 4.14.0.162
plugin_version = 7.6.17

[v415]
niagara_home = /n4/mirror-4.15
niagara_target = 4.15
`

// Rule: a block per target; the keys are niagara_home, niagara_user_home, jdk, modules_dir, niagara_target and
// plugin_version, each optional; comments and blank lines, and a CRLF file with a BOM, are read as in the other
// files of the module root.
func TestParseBuildTargetsReadsOneBlockPerTarget(t *testing.T) {
	t.Parallel()
	want := []BuildTarget{
		{Name: "v414", Home: "/n4/mirror-4.14", UserHome: "/n4/user-4.14", JDK: "/usr/lib/jvm/java-8-openjdk-amd64",
			ModulesDir: "/mnt/c/Niagara/4.14/modules", Version: "4.14.0.162", Plugin: "7.6.17"},
		{Name: "v415", Home: "/n4/mirror-4.15", Version: "4.15"},
	}
	for name, text := range map[string]string{"plain": twoTargets, "windows file": "\xef\xbb\xbf" + strings.ReplaceAll(twoTargets, "\n", "\r\n")} {
		got, err := ParseBuildTargets(text)
		if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("%s: got %+v, %v; want %+v", name, got, err, want)
		}
	}
	if got, err := ParseBuildTargets("# only a comment\n\n"); err != nil || len(got) != 0 {
		t.Errorf("a file with no block: got %+v, %v", got, err)
	}
}

// Rule: a file that does not read is an error naming the line and what is wrong; nothing is guessed.
func TestParseBuildTargetsRefusesAMalformedFile(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, text, want string }{
		{"a key before any block", "niagara_home = /x\n", `line 1: "niagara_home = /x" is outside a [target] block`},
		{"a block name that is not a name", "[v 4]\n", `line 1: "[v 4]" is not a target name (letters, digits, '.', '_' and '-', starting with a letter or a digit)`},
		{"an empty block name", "[]\n", `line 1: "[]" is not a target name`},
		{"the block twice", "[a]\n[b]\n[a]\n", `line 3: target "a" is given twice (first at line 1)`},
		{"an unknown key", "[a]\nniagara_hom = /x\n", `line 2: unknown key "niagara_hom" (want niagara_home, niagara_user_home, jdk, modules_dir, niagara_target, plugin_version, expected_signer)`},
		{"a key twice", "[a]\njdk = /x\njdk = /y\n", `line 3: jdk is given twice in target "a"`},
		{"no =", "[a]\nniagara_home /x\n", `line 2: "niagara_home /x" is not "key = value"`},
		{"an empty value", "[a]\nniagara_home =\n", `line 2: niagara_home has no value`},
		{"a home written with ~", "[a]\nniagara_home = ~/n4\n", `line 2: niagara_home "~/n4" must be written out in full (no ~ and no $VARIABLE: the file is read as it is)`},
		{"a path with a variable", "[a]\nmodules_dir = $HOME/m\n", `line 2: modules_dir "$HOME/m" must be written out in full`},
		{"a bad version", "[a]\nniagara_target = 4\n", `line 2: niagara_target "4" is not ` + TargetPattern},
		{"a bad plugin", "[a]\nplugin_version = x\n", `line 2: plugin_version "x" is not ` + PluginPattern},
	} {
		_, err := ParseBuildTargets(c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v; want it to contain %q", c.name, err, c.want)
		}
	}
}

func writeTargets(t *testing.T, text string) (root string) {
	t.Helper()
	root = t.TempDir()
	if err := os.WriteFile(filepath.Join(root, BuildTargetsFile), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// Rule: no file is "no block file" (found false, no error: the caller builds as before); a file that is there
// answers for the target, and an unknown target or a malformed file is an error naming the file.
func TestReadBuildTargetFindsTheBlockOfATarget(t *testing.T) {
	t.Parallel()
	if _, found, err := ReadBuildTarget(t.TempDir(), "v414"); found || err != nil {
		t.Errorf("no file: found %v, err %v; want neither", found, err)
	}
	root := writeTargets(t, twoTargets)
	got, found, err := ReadBuildTarget(root, "v415")
	if !found || err != nil || got.Home != "/n4/mirror-4.15" || got.Name != "v415" {
		t.Errorf("v415: got %+v, %v, %v", got, found, err)
	}
	path := filepath.Join(root, BuildTargetsFile)
	if _, found, err = ReadBuildTarget(root, "v413"); !found || err == nil ||
		err.Error() != path+`: no target "v413" (the file has: v414, v415)` {
		t.Errorf("unknown target: found %v, err %v", found, err)
	}
	bad := writeTargets(t, "[a]\nnope = 1\n")
	if _, found, err = ReadBuildTarget(bad, "a"); !found || err == nil || !strings.HasPrefix(err.Error(), filepath.Join(bad, BuildTargetsFile)+":2: unknown key") {
		t.Errorf("malformed: found %v, err %v", found, err)
	}
	empty := writeTargets(t, "# nothing yet\n")
	if _, _, err = ReadBuildTarget(empty, "a"); err == nil || !strings.Contains(err.Error(), `no target "a" (the file has no target)`) {
		t.Errorf("empty file: %v", err)
	}
}
