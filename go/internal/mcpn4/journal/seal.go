package journal

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Each journal line ends with the CRC-32 of the text before it, so that a line changed after it
// was written is never read as another record, or skipped (#1820). A line written before carries
// none and is read as it was.

const (
	sealKey = "crc"
	// sealShape is the end of a sealed line; h stands for a hex digit.
	sealShape     = `, "crc": "hhhhhhhh"}`
	reasonChanged = "ChecksumError"
)

var wholeSeal = regexp.MustCompile(`, "crc": "[0-9a-f]{8}"\}`)

func sealOf(text []byte) []byte {
	return fmt.Appendf(nil, `, "%s": "%08x"}`, sealKey, crc32.ChecksumIEEE(text))
}

// seal is line, one encoded object, with its checksum as the last member.
func seal(line []byte) []byte {
	text := line[:len(line)-1]
	return append(text, sealOf(text)...)
}

// changed says that raw, decoded as entry (nil: no object), is a sealed line that no longer
// matches its seal. A line that was only cut short is not.
func changed(raw []byte, entry *pyjson.Object) bool {
	if entry == nil { // a whole seal inside is a record glued to another or split off
		return wholeSeal.Match(raw) || nearSeal(raw)
	}
	if _, sealed := entry.Get(sealKey); !sealed {
		return false
	}
	at := len(raw) - len(sealShape)
	return at < 0 || !bytes.Equal(raw[at:], sealOf(raw[:at]))
}

// nearSeal says that raw ends as a sealed line with at most one byte changed.
func nearSeal(raw []byte) bool {
	at := len(raw) - len(sealShape)
	if at < 0 {
		return false
	}
	wrong := 0
	for i, c := range raw[at:] {
		hex := c >= '0' && c <= '9' || c >= 'a' && c <= 'f'
		if want := sealShape[i]; want == 'h' && !hex || want != 'h' && c != want {
			wrong++
		}
	}
	return wrong <= 1
}

// unsealed is entry without its checksum: no view carries it.
func unsealed(entry *pyjson.Object) *pyjson.Object {
	if _, sealed := entry.Get(sealKey); !sealed {
		return entry
	}
	out := pyjson.NewObject()
	for _, k := range entry.Keys() {
		if k != sealKey {
			out.Set(k, get(entry, k))
		}
	}
	return out
}
