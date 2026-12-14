### Fixed — install-hooks: every mode acts on the clone the script lives in, not on the current directory (#1538)

- `scripts/install-hooks.sh --check`, `--ensure`, `--force` and the default install ran in the caller's repository.
  Started from another repository, `--check` reported that repository's `core.hooksPath` and its missing merge
  driver, and the fix line it printed would have pointed that repository's hooks at a `.githooks` it does not have.
- The script now changes to the root of its own clone before it runs, so another repository's config is neither read
  nor written. A script copy that is not inside a git clone exits 2 with `install-hooks: <dir> is not inside a git
  clone`.
- Tests that ran the installer from a fixture repository now run the fixture's own copy of `scripts/`
  (`tests/install-hooks.bats`, `tests/install-hooks-ensure.bats`, `tests/registry-merge.bats`); `IF1`-`IF4` run it
  from a foreign repository and assert that repository's config is unchanged.
