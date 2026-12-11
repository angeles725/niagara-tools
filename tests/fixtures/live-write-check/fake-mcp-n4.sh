#!/usr/bin/env bash
# fake-mcp-n4.sh — a stand-in for go/bin/mcp-n4: tests/live-write-check.bats only needs an executable to name.
echo "fake mcp-n4 must not be started: the fake n4call never starts a server" >&2
exit 99
