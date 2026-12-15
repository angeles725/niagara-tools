package cisteps

// The one-page quick-reference cards (build-n4-module-kit/quickref/) are generated from BUILD-LOOP.md, the lint
// headers, the types/ guides and the scaffold output (#1575). Its Go test, TestCommittedCardsAreCurrent, runs
// `quickref --check` over the real kit, so a change to any of those sources (or to a card) fails here until
// `cd go && go run ./cmd/quickref ../build-n4-module-kit` regenerates the cards. CI runs the same test in the Go step.
func init() {
	Gates = append(Gates, Gate{
		Name: "go test ./internal/quickref (quickref --check: the committed cards are current)", Twins: []string{goStep},
		Pkgs:     []string{"internal/quickref"},
		Triggers: []string{kitTree, "go/internal/lintindex/**", "go/internal/scaffoldmodule/**", "go/internal/lintheader/**"},
	})
}
