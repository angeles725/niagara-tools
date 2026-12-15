package stubcompile

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
)

var versionRE = regexp.MustCompile(`javac\s+(?:1\.)?(\d+)`)

// Major returns the major version a `javac -version` line names ("javac 1.8.0_402" is 8, "javac 21.0.1" is 21).
func Major(line string) (int, error) {
	m := versionRE.FindStringSubmatch(line)
	if m == nil {
		return 0, fmt.Errorf("cannot read a javac version from %q", line)
	}
	return strconv.Atoi(m[1])
}

// ReleaseFlags are the javac flags that compile for Java 8: `--release 8` on a javac that has it (9 and later),
// `-source 8 -target 8` on javac 8 itself. -Xlint:-options silences the "source value 8 is obsolete" warning.
func ReleaseFlags(javac string) ([]string, error) {
	out, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s -version: %v", javac, err)
	}
	major, err := Major(string(out))
	if err != nil {
		return nil, err
	}
	if major <= 8 {
		return []string{"-source", "8", "-target", "8"}, nil
	}
	return []string{"--release", "8", "-Xlint:-options"}, nil
}
