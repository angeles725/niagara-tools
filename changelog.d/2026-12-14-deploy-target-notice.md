### Fixed — the target-version precheck says when it does not compare (#1566 C6)

- A station directory that is `<NIAGARA_HOME>/modules` used to skip the check in silence; one NOTICE now says the
  version of the target is not compared with the jars it was built against.
- The other "cannot check" cases already said so: no `baja.jar` is a NOTICE, an unreadable version is exit 55.
- `usage.txt` states that only major and minor are compared.
