#!/usr/bin/env bash
# frontend-budget.sh — measures the front-end performance rules of a ux rc dir (poll cadence, visibility pause, no
# overlapping reads, no leaked subscription, script weight, time to first data) and fails when a number is over budget.
#
# A node harness (toolbelt/frontend-budget/, no npm dependency) loads index.html in a fake browser: a fake clock that
# drives setTimeout/setInterval, a fake document with visibilityState/visibilitychange and a fake station that answers
# fetch/XMLHttpRequest. It runs two simulated sessions (a healthy station; one slower than the poll period) and compares
# eight numbers with the budget: the module's own <ux-rc-dir>/frontend-budget.json, or --budget <file>, key by key over
# the kit defaults (build-n4-module-kit/frontend-budget.defaults.json). The rules, metrics and limits: frontend-budget/README.md.
#
# Usage:  frontend-budget.sh <ux-rc-dir> [--budget <file>]
# Exits:  0 every metric within budget · 1 a metric over budget, or the page did not load · 2 usage (bad argument, no
#         index.html, an unreadable or invalid budget file) · 3 environment (node is not on PATH, a harness fault)
# Never writes to <ux-rc-dir>. VCS-free by design (kit-links L2). [ev: issue #1578]
set -u

case "${1:-}" in
  -h | --help)
    # The header above is the help text: print it without the comment marker, up to the first code line.
    while IFS= read -r line; do
      case "$line" in '#!'*) continue ;; '#'*) printf '%s\n' "${line#\# }" ;; *) break ;; esac
    done < "${BASH_SOURCE[0]}"
    exit 0 ;;
esac
command -v node > /dev/null 2>&1 || { echo "frontend-budget: node is not on PATH (the harness is a node script; PREREQS.md)" >&2; exit 3; }
exec node "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/frontend-budget/run.js" "$@"
