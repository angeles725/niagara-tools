package puretest

import (
	"os"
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
func compileFlags(banner string) []string {
	if hasRelease(banner) {
		return []string{"--release", "8", "-nowarn", "-encoding", "UTF-8"}
	}
	return []string{"-source", "8", "-target", "8", "-nowarn", "-encoding", "UTF-8"}
}

// javacProbe is `javac -version` for one build, whose test and adapters compiles ask the same javac. A probe that
// exited 0 with a banner bannerMajor reads is kept while the javac found on PATH is the same file, unchanged;
// any other answer is not, so the next compile asks again, as every compile did before.
type javacProbe struct {
	path  string
	file  os.FileInfo
	flags []string
}

// compileFlags are the compileFlags of the banner javac prints now, or those kept for the same unchanged javac.
func (p *javacProbe) compileFlags(javac string) []string {
	path, before := executable(javac)
	if p.flags != nil && before != nil && path == p.path && unchanged(p.file, before) {
		return p.flags
	}
	banner, err := exec.Command(javac, "-version").CombinedOutput()
	flags := compileFlags(string(banner))
	p.flags = nil
	if _, after := executable(javac); err == nil && bannerMajor.Match(banner) && before != nil && after != nil && unchanged(before, after) {
		p.path, p.file, p.flags = path, before, flags
	}
	return flags
}

// executable is the file name resolves to on PATH and what stat says of it; nil when either fails.
func executable(name string) (string, os.FileInfo) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", nil
	}
	return path, info
}

// unchanged reports that b is the file a was, with the same size, mode and modification time.
func unchanged(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.Mode() == b.Mode() && a.ModTime().Equal(b.ModTime())
}
