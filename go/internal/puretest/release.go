package puretest

import (
	"os/exec"
	"regexp"
	"strconv"
)

// bannerMajor reads the major version of what `javac -version` prints: "javac 1.8.0_402" is 8, "javac 21.0.12" is 21.
// The banner may follow other lines (JAVA_TOOL_OPTIONS notices).
var bannerMajor = regexp.MustCompile(`(?m)^javac (?:1\.)?([0-9]+)`)

// hasRelease reports whether the javac of the banner has --release, which javac 9 introduced. A banner that cannot
// be read, or javac that cannot be run, gives false: the -source/-target flags that every javac accepts.
func hasRelease(banner string) bool {
	m := bannerMajor.FindStringSubmatch(banner)
	if m == nil {
		return false
	}
	major, err := strconv.Atoi(m[1])
	return err == nil && major >= 9
}

// compileFlags make javac emit Java 8 classes from the Java 8 API alone: --release 8 where javac has it, so a
// Java 9+ API is a compile error on a JDK 21 as it is under the JDK 8 of CI, else -source 8 -target 8 (JDK 8's
// javac has no --release). Like buildmodule, read UTF-8 sources even when the host locale defaults to ASCII.
func compileFlags(javac string) []string {
	banner, _ := exec.Command(javac, "-version").CombinedOutput()
	if hasRelease(string(banner)) {
		return []string{"--release", "8", "-nowarn", "-encoding", "UTF-8"}
	}
	return []string{"-source", "8", "-target", "8", "-nowarn", "-encoding", "UTF-8"}
}
