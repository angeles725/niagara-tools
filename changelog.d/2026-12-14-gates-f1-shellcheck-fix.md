### Fixed — tests/ci-local-parallel.bats: the shellcheck 0.10 SC2016 note on the rendezvous gate command (#1567 F1)

- The single-quoted loop is the command a gate runs later, so its `$(seq)` and `$i` are meant to stay unexpanded.
