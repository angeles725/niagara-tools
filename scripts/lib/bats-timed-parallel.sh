#!/usr/bin/env bash
# Bats runs this adapter once per shard. Nested Bats runs must not reuse its log.
unset BATS_PARALLEL_BINARY_NAME
log=${BATS_SUITE_JOBLOG:?missing private job log}
unset BATS_SUITE_JOBLOG
exec parallel --joblog "$log" "$@"
