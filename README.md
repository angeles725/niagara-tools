# niagara-tools — cross-project tooling and gotchas for Niagara N4 modules

Reusable deploy wrapper and knowledge base for Niagara N4 module development
in a WSL + Windows station environment. Not a Niagara module — pure bash and docs.

## What this is

A tooling repo that lives next to your consumer modules (e.g. `my-module`).
It provides `scripts/ng-deploy.sh`, a single launcher (over the Go command `go/cmd/ng-deploy`) that automates the
build → prechecks → verify → gate → backup → copy cycle for any Niagara N4 module jar, and a
knowledge base of cross-project gotchas discovered across multiple N4 projects.

## Quick path

1. Clone this repo alongside your consumer module:
   ```bash
   git clone <repo-url> /home/you/modulos_niagara_n4/niagara-tools
   ```

2. Copy the config template into your consumer module root and fill in values:
   ```bash
   cp /path/to/niagara-tools/.env.local.example /path/to/my-module/.env.local
   # edit .env.local — uncomment and adjust all variables
   ```

3. Run a full deploy from your consumer module root:
   ```bash
   cd /path/to/my-module
   /path/to/niagara-tools/scripts/ng-deploy.sh --mode A
   ```

## Repo layout

```
niagara-tools/
├── scripts/ng-deploy.sh        # Deploy wrapper (build → prechecks → verify → gate → backup → copy)
├── .env.local.example          # Config schema with example reference values
├── tests/
│   ├── ng-deploy.bats          # bats-core unit tests for ng-deploy.sh
│   └── smoke-checklist.md      # Manual integration checklist (modes A, B, C)
└── docs/
    ├── GOTCHAS.md              # Cross-project anti-patterns index + KB topic links
    └── knowledge-base/
        ├── bql-gotchas.md      # BQL N4.14 confirmed bugs + persistent-ack pattern
        ├── wsl-build-gotchas.md # WSL build overrides, gradlew path, slotomatic myth
        ├── hot-reload-rules.md # Java needs station restart; JS/CSS = browser reload
        └── slotomatic.md       # When to run slotomatic, slot removal pattern, AUTO rules
```

## Git hooks (opt-in, per clone)

`scripts/install-hooks.sh` points a clone at the kit's `.githooks` (`core.hooksPath`) and sets the kit's git merge
driver (`merge.registry-json.*`). Git runs nothing at clone time, so a fresh clone is told, not configured:

```sh
scripts/install-hooks.sh             # opt in (refuses a custom core.hooksPath; --force overrides)
scripts/install-hooks.sh --check     # read-only: exit 1, one line per missing item, naming the fix
scripts/install-hooks.sh --ensure    # write only what is missing; a clone that did not opt in is left alone
scripts/install-hooks.sh --uninstall # opt out
```

Every mode acts on the clone the script lives in, whatever the working directory: run from another repository
(`bash <kit>/scripts/install-hooks.sh --check` in a session hook) it never reads or writes that repository's config.

Once hooks are active, a pull keeps the clone current: `.githooks/post-merge` runs `--ensure` (a driver the kit
added later appears without a rerun; silent when nothing is missing, one `WARN` line on failure, never blocks) and
reinstalls an installed skill whose copy is an unmodified earlier version (a copy with a local edit only warns, with
the `--force` fix). `scripts/ci-local.sh --changed` prints a `WARN` when `--check` fails (skipped when `CI` is set).

## Smoke checklist

Before and after each real station deploy, run through:
[tests/smoke-checklist.md](tests/smoke-checklist.md)

## Versioning

See [CHANGELOG.md](CHANGELOG.md) for release history. Current version in [VERSION](VERSION).
Versioning policy and bump rules in [CONTRIBUTING.md §4](CONTRIBUTING.md).

## Next steps

- **Agents**: read [CLAUDE.md](CLAUDE.md) — decision rules, engram conventions,
  cross-project search hints, and invariants for automated sessions.
- **Gotchas and knowledge base**: read [docs/GOTCHAS.md](docs/GOTCHAS.md) —
  cross-project anti-patterns table and KB topic index.
