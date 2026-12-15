package migrationreadiness

import (
	"regexp"
	"strings"
)

// A build file pins Java 8 by a javac flag (-source, -target), a Gradle property (sourceCompatibility,
// targetCompatibility), a Maven property or tag, or an Ant attribute; a --release anywhere in the same file (Gradle
// options.release, Maven <release>, Ant release=) makes the compiler check the Java 8 API, and the file has no row.
var (
	flagRe   = regexp.MustCompile(`(?:^|[\s'"\[,(])(-source|-target)\b['",=<\s\]]*(?:1\.)?8\b`)
	compatRe = regexp.MustCompile(`\b(sourceCompatibility|targetCompatibility)\b\s*[=(]?\s*` +
		`(?:JavaVersion\.VERSION_(?:1_)?8\b|["']?(?:1\.)?8\b)`)
	xmlRe = regexp.MustCompile(`<(maven\.compiler\.source|maven\.compiler\.target|source|target)>\s*(?:1\.)?8\s*<|` +
		`\b(source|target)="(?:1\.)?8"`)
	release = regexp.MustCompile(`--release|options\.release|<release>|maven\.compiler\.release|\brelease="`)
)

// scanBuild reads a build file's lines: one java8-flags row per line that pins Java 8, none when the file sets a
// release.
func scanBuild(lines []string) []hit {
	for _, ln := range lines {
		if release.MatchString(ln) && !commented(ln) {
			return nil
		}
	}
	var out []hit
	for i, ln := range lines {
		if commented(ln) {
			continue
		}
		key := ""
		if m := flagRe.FindStringSubmatch(ln); m != nil {
			key = m[1]
		} else if m := compatRe.FindStringSubmatch(ln); m != nil {
			key = m[1]
		} else if m := xmlRe.FindStringSubmatch(ln); m != nil {
			key = m[1] + m[2]
		}
		if key != "" {
			out = append(out, hit{line: i + 1, cat: catFlags, msg: flagMsg(key)})
		}
	}
	return out
}

// commented: the line is a whole-line comment of Gradle, Maven or Ant.
func commented(ln string) bool {
	t := strings.TrimSpace(ln)
	for _, p := range []string{"//", "*", "/*", "<!--"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}
