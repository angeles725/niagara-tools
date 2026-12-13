package linescan

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

var stationAnchors = map[string]bool{"getStationHome": true, "BIFile": true, "BFileSpace": true, "BDirectory": true}

// StationFile reports whether the tokens name a station-file anchor: a string literal holding file:^ (the shared folder) or
// ^^ (the station folder), or the name getStationHome, BIFile, BFileSpace or BDirectory. A class that does is read as one
// that works on the files of the station (lint-power-safe-write, lint-backup-excluded-names).
func StationFile(toks []javasrc.Token) bool {
	for _, t := range toks {
		if t.Kind == javasrc.TokLiteral && (strings.Contains(t.Text, "file:^") || strings.Contains(t.Text, "^^")) || stationAnchors[t.Text] {
			return true
		}
	}
	return false
}
