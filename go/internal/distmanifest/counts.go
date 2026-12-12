package distmanifest

import "strings"

// Counts are the entry counts the report prints. Directory entries (a name ending in "/") are never counted
// except in Total.
type Counts struct{ Total, HDB, ADB, KR, Keystore int }

// CountEntries counts the entries named *.hdb and *.adb (the BBackupService default exclusions,
// BBackupService.java:132), named .kr (BBackupService.java:426, :1044: the key ring ~security/.kr) and the files
// under, or named, keystore. The match is on the name, case-insensitive for the two extensions.
func CountEntries(names []string) Counts {
	c := Counts{Total: len(names)}
	for _, n := range names {
		if strings.HasSuffix(n, "/") {
			continue
		}
		segs := strings.FieldsFunc(n, func(r rune) bool { return r == '/' || r == '\\' })
		if len(segs) == 0 {
			continue
		}
		base := segs[len(segs)-1]
		switch lower := strings.ToLower(base); {
		case strings.HasSuffix(lower, ".hdb"):
			c.HDB++
		case strings.HasSuffix(lower, ".adb"):
			c.ADB++
		}
		if base == ".kr" {
			c.KR++
		}
		for _, s := range segs {
			if s == "keystore" {
				c.Keystore++
				break
			}
		}
	}
	return c
}
