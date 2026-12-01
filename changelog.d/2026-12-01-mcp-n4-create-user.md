### Added — mcp-n4: n4_create_user creates a station user with roles and a password from an operator-approved source (issue #1350)

- New write tool `n4_create_user`: adds a `baja:User` under `Services/UserService` disabled with a flat body, sets
  `authenticator/password` to a `baja:Password`, then enables it, through the usual dry run, confirmation token, journal,
  read-back and rollback. The password is never an argument: it is read from an environment variable whose name starts with
  a `--password-env-prefix`, or from a file name inside `--secret-dir` (both new server flags). It is in no plan, journal
  record, audit line, reply, error or retro draft (the plan carries a placeholder, the plan hash an HMAC of it, and station
  text that echoes it is scrubbed in every spelling). The dry run refuses an `http://` station, a name or role or scheme
  that does not pass, a password that fails the scheme's strength rule, a role the session user does not hold (unless it is a
  superuser), a bad password source, and a `--write-scope` without an entry exactly `station:|slot:/Services/UserService`.
  A failure after the add leaves the user disabled and says so. `login_check=true` makes one login of the new user, never
  retried. The rollback removes the user and refuses a user changed since, a user a later batch used, and the last superuser.
  `n4_set_slot` still has no `baja:Password` value type.

### Fixed — mcp-n4: n4_create_user review findings (issue #1350)

- A station that renames the new user (its name was taken since the dry run) no longer gets the password and the enable
  addressed to the other user: the batch stops after op 1, in-doubt, naming the user to remove. A station refusal of the
  password in an "insecure environment" is named (and the dry run shows `require_https_for_passwords`, or `unknown`).
- The password strength count follows `BPasswordStrength` (a letter that is not upper case is lower case); a secret file
  loses exactly one trailing `\r\n` or `\n`; a blank password, one with whitespace at either end or with a control
  character is refused with a fixed text; the secret directory and file are re-checked at every read (hard links, a
  directory turned symbolic link, a file that is not regular).
- The journal of an in-doubt batch no longer keeps a password a station echoed; a password joins the scrub filter only
  when its batch executes.
- New flag `--allow-insecure-tls-passwords`: `n4_create_user` refuses a station on `--insecure-tls` without it.

