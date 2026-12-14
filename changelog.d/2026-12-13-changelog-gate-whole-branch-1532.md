### Fixed — pre-push changelog gate judges the whole branch, not the remote→local delta of a force-push (#1532)

- The gate reads the merge base with `origin/main` up to the pushed commit (`prepush.branchRange`).
- A force-push that only rewrites a commit already carrying a fragment, or a fixup folded into one, passes.
- A branch with a behaviour commit lacking a fragment and a `Changelog: none (...)` trailer still fails.
- The other pre-push gates keep the pushed range; with no `origin/main` the pushed range stands.
