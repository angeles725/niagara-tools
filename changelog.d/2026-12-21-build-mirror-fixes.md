### Fixed — `build.sh` mirror builds
- Two builds on one mirror no longer overlap: a build owns the mirror's `modules/` from before the drift snapshot until
  it ends. A second build, or a `--restore-mirror`, is refused at once with exit 10 naming the owner's pid, module and
  start time. The lock is `<mirror>/.mirror-build.lock`; a killed run never leaves it held. It used to let the second
  build snapshot the first one's unverified jar and later restore it.
- A restore, after a failed build or by `--restore-mirror`, never writes through a mirror symlink into the real install.
  It puts the same symlink back, or renames a whole temporary file over the entry, and does nothing when the entry did
  not change. It used to write in place, and a write that failed midway truncated the installed jar. When the build
  itself changed the linked jar, the restore now says it failed instead of rewriting the install.
