// Package livedoctrine is the one definition of the live doctrine set: the repository-relative paths of the cards
// whose every evidence pointer must resolve under `kit-cite-resolve --strict`. It is a leaf (standard library only),
// so the tools that must agree with the citation gate on which cards are live (the pre-push hook, the ci-local gate
// table) share it without importing each other (#1567 F6). livedoctrine_test.go pins which paths it takes; no shell
// copy exists.
package livedoctrine

import "regexp"

var live = regexp.MustCompile(`^(build-n4-module-kit/(types/[^/]+|METHODOLOGY|BUILD-LOOP|ORCHESTRATION|SOURCES|build-verify|corpus-index|README|skill/SKILL|toolbelt/INDEX)\.md|go/README\.md|CONTRIBUTING\.md|README\.md)$`)

// Is reports whether the repository-relative path is a live doctrine card.
func Is(path string) bool { return live.MatchString(path) }
