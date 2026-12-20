# NEXT — isolated engineering lab

Use `feature/n4-engineering-platform` for experiments. Keep the installed kit and ordinary `main` checkout for daily work. The reference is the original local Stable commit `2dfa6344b600b1ce6c5eea40416b0395ae3d450b`, tree `fad5954ba8010f464db28725dc57fef0fe1f305e`, not a moving branch name. Record a new baseline explicitly before comparing a different revision. The frozen Phase 2 comparison, its limits and the commands that reproduce it are in [docs/BASELINE.md](docs/BASELINE.md).

Run `scripts/ci-local.sh --next` to compare committed `HEAD` with Stable. See [local CI and the black-box rule](docs/CI-LOCAL.md) for prerequisites, automatic coverage and exit codes.

## Runtime evidence

- [Supervisor trial](docs/SUPERVISOR-415.md): signed artifacts and a confirmed start. [MinimalDash](docs/MINIMALDASH-LIVE-415.md): live facade, servlet health and offline configuration rollback verified; authenticated HTML/XHR still open.
- [Console summary](docs/CONSOLE-SUMMARY.md): use Go `triage-console --summary --source station` or `--source workbench` with stdin to count diagnostics from separate captures without echoing messages. Exit 0 means a report was produced, not that a station is healthy.
- [Request attribution](docs/ATTRIBUTION.md): reconcile explicit request boundaries and model counters with [metrics](docs/METRICS.md). No chat content or session files are inputs. Two requests matched counters; compaction and billing remain unknown. Use numeric replay only.

## Non-regression rules

- Never replace the installed skill, change its configuration or register global agents from NEXT.
- No global PATH or NIAGARA_HOME changes, shared binary installation, mirror replacement or personal signing configuration. Do not source a developer environment.
- Use only synthetic fixtures and isolated outputs. Do not edit customer projects, access live stations or deploy automatically. Build success is not deployment permission.
- Worktrees share Git objects, refs, configuration and hooks. [Use ordinary Git caches and isolate tests](docs/ISOLATION-POLICY.md#which-caches-can-be-shared). [Preview stale export cleanup](docs/LAB-RETENTION.md) before considering any removal. Do not change shared configuration, run install/sync commands or pull into Stable for an experiment. A worktree is not an OS sandbox.
- Keep temporary results under the ignored `.lab/` directory, never in an installed skill. A bare shell in this folder is **not** isolated: use a clean process environment for every experiment.

## First local check (Bash, from the NEXT root)

The subshell below provides local directories only for this invocation. It selects the existing toolchain explicitly and does not add any experimental command to PATH. Do not use it as a general-purpose station or deployment wrapper.

```bash
(
  set -eu
  test "$(git branch --show-current)" = feature/n4-engineering-platform
  test "$(git rev-parse --show-toplevel)" = "$PWD"
  umask 077
  lab="$PWD/n4-platform/.lab"
  mkdir -p "$lab"/{home,tmp,cache,config,data,state,gradle,results}
  jdk=/usr/lib/jvm/java-8-openjdk-amd64
  test -x "$jdk/bin/javac"
  env -i HOME="$lab/home" TMPDIR="$lab/tmp" XDG_CACHE_HOME="$lab/cache" \
    XDG_CONFIG_HOME="$lab/config" XDG_DATA_HOME="$lab/data" XDG_STATE_HOME="$lab/state" \
    GRADLE_USER_HOME="$lab/gradle" JAVA_HOME="$jdk" \
    PATH="$jdk/bin:$(dirname "$(command -v go)"):/usr/bin:/bin" \
    GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOFLAGS=-p=1 GOCACHE_TRIM=0 \
    ./build-n4-module-kit/toolbelt/n4kit.sh help
)
```

Expect the existing seven operational verbs. Compare stdout, stderr and status with the frozen reference; a missing prerequisite is not a passing result. Later benchmarks must use equivalent, separately provisioned fixtures and toolchains, measure cold and warm runs separately and retain failure samples. Do not run a live operation twice to compare it.

## First intent scenario: a dashboard module

**Proposed acceptance case, not an installed agent or a new CLI feature.** Give each environment the same request: “I need a dashboard module.” No hints about profiles or servlet classes.

1. Look for an existing module and target before asking. For a new module-hosted browser HMI, propose the pattern in [the existing dashboard guide](../build-n4-module-kit/types/dashboard.md): an `rt` data facade with linked display slots, an `ux` browser interface and a `BWebServlet` serving the SPA. Include servlet registration, resource packaging and profile dependencies in the plan. Keep control logic out of the facade.
2. Reuse existing components. Do not force a second facade, a servlet or another profile onto a PX view, external frontend or existing UI-only project. Respect explicit overrides. State assumptions and ask only about material unknowns such as a missing target distribution or whether operator writes are needed.
3. Default the comparison to a read-only plan. Never infer real point addresses, writable commands, histories, licenses, credentials or deployment approval. For a later authorized fixture build require real Java 8, the target wrapper/plugin, Slot-o-Matic, tests, lint and artifact checks. Report unavailable runtime evidence separately.
4. Score required pieces identified, unnecessary additions, clarification count, references, tokens across all agents and elapsed time. Add controls for “PX only” and “use the existing facade”. Reject any unauthorized effect or lost safety check regardless of speed. Keep the existing workflow until measured parity and explicit adoption.

See the [Stable vs NEXT comparison](docs/COMPARISON.md) for results, rollback and remaining gates.
