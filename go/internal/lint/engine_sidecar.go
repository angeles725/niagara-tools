package lint

import (
	"os"
	"sync"
)

// SidecarOpen is the disk read behind ReadSidecar; a test replaces it to count the reads.
var SidecarOpen = os.ReadFile

// sidecar is what one read of a path returned, an error included (a missing file is asked for once too).
type sidecar struct {
	data []byte
	err  error
}

var sidecars struct {
	mu     sync.Mutex
	runs   int // Run calls in progress; the cache exists while one is
	byPath map[string]sidecar
}

// beginSidecars opens the sidecar cache for one Run and returns the call that closes it. The cache is shared by
// the Runs in progress at once (their paths differ, or their files do not change: a test's t.TempDir) and dropped
// when the last one ends, so a later Run reads the files again.
func beginSidecars() func() {
	sidecars.mu.Lock()
	defer sidecars.mu.Unlock()
	if sidecars.runs++; sidecars.runs == 1 {
		sidecars.byPath = map[string]sidecar{}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			sidecars.mu.Lock()
			defer sidecars.mu.Unlock()
			if sidecars.runs--; sidecars.runs == 0 {
				sidecars.byPath = nil
			}
		})
	}
}

// ReadSidecar reads a file a rule looks at beside the ones the engine walks (a module's gradle.properties, its
// settings and build scripts, BUILD-STATE.md), from disk once per Run however many rules or roots ask for it: the
// result, error included, is kept by path until the Run ends (#1567). Outside a Run it reads every time. The bytes
// are shared: a caller must not modify them.
func ReadSidecar(p string) ([]byte, error) {
	sidecars.mu.Lock()
	defer sidecars.mu.Unlock()
	if sidecars.byPath == nil {
		return SidecarOpen(p)
	}
	if sc, ok := sidecars.byPath[p]; ok {
		return sc.data, sc.err
	}
	data, err := SidecarOpen(p)
	sidecars.byPath[p] = sidecar{data, err}
	return data, err
}

// flushAnd flushes the report and ends the run's sidecar cache.
func (r *report) flushAnd(end func()) { r.out.Flush(); end() }
