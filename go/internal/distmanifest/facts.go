package distmanifest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// MaxFactsBytes caps the facts file.
const MaxFactsBytes = 4 << 20

// Facts are the target's facts, in the shape issue #1301 proposes for restore_facts: host.osName, osVersion,
// architecture, nreVersion, vmVersion and modules (an array of {name, version} or an object name -> version).
// These key names are taken from that proposal's wording, not from a reply of a real station.
type Facts struct {
	Host struct {
		OSName       string `json:"osName"`
		OSVersion    string `json:"osVersion"`
		Architecture string `json:"architecture"`
		NREVersion   string `json:"nreVersion"`
		VMVersion    string `json:"vmVersion"`
	} `json:"host"`
	Modules map[string]string `json:"-"`
}

// LoadFacts reads and validates a facts file.
func LoadFacts(path string) (Facts, error) {
	f, err := os.Open(path)
	if err != nil {
		return Facts{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxFactsBytes+1))
	if err != nil {
		return Facts{}, err
	}
	if len(b) > MaxFactsBytes {
		return Facts{}, fmt.Errorf("facts file is larger than %d bytes", MaxFactsBytes)
	}
	var out Facts
	if err := json.Unmarshal(b, &out); err != nil {
		return Facts{}, fmt.Errorf("facts file is not the expected JSON: %v", err)
	}
	var raw struct {
		Modules json.RawMessage `json:"modules"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return Facts{}, fmt.Errorf("facts file is not the expected JSON: %v", err)
	}
	out.Modules = map[string]string{}
	if len(raw.Modules) == 0 {
		return out, nil
	}
	var list []struct{ Name, Version string }
	if json.Unmarshal(raw.Modules, &list) == nil {
		for _, m := range list {
			if m.Name == "" {
				return Facts{}, errors.New("facts file: a module has no name")
			}
			out.Modules[m.Name] = m.Version
		}
		return out, nil
	}
	if err := json.Unmarshal(raw.Modules, &out.Modules); err != nil {
		return Facts{}, errors.New("facts file: modules must be an array of {name, version} or an object name -> version")
	}
	return out, nil
}

// Unmet is one dependency the target does not meet; Target says what the target has.
type Unmet struct {
	Dep    Dep
	Target string
}

const notOnTarget = "not on the target"

// Compare checks every dependency the facts can answer. skipped are the dependencies the facts shape has no
// field for (brand, model, app, part) or the target did not report: they are neither met nor unmet.
func Compare(m Manifest, f Facts) (unmet []Unmet, skipped []Dep) {
	h := f.Host
	for _, d := range m.Deps {
		var target string
		var known, ok bool
		switch d.Kind {
		case "module":
			target, known = f.Modules[d.Name]
			if !known {
				target = notOnTarget
			}
			ok = known && meets(d.Rel, d.Version, target)
			known = true
		case "os":
			target, known, ok = pick(d, h.OSName, h.OSVersion)
		case "arch":
			target, known, ok = pick(d, h.Architecture, "")
		case "nre":
			target, known, ok = pickVersion(d, h.NREVersion)
		case "vm":
			target, known, ok = pickVersion(d, h.VMVersion)
		}
		switch {
		case !known:
			skipped = append(skipped, d)
		case !ok:
			unmet = append(unmet, Unmet{Dep: d, Target: target})
		}
	}
	return unmet, skipped
}

// pick compares a part by name, then by version when both sides have one.
func pick(d Dep, name, version string) (target string, known, ok bool) {
	if name == "" {
		return "", false, false
	}
	if name != d.Name {
		return "name " + name, true, false
	}
	if d.Version == "" || version == "" {
		return "", true, true
	}
	return version, true, meets(d.Rel, d.Version, version)
}

func pickVersion(d Dep, have string) (target string, known, ok bool) {
	if d.Version == "" {
		return "", true, true
	}
	if have == "" {
		return "", false, false
	}
	return have, true, meets(d.Rel, d.Version, have)
}

// meets reports whether have satisfies a dependency on want under rel: minimum (the default) is >=, maximum is <=,
// exact is the same text. An unknown rel is read as exact, the strict reading. An empty want asks only for presence.
func meets(rel, want, have string) bool {
	want, have = strings.TrimSpace(want), strings.TrimSpace(have)
	switch {
	case want == "":
		return true
	case rel == "" || rel == "minimum":
		return compareVersions(have, want) >= 0
	case rel == "maximum":
		return compareVersions(have, want) <= 0
	}
	return have == want
}

// compareVersions compares dotted versions segment by segment, numerically when both segments are numbers;
// a missing segment reads as 0.
func compareVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		x, y := "0", "0"
		if i < len(as) {
			x = as[i]
		}
		if i < len(bs) {
			y = bs[i]
		}
		nx, ex := strconv.ParseUint(x, 10, 64)
		ny, ey := strconv.ParseUint(y, 10, 64)
		switch {
		case ex == nil && ey == nil && nx != ny:
			return cmp3(nx < ny)
		case (ex != nil || ey != nil) && x != y:
			return cmp3(x < y)
		}
	}
	return 0
}

func cmp3(less bool) int {
	if less {
		return -1
	}
	return 1
}
