#!/usr/bin/env bash
# lint-trust-all-tls.sh — FAILs module code that turns TLS checking off or carries its own key store.
#
# A station's client socket factory never approves a host by default: it starts with an ExemptionApprover that returns
# false (nre-ext CryptoCoreClientSocketFactory.java:36, DefaultExemptionApprover.java:5-9), and the always-true approver
# is installed only in bootstrap mode (niagaraDriver BNiagaraStation.java:549-570, TransientExemptionApprover.java:6-13).
# A module that installs its own trust manager, an always-true hostname verifier or approver, or loads its own key store
# brings back for good the state the platform allows only during a bootstrap: any server is accepted. The module takes
# its sockets from the platform (CertManagerFactory.getInstance().getClientSocketFactory(...)) and the peer's CA goes
# into the station's trust store (types/security.md § 10.1). [ev: issue #1237] [ev: corpus B1479 §1479.2]
# [ev: code niagaraDriver-rt com/tridium/nd/BNiagaraStation.java:549-570] [ev: code niagaraDriver-rt com/tridium/nd/TransientExemptionApprover.java:6-13]
#
# Scans *.java under <src-root>; dot-dirs, srcTest/, a part's own test/ and build/ and every -wb part (client-side
# Workbench code) are not entered. Java is read as code: a pattern in a comment, a Javadoc or a string never matches.
# FAIL rows: (1) a class that implements X509TrustManager or extends X509ExtendedTrustManager, or `new` of either with
# a body; (2) setDefaultHostnameVerifier( or setHostnameVerifier( given a lambda that returns true, an anonymous
# HostnameVerifier whose only returns are `return true;`, an ALLOW_ALL constant, or the name of one declared in the
# same file (a constant or local assigned such a lambda or class, a method that returns one, `new X()` of a class
# whose verify() only returns true), and a class implementing HostnameVerifier whose verify() only returns true;
# (3) a class that implements ExemptionApprover (or `new` of it with
# a body) and any setExemptionApprover( call; (4) KeyStore.getInstance( in a file that also calls .load( with a first
# argument other than null (load(null, null) builds an empty in-memory store and is clean). A cast to X509TrustManager,
# a parameter of that type and the platform socket factory are clean. A reviewed exception is `// lint-ok: <reason>`
# on the line directly above the row: the row becomes a WARN (exit 1 under --strict) that prints the reason; a marker
# with no reason, one further up and one that trails code do not waive.
# Not seen: a trust manager built by reflection, one inside a bundled third-party jar, one inherited through a module
# base class in another file, and a key store whose bytes arrive through a helper; those are read on the source only.
#
# Implementation: rule package go/internal/lint/rules/trustalltls on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-trust-all-tls <args>`.
# Needs `go` on PATH to build (exit 3 otherwise). A FAIL lint is rolled out with the sweep of BUILD-LOOP.md § 5 (counts
# only in the public repository).
#
# Usage:  lint-trust-all-tls.sh [--strict] <src-root>
#   Row:  FAIL  lint-trust-all-tls  <file>:<line>  <what>; a module takes TLS from the platform (CertManagerFactory.getInstance().getClientSocketFactory(...)) ... (types/security.md § 10.1)
#         WARN  lint-trust-all-tls  <file>:<line>  waived (<reason>): <what> (types/security.md § 10.1)
#   Exit: 0  no FAIL (a WARN is 0) · 1  any FAIL, or any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: TAT1 -- dropping the anonymous-class alternative leaves `new X509TrustManager() {` clean
# Mutation: TAT2 -- matching the raw line (no comment/literal blanking) FAILs the commented and quoted forms
# Mutation: TAT3 -- accepting a marker with no reason (or one that is not on the line above) waives the row
# Mutation: TAT4 -- dropping the srcTest/test/build prune or the -wb skip reads the trust managers in test and -wb source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-trust-all-tls: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-trust-all-tls "$@"
