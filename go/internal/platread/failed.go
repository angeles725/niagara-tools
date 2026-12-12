package platread

import (
	"regexp"
	"strings"
)

// javaThrow is the first line of a Java stack trace (a class name ending in Exception or Error).
// Live (4.14.0.162): plat exits 0 after printing javax.baja.security.AuthenticationException for a
// wrong daemon password, and after a NullPointerException, so its exit code alone does not tell a
// failure from an answer.
//
// Under `plat script` (4.15.6.20, #1181) the trace can follow the prompt and begin with a space, and a
// cause line reads "Caused by: <class>", so indentation and that prefix are allowed before the class.
var javaThrow = regexp.MustCompile(`(?m)^[ \t]*(?:Caused by: )?(([a-z][\w$]*\.)+[A-Z][\w$]*(Exception|Error))\b`)

// failure names why plat failed when it exited 0 with a stack trace, or "" when it answered.
func failure(answer string) string {
	thrown := ""
	if m := javaThrow.FindStringSubmatch(answer); m != nil {
		thrown = m[1]
	}
	switch {
	case thrown == "":
		return ""
	case strings.HasSuffix(thrown, "AuthenticationException"):
		return "the daemon refused the user or password of the env file (" + thrown + ")"
	default:
		return "plat failed: " + thrown
	}
}
