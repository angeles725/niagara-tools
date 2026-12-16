// Package n4report compares saved MCP inventories without a station session.
package n4report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// Inventories holds two compatible v1 snapshots validated by Load.
type Inventories struct {
	before, after snapshot
}

var (
	ErrBefore = errors.New("unreadable or invalid before inventory")
	ErrAfter  = errors.New("unreadable, invalid or incompatible after inventory")
)

// Load reads two inventory export files without exposing their contents in errors.
func Load(before, after string) (*Inventories, error) {
	var p Inventories
	if !p.before.load(before) {
		return nil, ErrBefore
	}
	if !p.after.load(after) || !p.before.comparable(p.after) {
		return nil, ErrAfter
	}
	return &p, nil
}

func load(path string, v any) bool {
	const limit = 16 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > limit {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	// One extra byte detects a growing file without allocating beyond the cap.
	data := make([]byte, info.Size()+1)
	n, err := io.ReadFull(f, data)
	if err != io.ErrUnexpectedEOF || n != len(data)-1 || !utf8.Valid(data[:n]) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(data[:n]))
	d.UseNumber()
	return unambiguous(d, 0, false) && json.Unmarshal(data[:n], v) == nil
}

// A repeated key can silently turn truncated:true into false in encoding/json.
// Bound collections before decoding typed slices too: millions of null records
// fit in a small file. Require ASCII after lowering fields; slot keys stay exact.
func unambiguous(d *json.Decoder, depth int, slots bool) bool {
	token, err := d.Token()
	if err != nil || depth > 32 {
		return false
	}
	delim, container := token.(json.Delim)
	if !container {
		return true
	}
	seen := map[string]bool{}
	for i := 0; d.More(); i++ {
		if i >= 200000 {
			return false
		}
		var key string
		if delim == '{' {
			name, err := d.Token()
			if err != nil {
				return false
			}
			key = name.(string)
			if !slots {
				key = strings.ToLower(key)
			}
			if seen[key] || (!slots && utf8.RuneCountInString(key) != len(key)) {
				return false
			}
			seen[key] = true
		}
		if !unambiguous(d, depth+1, key == "slots") {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}
