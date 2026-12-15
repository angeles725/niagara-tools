// Package templatedrift implements template-drift: a read-only report of which kit fixes a module's own copy of a
// template lacks (issue #1572). A module built from the dashboard-login or service-job template carries the template's
// classes; a fix made to the template later never reaches it. The tool fingerprints the known classes and methods as
// token sequences (tokens.go: comments and white space gone, a string or char literal one token), takes the old and
// the current shape of each from the kit's fix history (fixes_*.go: data, so a run never reads version control), and
// says per module root which template it came from, the shape found and the fixes missing.
//
// One responsibility per file: tokens.go the Java tokenizer, match.go the token pattern, fixes.go the fix table type,
// fixes_login.go and fixes_export.go its rows, scan.go the module roots below a path, check.go the shape of a root,
// report.go the printed lines, command.go the arguments and the exit codes.
package templatedrift
