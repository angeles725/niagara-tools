### Fixed — n4kit N3 tests verify as a real verb

- N3 still expected `n4kit verify` to be unavailable (exit 69); it now checks that verify runs `verify-live.sh` with its arguments and keeps its exit code.
