package reportmodule

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// runEnv is fx.run with extra environment entries (KEY=value) given to the process.
func (fx readyFx) runEnv(t *testing.T, extra []string, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	s := cli.Stdio{Out: &o, Err: &e, Getenv: func(k string) string {
		if k == ToolbeltEnv {
			return fx.tb
		}
		return ""
	}}
	code = mainEnv(append(args, fx.root), s, append([]string{"PATH=" + os.Getenv("PATH")}, extra...))
	return code, o.String(), e.String()
}

// lastLine is the last non-empty line of out.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	return lines[len(lines)-1]
}

// TestReadyEndsWithTheFolderToInstallInto (#1485): a READY report ends with `install into: <installation>/modules`,
// the installation being the marker's source= of a mirror compile home.
func TestReadyEndsWithTheFolderToInstallInto(t *testing.T) {
	t.Parallel()
	fx := newReadyFx(t)
	src := filepath.Join(t.TempDir(), "Niagara-4.15.3.28")
	must(t, os.WriteFile(filepath.Join(fx.home, ".niagara-mirror"), []byte("source="+src+"\n"), 0o644))
	code, out, errOut := fx.run(t, fullArgs(fx, "acmesigner")...)
	if want := "install into: " + src + "/modules"; code != ExitClean || errOut != "" || lastLine(out) != want {
		t.Errorf("exit %d stderr %q, last line %q, want %q:\n%s", code, errOut, lastLine(out), want, out)
	}
	if !strings.Contains(out, "n4_station_runtime") {
		t.Errorf("the read-back is gone:\n%s", out)
	}
}

// TestReadyInstallIntoOtherSources: a mirror whose marker names no source falls back to STATION_MODULES_DIR; a
// real compile home (no marker) is its own modules/; with none of them the line says the folder is unknown
// instead of guessing one.
func TestReadyInstallIntoOtherSources(t *testing.T) {
	t.Parallel()
	station := filepath.Join(t.TempDir(), "station", "modules")
	t.Run("STATION_MODULES_DIR", func(t *testing.T) {
		fx := newReadyFx(t)
		_, out, _ := fx.runEnv(t, []string{"STATION_MODULES_DIR=" + station}, fullArgs(fx, "acmesigner")...)
		if want := "install into: " + station; lastLine(out) != want {
			t.Errorf("last line %q, want %q", lastLine(out), want)
		}
	})
	t.Run("real home", func(t *testing.T) {
		fx := newReadyFx(t)
		must(t, os.Remove(filepath.Join(fx.home, ".niagara-mirror")))
		_, out, _ := fx.run(t, fullArgs(fx, "acmesigner")...)
		if want := "install into: " + fx.home + "/modules"; lastLine(out) != want {
			t.Errorf("last line %q, want %q", lastLine(out), want)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		fx := newReadyFx(t)
		_, out, _ := fx.run(t, "--ready")
		if got := lastLine(out); !strings.HasPrefix(got, "install into: unknown (") {
			t.Errorf("last line %q, want \"install into: unknown (...\"", got)
		}
	})
}

// TestReadyNotReadyPrintsNoInstallLine: a jar that is not ready is not delivered anywhere, so no line; --json
// carries the folder as install_into on a ready jar.
func TestReadyNotReadyPrintsNoInstallLine(t *testing.T) {
	t.Parallel()
	fx := newReadyFx(t)
	_, out, _ := fx.run(t, fullArgs(fx, "othersigner")...)
	if strings.Contains(out, "install into") {
		t.Errorf("a NOT READY report names an install folder:\n%s", out)
	}
	src := filepath.Join(t.TempDir(), "Niagara-4.15.3.28")
	must(t, os.WriteFile(filepath.Join(fx.home, ".niagara-mirror"), []byte("source="+src+"\n"), 0o644))
	_, js, _ := fx.run(t, append(fullArgs(fx, "acmesigner"), "--json")...)
	if want := `"install_into": "` + src + `/modules"`; !strings.Contains(js, want) {
		t.Errorf("json has no %s:\n%s", want, js)
	}
}
