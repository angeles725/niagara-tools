package stationsnapshot

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// snapshotRun is station-snapshot over two arguments, with the host's sha256sum on PATH.
func snapshotRun(args ...string) (int, string, string) {
	var out, errs bytes.Buffer
	env := map[string]string{"PATH": "/usr/bin:/bin"}
	code := Command(Host{Now: time.Now})(args, cli.Stdio{Out: &out, Err: &errs, Getenv: func(k string) string { return env[k] }})
	return code, out.String(), errs.String()
}

func put(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// listing is every entry under dir with its mode and link target or content.
func listing(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b.WriteString(info.Mode().String() + " " + p)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			to, _ := os.Readlink(p)
			b.WriteString(" -> " + to)
		case d.Type().IsRegular():
			text, _ := os.ReadFile(p)
			b.WriteString(" " + string(text))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// B6: an out dir that is, contains or lies inside the station once resolved, or a file in it that leads into the
// station, is refused and nothing is written.
func TestAnOutDirThatLeadsIntoOrAroundTheStationIsRefused(t *testing.T) {
	const inside, contains = "station-snapshot: <out-dir> must not be inside <station-dir>\n", "station-snapshot: <out-dir> must not contain <station-dir>\n"
	into := func(p string) string {
		return "station-snapshot: " + p + " leads into <station-dir>; nothing was copied\n"
	}
	for _, c := range []struct {
		name, station, out, link, to, want string
	}{
		{"a link to the station", "st", "out", "out", "st", inside},
		{"a link into the station", "st", "out", "out", "st/sub", inside},
		{"a missing path below a link", "st", "out/x/y", "out", "st", inside},
		{"a station given as a link", "alias", "st", "alias", "st", inside},
		{"a parent of the station", "st", ".", "", "", contains},
		{"a file that is a link to a station file", "st", "out", "out/config.bog", "st/config.bog", into("{out}/config.bog")},
		{"a dangling manifest link into the station", "st", "out", "out/manifest.json", "st/new.json", into("{out}/manifest.json")},
	} {
		d := t.TempDir()
		put(t, d+"/st/config.bog", "bog", 0o600)
		put(t, d+"/st/console.txt", "log", 0o600)
		put(t, d+"/st/sub/keep", "keep", 0o600)
		if c.link != "" {
			if err := os.MkdirAll(filepath.Dir(d+"/"+c.link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(d+"/"+c.to, d+"/"+c.link); err != nil {
				t.Fatal(err)
			}
		}
		out := d + "/" + c.out
		if c.out == "." {
			out = d
		}
		before := listing(t, d)
		code, stdout, stderr := snapshotRun(d+"/"+c.station, out)
		if want := strings.ReplaceAll(c.want, "{out}", out); code != ExitEnv || stdout != "" || stderr != want {
			t.Errorf("%s: exit %d stdout %q stderr %q", c.name, code, stdout, stderr)
		}
		if after := listing(t, d); after != before {
			t.Errorf("%s: something was written:\n%s", c.name, after)
		}
	}
}

// B7: a manifest that could not be written fails the run and is not reported as written.
func TestAManifestThatCannotBeWrittenFailsTheRun(t *testing.T) {
	d := t.TempDir()
	put(t, d+"/st/config.bog", "bog", 0o644)
	put(t, d+"/out/manifest.json", "old", 0o444)
	code, stdout, stderr := snapshotRun(d+"/st", d+"/out")
	if code != ExitFailed || !strings.Contains(stderr, d+"/out/manifest.json: Permission denied\n") {
		t.Errorf("exit %d stderr %q", code, stderr)
	}
	if want := "station-snapshot: 1 file(s) copied; manifest.json could not be saved in " + d + "/out\n"; !strings.HasSuffix(stdout, want) || strings.Contains(stdout, "written") {
		t.Errorf("stdout %q", stdout)
	}
	if b, _ := os.ReadFile(d + "/out/manifest.json"); string(b) != "old" {
		t.Errorf("manifest.json holds %q", b)
	}
}
