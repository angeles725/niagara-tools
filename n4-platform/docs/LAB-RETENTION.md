# Preview NEXT lab retention before requesting removal

## Results-only proposal for completed runs

Run `/usr/bin/python3 -I -B n4-platform/lab_results.py` from NEXT. This command has **no removal mode**.
Keep the JSON private. `types` and `runs` report allocated bytes and decimal GB. Each row includes `files`,
`categories`, the completion marker and flags for citations, age and the latest two. `inventory_id` identifies
this proposal, not an executable plan. Never pass it to the removal tool. The earlier approval is spent.

- Exclude `pair.*` before opening a run. Do not inspect live workspaces, shared caches or arbitrary directories.
- Require a recognized layout and terminal record. Completed failures may have reproducible outputs too.
  Missing or ambiguous completion is not a reason to infer completion from age. See `skipped` for exclusions.
- Consider only Git-matching source copies in `src` or `tree`, recognized built commands and content-addressed
  Go objects or action indexes in the declared cache locations. Do not assume a whole directory is reproducible.
- Preserve results including `record.json`, JSONL and text streams, logs, manifests, unknown or modified files,
  links and unverified data. A cited run can have reproducible build outputs alongside irreplaceable evidence.
- Report recent and latest-two candidates separately before asking about any change in protection. This preview
  does not change the ordinary seven-day policy. Nothing is authorized until the owner confirms this specific list.

## Ordinary seven-day inventory

From the NEXT root on Linux, **preview only**. Nothing schedules cleanup. Do not use removal to work around
[ambiguous citations (#1753)](https://github.com/angeles725/niagara-tools/issues/1753).

```bash
/usr/bin/python3 -I -B n4-platform/lab_retention.py --all
```

For the first cleanup only, `--all --first-cleanup-preview` models **24 hours** instead of seven days.
This simulation still protects citations, the latest two per type and unsafe runs. It rejects `--apply`.
The age is bound into the ID, so a simulated plan cannot be used with the ordinary seven-day command.
Show the exact files and GB by type and wait for the owner's separate confirmation. No cron or default changes.

Read the JSON before making a decision:

| Field | Meaning |
|---|---|
| `age_days` | 7 normally, 1 only for the exceptional read-only preview. |
| `runs` | Every top-level entry, its repository-relative `path`, inferred `type` and retention `reason`. |
| `files` | Exact repository-relative paths proposed for unlinking and `allocated_bytes` per file. |
| `allocated_bytes` | Sum of those files' allocated blocks × 512. Divide by 1,000,000,000 for decimal GB. |
| `deferred_allocated_bytes` | Verified cache bytes in otherwise eligible recent runs. **Not in the plan.** |
| `plan_id` | Fingerprint of this report and candidate trees, including file identities, changes and hashes. |

These are estimates, not guaranteed free space or Windows disk recovery. Never add deferred bytes to the proposal.
A `recent` row shows its own deferred estimate. A `partial-evidence-retained` run keeps every unlisted file.

**Stop here for historical runs.** First preserve cited logs and small results. Review the paths and GB estimate
with the owner and wait for separate, explicit confirmation. A plan ID is not permission. Do not proceed if the
lab is in use, evidence is uncertain or a writer or mount could change the tree. Never automate approval.

## What stays

- `latest-two`: retain the two newest directories per type by mtime, including ties. Also protect the newest two
  by `record.json` mtime when available. Types use the prefix before the final `-` or `.` and run ID. Unrecognized
  names do not compete for recognized slots. This protection also applies to named runs.
- `cited`: retain the entire run for a cited ID, even a bare short ID. Also keep cited source and Go archive names.
  Check tracked Markdown, MDX, reStructuredText, AsciiDoc and text in HEAD, the index and the checkout, plus
  visible untracked documents in `docs/`, `n4-platform/docs/`, `odd/tasks/` and root or `n4-platform/` Markdown.
  Check external notes separately.
- `unverified-layout` or `not-directory`: no removal. Pair workspaces, shared caches, `exports-v1` and custom
  layouts are inventoried by top-level metadata only. Never point this tool at private material.
- `unsafe-or-unverified`: skip failed or contradictory records, unverifiable history, indexed or nonignored runs,
  configured cache/home/temp destinations, protected or activity markers, nested Git roots, links, special files
  and different devices. Metadata cannot identify every active process.
- `recent`: in all-run mode the entire run must be at least seven days old. A fresh preview is required after aging.
- `no-reproducible-files`: nothing eligible. Always keep records, streams, logs, review files, modified or unknown
  sources, executables, fixtures, backups and directories.

## What can qualify

Only regular, single-link files in ignored runs. Go archives are considered only with `--all`. A v1 action must
reference the package output with matching size, archive header and SHA-256 filename. Go can rebuild the archive
on a cache miss. No recursive cache purge, arbitrary subdirectory search or directory removal is performed.

| Recognized run | Private Go cache paths |
|---|---|
| `dispatch`, `workloads` | `{baseline,candidate}/cache/go-build` |
| `java-fixture-timing` | `{baseline,candidate}/gocache` |
| Recordless timing tests | Both sides as above, plus both under `single/` when present |
| `java-fixture`, `java-fixture-locality`, `verify`, `next-ci`, `real-java-run` | `gocache` |
| `java-fixture-env`, `java-fixture-{timing,locality}-env`, `real-java-env` | `gocache` or `cache/go-build` |

Standalone and environment names require a six- or eight-character runner suffix. These layouts and paired timing
**tests** may lack a record. Only verified cache outputs qualify then, never source copies. If present, a record
must say `PASS`; failed, malformed or contradictory records cannot fall back to recordless handling.

Dispatch, workloads and recorded timing replays require the runner's eight-character suffix and a `PASS` record.
Both commits must be ancestors of HEAD and both fresh `git archive` SHA-256 values must match. With per-side
`exported_paths`, verify the shared layout against Git but consider only run-private build objects. Older replays
can also qualify byte-identical `.go` and `.java` copies below either side's `src/go/cmd`, `src/go/internal` or
`src/build-n4-module-kit/toolbelt/java`, excluding `testdata`. Reconstruct from the recorded commits elsewhere.

## Apply contract and disposable checks

In an authorized, idle synthetic repository only, supply `--all --apply --plan <plan_id>` to the same command.
The tool recomputes the plan **before the first unlink**. A missing or stale ID blocks removal, including newly
eligible paths. Each unlink reopens directories without following links and rechecks file identity and content.
A late I/O failure may leave partial cleanup. Preview again; never retry blindly. Use a trusted local filesystem.

Legacy `lab_retention.py RUN_NAME` previews one older named replay as `preview: N files, B bytes` (logical bytes).
Its separate `--apply` removes matching old sources only, without a plan ID. It checks record and source ages,
not whole-tree inactivity. Never use this exception for historical cleanup.

Exit 0 includes an empty plan; 2 indicates a usage error, including options that do not go together; 3 means blocked. Unsafe runs are retained in
an otherwise valid inventory. From NEXT, use existing private scratch; only fresh synthetic repos receive `--apply`:

```bash
TMPDIR="$PWD/n4-platform/.lab/tmp" /usr/bin/python3 -I -B n4-platform/test_lab_retention.py
```
