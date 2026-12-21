### Fixed — four safety defects of `mcp-n4`

- A rejected login stops the call that meets it: once a 401 is seen, the requests not yet sent, parallel reads
  included, are refused for `--auth-cooldown` seconds, and `n4_histories_audit` fails instead of noting each refused
  read. It sent about 60 rejected logins, enough to lock the account. A 403 does not pause (#1780).
- A journal line torn by a write that was cut short no longer swallows the next record: that batch is listed and can be
  rolled back, and the torn line is listed as unreadable. The intent record is now flushed to disk (fsync) before the
  write request, which adds about 1.3 ms per write on ext4. Journals written by older versions are read as before,
  except that their torn lines are now listed (#1781).
- `n4_subscribe_point` answers for a component with no proxy ext instead of an internal error, and a session lost or a
  login rejected at a re-read fails or retries like any other read instead of ending `read_failed`. The global discover
  run no longer crashes on a registered station whose `address` the station leaves out (#1782).
- A session lost in the middle of a write reports the batch id, the ops sent and their inverse after the reconnect
  note, also when the reconnect fails. No operation is sent again (#1783).
