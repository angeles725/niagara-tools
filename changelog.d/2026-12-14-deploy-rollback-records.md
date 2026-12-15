### Changed — ng-deploy tells what the rollback records held, and the rollback docs are complete (#1566 C5)

- After `backup ok`, a deploy prints `backup record: ...` for the `.last-deploy-sha` commit and the `--target` line of
  `.deploy-targets` it is about to replace, so a rollback of the jars can put both back (a run with `--no-deploy`, or
  with nothing to say, prints none).
- `usage.txt` § Backups: the restore steps for both records, and the policy once the station has loaded the jar
  (no restore; roll forward with a higher vendorVersion).
- There is no `--restore`: the archive holds jars only, so a helper would need a new record format; the steps are exact.
