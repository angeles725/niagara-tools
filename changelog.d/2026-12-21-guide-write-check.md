### Fixed — `build-n4-module`: the dashboard guide taught the global write bit (#1810)

- `types/dashboard.md` asks for the caller's permission on the component being written, as `types/servlet-write.md` and
  `lint-servlet-write-guards` do. The user's global bit alone is no longer given as the check.
- `module-context.sh` names a `module-include.xml` that it cannot read, where it went on as if there were none.
