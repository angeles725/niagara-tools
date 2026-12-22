package buildmodule

import "github.com/angeles725/niagara-tools/go/internal/puretest"

// compileFlags are javac's: Java 8 source and bytecode as the module's toolchain builds it, from the Java 8 API
// alone (--release 8 where javac has it, so a Java 9+ API is an error on a JDK 21 as it is under CI's JDK 8; else
// -source 8 -target 8, which JDK 8's javac needs), no annotation processing (Slot-o-Matic is gradle's job, not this
// loop's), no warnings. puretest's tests are compiled the same way.
func (b *build) compileFlags(javac string) []string {
	banner, _ := b.command(javac, "-version").CombinedOutput()
	if puretest.HasRelease(string(banner)) {
		return []string{"--release", "8", "-nowarn", "-proc:none", "-encoding", "UTF-8"}
	}
	return []string{"-source", "8", "-target", "8", "-nowarn", "-proc:none", "-encoding", "UTF-8"}
}
