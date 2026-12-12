### Fixed — plat-read, station-pull: the platform password is no longer on plat's command line (#1181)

- `toolbelt/plat-read.sh` and `toolbelt/station-pull.sh` used to pass `-pwd:<password>` in plat's argv, so any
  local user could read it from `ps` or `/proc/<pid>/cmdline` while plat ran (about a minute for a station copy).
  They now run `plat script` (argv is only `script`) and send the command, credential included, on its standard
  input, followed by `quit`. `BPlatformCommandScript` (decompiled from 4.15.6.20 `platform-rt.jar`) reads
  `System.in` when `-f` is not given, rebuilds each line as a command string and parses it inside the JVM; `-echo`
  stays off so the line is never echoed. No temp file, so nothing to clean up.
- `plat script` splits a line on spaces and has no quoting, so a password, `--dest` or other argument with a space
  is now refused with a message (the password is never printed) instead of reaching plat cut in two. The
  script's banner and `> ` prompts are dropped from the output.
- A printed Java exception still exits 1: under `plat script` the trace follows the prompt, begins with a space
  and ends with `Caused by: <class>` lines (live, 4.15.6.20), so the detector now allows indentation and that
  prefix; plat itself exits 0 there.
- `--dry-run` prints `plat script  # stdin: <command>` with the password masked. Otherwise plat-read's exit code
  is the `plat script` process's, which does not carry the verb's own status.
- Tests (`go/internal/platread`, `go/internal/stationpull`): a fake plat records its argv and its stdin; the argv
  must be exactly `script`, without the password, and the stdin must hold the command.
