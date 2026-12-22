package lint

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

var walkTxt = Selection{Names: []string{"*.txt"}, Prune: []string{"srcTest"}, PrunePaths: PartOutputs()}

// TestWalkReadsLinkedSources: a linked file or folder whose target is inside the root is read under the path
// of the link, wherever in the root it points (a pruned folder too), as the build reads it.
func TestWalkReadsLinkedSources(t *testing.T) {
	t.Parallel()
	root, _ := followTree(t)
	link(t, filepath.Join(root, "store/dir"), filepath.Join(root, "part/linked"))
	link(t, filepath.Join(root, "store/file.txt"), filepath.Join(root, "part/l.txt"))
	link(t, "../../Mod-rt/build/out.txt", filepath.Join(root, "part/src/l.txt"))
	got, err := Walk(root, walkTxt)
	want := []string{root + "/part/l.txt", root + "/part/linked/d.txt", root + "/part/src/a.txt", root + "/part/src/l.txt",
		root + "/store/dir/d.txt", root + "/store/file.txt"}
	if err != nil || joined(got) != joined(want) {
		t.Errorf("Walk = %q, %v\nwant %q", got, err, want)
	}
}

// TestWalkNamesALinkOutOfTheRoot: a folder, or a selected file, that leaves the root is not read; the walk
// is incomplete and names the link.
func TestWalkNamesALinkOutOfTheRoot(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ target, at string }{
		"folder":          {"outside/dir", "part/linked"},
		"file":            {"outside/file.txt", "part/l.txt"},
		"the root parent": {".", "part/up"},
	} {
		root, outside := followTree(t)
		at := filepath.Join(root, c.at)
		link(t, filepath.Join(filepath.Dir(outside), c.target), at)
		files, err := Walk(root, walkTxt)
		if want := "find: '" + at + "': " + ErrOutside.Error(); err == nil || err.Error() != want {
			t.Errorf("%s: err %v\nwant %s", name, err, want)
		}
		var we *WalkError
		if !errors.As(err, &we) || !errors.Is(we.Err, ErrOutside) {
			t.Errorf("%s: reason is not ErrOutside: %v", name, err)
		}
		if want := []string{root + "/part/src/a.txt", root + "/store/dir/d.txt", root + "/store/file.txt"}; joined(files) != joined(want) {
			t.Errorf("%s: files %q, want only those inside", name, files)
		}
	}
}

// TestWalkNamesAnUnreadableLink: a selected name that leads nowhere is a file nobody read.
func TestWalkNamesAnUnreadableLink(t *testing.T) {
	t.Parallel()
	root, _ := followTree(t)
	at := filepath.Join(root, "part/l.txt")
	link(t, filepath.Join(root, "gone"), at)
	var we *WalkError
	if _, err := Walk(root, walkTxt); !errors.As(err, &we) || we.Path != at || !errors.Is(we.Err, fs.ErrNotExist) {
		t.Errorf("err %v, want a WalkError on %s", err, at)
	}
}

// TestWalkIsSilentOnALinkThatHidesNothing: a cycle ends, and a link no source is named by, a pruned link
// name and a link under node_modules change nothing.
func TestWalkIsSilentOnALinkThatHidesNothing(t *testing.T) {
	t.Parallel()
	root, outside := followTree(t)
	writeSource(t, root, "node_modules/x.md")
	for at, target := range map[string]string{
		"part/up":              "..",
		"part/self":            root,
		"part/src/loop":        "..",
		"part/notes.md":        filepath.Join(outside, "file.txt"),
		"part/gone":            filepath.Join(root, "gone"),
		"node_modules/dep":     outside,
		"part/node_modules":    outside,
		"part/.hidden":         outside,
		"part/srcTest":         outside,
		"part/build-worktrees": outside,
		"Mod-rt/build/x":       outside,
	} {
		link(t, target, filepath.Join(root, at))
	}
	got, err := Walk(root, walkTxt)
	want := []string{root + "/part/src/a.txt", root + "/store/dir/d.txt", root + "/store/file.txt"}
	if err != nil || joined(got) != joined(want) {
		t.Errorf("Walk = %q, %v\nwant %q", got, err, want)
	}
}

// TestWalkPathsJudgeTheLinkPath: a -path selection looks at the path of the link.
func TestWalkPathsJudgeTheLinkPath(t *testing.T) {
	t.Parallel()
	root, outside := followTree(t)
	link(t, filepath.Join(outside, "file.txt"), filepath.Join(root, "part/l.txt"))
	link(t, filepath.Join(root, "store/file.txt"), filepath.Join(root, "part/src/l.txt"))
	got, err := Walk(root, Selection{Names: []string{"*.txt"}, Paths: []string{"*/src/*"}})
	if want := []string{root + "/part/src/a.txt", root + "/part/src/l.txt"}; err != nil || joined(got) != joined(want) {
		t.Errorf("Walk = %q, %v\nwant %q", got, err, want)
	}
}

// TestWalkRelativeRoot: a root given as a relative path judges an absolute link into it as inside.
func TestWalkRelativeRoot(t *testing.T) {
	root, _ := followTree(t)
	link(t, filepath.Join(root, "store/dir"), filepath.Join(root, "part/linked"))
	t.Chdir(root)
	if got, err := Walk(".", walkTxt); err != nil || len(got) != 4 {
		t.Errorf("Walk = %q, %v; want the 4 files", got, err)
	}
}

func writeSource(t *testing.T, root, rel string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
