package rules

import (
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/logflood"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/spapollrate"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/subscribeloop"
)

// advisory is the registry's second part, run after base by --all: the rules of issues #1205, #1207 and #1208
// (a log call in a hot callback, a poll under the floor, subscribe( in an uncapped loop). Adding a rule here keeps
// rules.go under the 200-line ratchet.
func advisory() []lint.Spec {
	return []lint.Spec{
		logflood.Spec(),
		spapollrate.Spec(),
		subscribeloop.Spec(),
	}
}
