package preflight

import (
	"io/fs"
	"maps"
	"os"
	"strings"
	"testing"
)

// Preflight has no target selector. Check each block against its own home, not the positional home.
func TestBuildTargetRows(t *testing.T) {
	const (
		pass = "PASS  jdk8          JDK 8 found: @D@/jvm/eight/\n" +
			"PASS  plugin-pin    plugin 7.6.17 found in niagara_home/etc/m2\n" +
			"SKIP  jar-lock      lsof not in PATH — install lsof to enable jar-lock detection\n"

		warn     = "WARN  build-target  @D@/gr/.build-targets "
		advice   = " — correct niagara_home or niagara_target in this block\n"
		stale    = "[stale]\nniagara_home = @D@/install-4.15.6\nniagara_target = 4.15.6.20\n"
		staleRow = warn + "[stale] records niagara_target 4.15.6.20, but niagara_home @D@/install-4.15.6 is Niagara 4.14.0.162" + advice
	)
	for _, tt := range []struct {
		name, targets, rows string
	}{
		{"no file", "", ""},
		{"same major.minor despite patch and spelling", "[same]\nniagara_home=@D@/install-4.15.6\nniagara_target=4.014.3.1\n", ""},
		{"no comparison without both fields", "[one]\nniagara_target=4.14\n[two]\nniagara_home=@D@/install-4.15.6\n" +
			"[three]\nniagara_home=@D@/install-4.15.6\nniagara_target=unknown\n", ""},
		{"no guess from a directory name", "[missing]\nniagara_home=@D@/empty-4.14.0\nniagara_target=4.15\n", ""},
		{"malformed file is not a verified mismatch", stale + "[stale]\n", ""},
		{"mismatches in file order around a good target", "\ufeff# targets\n" + stale +
			"[good]\nniagara_home=@D@/nh\nniagara_target=4.15\n" +
			"[another]\nniagara_target=5.14\nniagara_home=@D@/install-4.15.6\n",
			staleRow + warn + "[another] records niagara_target 5.14, but niagara_home @D@/install-4.15.6 is Niagara 4.14.0.162" + advice},
		{"mirror matches but its source differs", "[mirror]\nniagara_home=@D@/mirror\nniagara_target=4.15\n",
			warn + "[mirror] records niagara_target 4.15, but the installation @D@/install-4.15.6 " +
				"(the source of mirror @D@/mirror) is Niagara 4.14.0.162" + advice},
		{"only the first mismatch in a block", "[mirror]\nniagara_home=@D@/mirror\nniagara_target=4.13\n",
			warn + "[mirror] records niagara_target 4.13, but niagara_home @D@/mirror is Niagara 4.15.6.20" + advice},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := t.TempDir()
			expand := func(s string) string { return strings.ReplaceAll(s, "@D@", d) }
			mk(t, d, "jvm/eight/release=JAVA_VERSION=\"1.8.0\"", "nh/etc/m2/7.6.17/", "gr/settings.gradle.kts=\"7.6.17\"",
				"empty-4.14.0/modules/", "mirror/.niagara-mirror=source="+d+"/install-4.15.6\n", "mounts=ext4 / ext4 rw 0 0\n")
			writeBaja(t, d+"/nh", "4.15.6.20")
			writeBaja(t, d+"/install-4.15.6", "4.14.0.162")
			writeBaja(t, d+"/mirror", "4.15.6.20")
			if tt.targets != "" {
				mk(t, d, "gr/.build-targets="+expand(tt.targets))
			}
			before := targetTree(t, d)
			env := map[string]string{"PATH": d + "/bin", "N4_FSTYPE_MOUNTS_FILE": d + "/mounts"}
			code, out, errOut := pf((&fakeHost{}).host(), env, "--jvm-dir", d+"/jvm", d+"/nh", d+"/gr")
			if want := expand(pass + tt.rows); code != 0 || out != want || errOut != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, stdout %q, empty stderr", code, out, errOut, want)
			}
			if !maps.Equal(before, targetTree(t, d)) {
				t.Error("preflight changed the fixture tree")
			}
		})
	}
}

// targetTree records the input names and contents, including the synthetic installations.
func targetTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := os.DirFS(dir)
	tree := map[string]string{}
	err := fs.WalkDir(files, ".", func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			tree[path+"/"] = ""
			return nil
		}
		data, err := fs.ReadFile(files, path)
		tree[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}
