#!/usr/bin/env bash
# lint-poll-no-ping.sh — WARNs a driver whose poll path fails points on a timeout (readFail) and never tells the device's health.
#
# In the driver framework a failed poll is not a failed ping: BProxyExt.readFail marks the point and nothing else, and during a
# timeout the single poll thread of the network waits (driver-rt javax/baja/driver/util/BPollScheduler.java:826-866), so a dead
# device that stays "up" keeps being polled and costs the full timeout on every request of every cycle. The BACnet driver pings
# on each poll timeout and calls readFail only after maxPollTimeouts (bacnet-rt javax/baja/bacnet/BBacnetDevice.java:245-256,
# :1978-2000); Modbus counts every unanswered request toward down (modbusAsync BModbusAsyncNetwork.java:328-349). The BACnet
# timeout path is the same in 4.15.6.20 by bytecode (block 1480 §1480.8); 4.13 is not verified. The guide states the rule in
# prose (types/driver-authoring.md § 5); lint-driver-scaffold checks the doPing stub only. [ev: issue #1246]
# [ev: corpus B1480 §1480.5] [ev: corpus B1480 §1480.8] [ev: code BBacnetDevice.java:1978-2000] [ev: code BModbusAsyncNetwork.java:328-349]
#
# Scans *.java under <src-root> (a module artifact's src/), dot-dirs, srcTest/ and a part's own test/ and build/ not entered. The
# module is every file of the root. Java is read as code. A poll class is a class that extends BProxyExt (a class of another
# file that extends one counts) or implements BIPollable. A row is each readFail( call in a poll class that sits (a) in the catch
# of a timeout or I/O exception (a type whose name holds Timeout, or IOException, InterruptedIOException, SocketException,
# ConnectException, UnknownHostException, EOFException, TransactionException), or (b) in a branch on a null response (the
# then-branch of `if (x == null)`, the else of `if (x != null)`), when no class of the module calls pingFail( or ping() outside a
# method named doPing. A module with no proxy extension and no pollable class gets no row.
# The rule is per module, not per call path: a pingFail( or ping() anywhere outside doPing clears every row of the root, even one
# in a class that has nothing to do with the poll. A readFail in a generic catch (Exception) is not read. The poll budget
# checklist and statistics slots (#1247) and NDriver message timeouts are out of scope. Advisory: WARN, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/pollnoping on the shared engine go/internal/lint (go/README.md). This
# wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go
# source, then this script execs `n4lint lint-poll-no-ping <args>`. Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-poll-no-ping.sh [--strict] <src-root>
#   Row:  WARN  lint-poll-no-ping  <file>:<line>  readFail() <in the catch of a timeout or I/O exception|in the branch for a null response>: no class of this module calls pingFail() or ping() outside doPing() ... (types/driver-authoring.md § 5)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: PNP1 -- treating any readFail as a timeout branch WARNs fine() and other(); dropping the null-branch case clears poll2 and poll3
# Mutation: PNP2 -- counting a pingFail inside doPing as a ping clears the warn fixture; counting only pingFail misses ping()
# Mutation: PNP3 -- dropping the class test (BProxyExt, BIPollable) WARNs Helper.poll
# Mutation: PNP4 -- dropping the srcTest/test/build prune WARNs the proxy extension in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-poll-no-ping: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-poll-no-ping "$@"
