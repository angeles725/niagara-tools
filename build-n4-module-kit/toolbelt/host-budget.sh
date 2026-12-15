#!/usr/bin/env bash
# host-budget.sh — toolbelt entry point of go/cmd/host-budget, the shared-host gate (pids cgroups, the
# thread budget, the Go build cache, disk use) to read before heavy work (BUILD-LOOP.md § 7 Shared host).
# scripts/ci-local.sh runs the same binary before any CI step. [ev: retro r8-t47-host-budget Δ1]
#
# Implementation: the Go module at <repo>/go (go/internal/hostbudget). This wrapper is the stable entry
# point: go/go-tool.sh `go_tool_bin` builds go/bin/host-budget when the binary is missing or older than a
# Go source, then this script execs it. Needs `go` on PATH to build.
#
# Usage:  host-budget.sh [--cgroup-root DIR] [--proc-root DIR] [--pids-pct N] [--gocache DIR]
#                        [--gocache-gb N] [--disk-pct N] [--disk-min-free SIZE] [--mount PATH]... [--git DIR] [--strict]
# --git DIR (opt-in, #1495) adds one row: the zero-byte files under DIR's .git/objects (a work tree, a linked worktree,
#   followed to its common dir, or the repository directory): PASS git-objects 0/0, or FAIL git-objects <n>/0 naming the first five and
#   the way out (delete them, run fsck, re-add the files). A DIR that is no repository is exit 3. No VCS command runs.
# Disk rows: / and every --mount (default /mnt/c when present), each checked once.
# --disk-pct N (default 90; scripts/ci-local.sh passes 95) FAILs a mount above N% used;
# --disk-min-free SIZE (40G, 500M) replaces the percent and FAILs a mount with less free space. Each row names the percent, the free space and the limit:
#   (N% used, X.XGB free = N bytes, fail above P%)   or, with the floor, (..., fail below X.XGB free).
# (retro 2026-11-15 coordination-stretch T2, T13)
# Exits:  0 every row PASS, or WARN rows without --strict · 1 a FAIL row, or a WARN row under --strict ·
#         2 usage (an unknown flag or argument, a value out of range) · 3 an unreadable cgroup root or --git DIR, no Go toolchain or a failed build
# VCS-free by design (kit-links L2).
set -u

# readlink -f: resolve a symlinked copy of this file (report-module test toolbelts) to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'host-budget: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" host-budget)" || exit 3
exec "$BIN" "$@"
