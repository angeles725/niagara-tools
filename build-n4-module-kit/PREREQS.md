# Prerequisites

What the kit's tools need on the machine, and what each one does when it is missing. Check this list before the
first build: a missing tool otherwise shows up late, as exit 3 or exit 10 in the middle of a session. The guide that
explains the concepts is [`docs/how-to-create-an-n4-module.md`](docs/how-to-create-an-n4-module.md); the per-session
procedure is [`BUILD-LOOP.md`](BUILD-LOOP.md) (§0.b is the preflight).

## The list

| Need | Why | When it is missing |
|---|---|---|
| **Java 8** (a full JDK 8, with `javac` and `keytool`) | Niagara 4 modules compile to Java 8 bytecode (major 52); gradle runs with it | `build.sh` exit **10** (no JDK 8); `preflight.sh` exit **1** (a `jdk8` FAIL row). `--compile-only` also needs `javac` |
| **Go** (the version in `go/go.mod`) on `PATH` | every toolbelt script is a launcher that builds its binary from `go/` on first use (`go/go-tool.sh`) | exit **3** from `scaffold-module.sh`, `orient-guard.sh`, `preflight.sh`, `build.sh`, `ng-deploy.sh`, `mirror-niagara-home.sh` and the other launchers |
| **bash**, **git**, `unzip`, `tar` | the launchers are bash; the deploy reads jars with `unzip` and writes its backup with `tar`; `git` records the deployed commit | `ng-deploy.sh`: a `module.xml` that `unzip` cannot read is exit **50**, a failed `tar` is exit **20**, a commit that cannot be read or written is exit **41** |
| **ext4 under WSL** for the source tree and `niagara_home` | a `/mnt/<drive>` path (9p/drvfs) is about 10 times slower per file; Gradle walks a thousand jars | not fatal: `build.sh` prints a WARN and goes on; the `jar-lock` row of `preflight.sh` is a SKIP |
| **A Niagara 4 installation** (`niagara_home`), as a **mirror** | the build compiles against it and its plugin; the plugin's `:jar` step writes into its `modules/` | `build.sh` exit **10** (not a `niagara_home`, or a real installation without `--install-into-home`); make the mirror with `toolbelt/mirror-niagara-home.sh <niagara_home> <mirror_dir>` (exit **1** not a `niagara_home`, **20** the guard refused) |
| **node** and **npm**, with **acorn** and **eslint** installed once | `report-module.sh` lints `-ux` code with eslint and parses `rc/vendor/` libraries with acorn; `node --test` runs the `-ux` unit tests | `build.sh` exit **10** when `rc/vendor/` holds `.js` and node or acorn cannot be found (`--no-preflight` skips it); `lint-vendor-floor.sh` exit **4** (tool unavailable, never a pass); `report-module.sh` prints a SKIP row naming the tool |
| **bats** (1.10.0 is what CI pins) | only to run the kit's own tests (`tests/*.bats`) | `scripts/ci-local.sh` fetches the pinned version when the one on `PATH` differs; nothing else in the kit needs it |
| **shellcheck** (0.10.0 is what CI pins) | only to lint the kit's own scripts | `scripts/ci-local.sh` fetches the pinned version |
| **`curl`** and **`jq`** | only for `live-write-check.sh` against a lab station | `live-write-check.sh` exit **3** (environment: `jq`, a binary, or the credential file or variable missing or unsafe) |

Not a tool, but the same kind of early stop: the module root of a build must sit under the legal build folder
(`<client-path>`, [`BUILD-LOOP.md`](BUILD-LOOP.md) §0.a), or `orient-guard.sh` exits **1**. Set
`BUILD_N4_LEGAL_ROOT_SUFFIX` to move that folder.

## Install node, acorn and eslint once

```bash
npm ci --prefix build-n4-module-kit/toolbelt/eslint --ignore-scripts
```

The kit never runs `npm` for you. The versions are pinned in `toolbelt/eslint/package.json` (acorn 8.18.0, eslint
10.11.0; Node 24.19.0 is what CI runs). To use tools installed elsewhere, set `KIT_NODE=<node binary>`,
`KIT_ACORN=<acorn package dir>` and `KIT_ESLINT=<eslint binary>`.

## Check the machine

```bash
java -version 2>&1 | head -1          # needs 1.8.x for the build (or point JAVA_HOME at a JDK 8)
go version                            # any Go launcher exits 3 without it
node --version && npm --version
build-n4-module-kit/toolbelt/preflight.sh <niagara_home> <gradle-root>   # exit 0 = all clear, 1 = a FAIL row
```

`preflight.sh` is the same check `build.sh` runs before gradle (exit 0 all PASS/WARN/SKIP, 1 any FAIL, 2 usage, 3 env).

## Scaffold target version

`scaffold-module.sh` targets Niagara **4.14** unless `--target-version` says otherwise; the plugin version follows
the target (4.13: 7.3.40, 4.14: 7.6.17, 4.15: 7.6.22). A 4.15 station needs `--target-version 4.15`. The guides use 4.15
in some examples because 4.15 is the newer release; the scaffold's default is not changed by them.

## Next

[`README.md`](README.md) "Start here" lists the order to read and run things in.
