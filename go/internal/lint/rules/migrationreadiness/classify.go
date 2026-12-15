package migrationreadiness

import "strings"

// javaEE are the packages that left the JDK in Java 11, and javaEEAnnotations the javax.annotation classes among them.
var (
	javaEE = []string{"javax.xml.bind", "javax.activation", "javax.xml.ws", "javax.xml.soap", "javax.jws",
		"javax.transaction", "org.omg"}
	javaEEAnnotations = map[string]bool{"Generated": true, "PostConstruct": true, "PreDestroy": true, "Resource": true,
		"Resources": true}
)

// supportedSun are the com.sun packages that are supported JDK or third-party API, not internals.
var supportedSun = []string{"com.sun.jna", "com.sun.mail", "com.sun.management", "com.sun.net.httpserver",
	"com.sun.source",
	"com.sun.tools.javac", "com.sun.nio.sctp", "com.sun.security.auth", "com.sun.security.jgss", "com.sun.jdi",
	"com.sun.jarsigner"}

// internalName: parts name a sun.* or an unsupported com.sun.* JDK internal. An import (all) names a package or a
// class; any other use must name a class (an upper-case part) under at least three parts, so a variable called sun
// is no hit.
func internalName(parts []string, all bool) bool {
	name := strings.Join(parts, ".")
	sun := parts[0] == "sun" && len(parts) > 1
	comSun := len(parts) > 2 && parts[0] == "com" && parts[1] == "sun"
	if !sun && !comSun {
		return false
	}
	for _, p := range supportedSun {
		if hasPrefix(name, p) {
			return false
		}
	}
	if all {
		return true
	}
	if len(parts) < 3 {
		return false
	}
	for _, p := range parts[1:] {
		if p != "" && p[0] >= 'A' && p[0] <= 'Z' {
			return true
		}
	}
	return false
}

func hasPrefix(name, pre string) bool { return name == pre || strings.HasPrefix(name, pre+".") }

// classify judges one dotted name; call is true when a "(" follows it and imp when it is the name of an import.
func classify(parts []string, call, imp bool) (string, string) {
	name, last := strings.Join(parts, "."), parts[len(parts)-1]
	tail := strings.Join(parts[max(0, len(parts)-2):], ".") + "("
	prev := ""
	if len(parts) > 1 {
		prev = parts[len(parts)-2]
	}
	switch {
	case internalName(parts, imp):
		return catInternal, internalMsg(name)
	case hasPrefix(name, "java.security.acl"):
		return catSecurity, securityMsg("java.security.acl")
	case hasPrefix(name, "java.security.Policy"):
		return catSecurity, securityMsg("java.security.Policy")
	case last == "SecurityManager":
		return catSecurity, securityMsg("SecurityManager")
	case call && (last == "getSecurityManager" || last == "setSecurityManager"):
		return catSecurity, securityMsg(tail)
	case call && prev == "AccessController" && strings.HasPrefix(last, "doPrivileged"):
		return catSecurity, securityMsg(tail)
	case call && prev == "Policy" && (last == "getPolicy" || last == "setPolicy"):
		return catSecurity, securityMsg(tail)
	}
	for _, p := range javaEE {
		if hasPrefix(name, p) {
			return catJavaEE, javaEEMsg(name)
		}
	}
	if len(parts) > 2 && parts[0] == "javax" && parts[1] == "annotation" && javaEEAnnotations[parts[2]] {
		return catJavaEE, javaEEMsg(name)
	}
	return "", ""
}
