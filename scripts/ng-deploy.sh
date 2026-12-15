#!/usr/bin/env bash
# scripts/ng-deploy.sh — Niagara N4 module deploy wrapper
# Usage: ng-deploy.sh [--mode A|B|C] [--env-file PATH] [--no-backup] [--full-backup] [--keep N]
#        ng-deploy.sh [--no-deploy] [--with-slotomatic] [--strict-slotomatic] [--no-gate] [--install-into-home]
#        ng-deploy.sh ... [--target <name>]: records the deploy in <module-root>/.deploy-targets
#        (build.sh --target reads it) and, when <module-root>/.build-targets has a [<name>] block, takes
#        NIAGARA_HOME, NIAGARA_USER_HOME, JAVA_HOME and STATION_MODULES_DIR from it (--help: "Build targets").
#        ng-deploy.sh [--gradle-prop k=v]...   (forwarded to gradlew as -Pk=v, as build.sh does)
#        ng-deploy.sh [--build-state <file>]   (the build-state.v1 envelope whose expected_signer the deploy expects)
#        ng-deploy.sh [--help] [--version]
# See docs/GOTCHAS.md and CLAUDE.md for decisions and invariants.
set -u

# Implementation: the Go module at <repo>/go (go/cmd/ng-deploy, go/internal/ngdeploy). This script is only the
# launcher: go/go-tool.sh `go_tool_bin` builds go/bin/ng-deploy when the binary is missing or older than a Go
# source, then this script execs it. Needs `go` on PATH to build; no Go toolchain or a failed build is exit 3.
# --help prints go/internal/ngdeploy/usage.txt (options, env variables, exit codes).
# The env file is read as plain KEY=value assignments (go/internal/envfile), never sourced: $NAME, ${NAME} and a
# leading ~ expand as under bash, and a line that would run a command is refused with its file and line number.
# A flag wins over the same option variable in the env file, and NO_GATE=1 or NO_BACKUP=1 there is refused
# (exit 10) unless --no-gate or --no-backup is given.
# NIAGARA_HOME must be a mirror (build-n4-module-kit/toolbelt/mirror-niagara-home.sh): a real installation is exit 10
# before gradle runs unless --install-into-home, and a deploy that stops puts <NIAGARA_HOME>/modules back as it was.
# A mirror build gets build.sh's user.home isolation (go/internal/gradleenv) and --no-daemon.
# The expected signer is read as build.sh reads it (#1149): a configured niagaraSigningAlias, which must equal the
# module's expected_signer in its BUILD-STATE envelope (--build-state <file>, else <module-root>/BUILD-STATE.md, else
# the kit's BUILD-STATE.src.md), else that record; a differing or malformed record is exit 10 before the build, and only with no record does the
# signer of the deployed jars decide. The envelope's niagara_target (#1158) is the Niagara version of the station:
# a STATION_MODULES_DIR of another major.minor is exit 55 before the build; an unreadable version is a WARN.
# readlink -f: a linked copy of this file still finds ../go, while VERSION and the default verify-module and
# schema-risk tools are taken from the directory of the INVOKED path.
NG_DEPLOY_DIR="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via NG_DEPLOY_DIR
. "$NG_DEPLOY_DIR/lib/cli.sh" || exit 3
cli_name ng-deploy.sh
NG_DEPLOY_GO="$(cd "$NG_DEPLOY_DIR/.." && pwd)/go"
[ -f "$NG_DEPLOY_GO/go-tool.sh" ] || die "$EXIT_PREREQ" "no Go module at $NG_DEPLOY_GO (go-tool.sh missing)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via NG_DEPLOY_GO
. "$NG_DEPLOY_GO/go-tool.sh"
NG_DEPLOY_BIN="$(go_tool_bin "$NG_DEPLOY_GO" ng-deploy)" || exit "$EXIT_PREREQ"
NG_DEPLOY_SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/$(basename "${BASH_SOURCE[0]}")"
export NG_DEPLOY_SCRIPT
exec "$NG_DEPLOY_BIN" "$@"
