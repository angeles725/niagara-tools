### Added — Preview a module's Niagara or plugin version (#1568)

- Run `toolbelt/kit-state.sh set-field ./Demo niagara_target 4.15` or `toolbelt/kit-state.sh set-field ./Demo plugin_version 7.6.22` to compare one field with its proposed value. Use two to four dotted numbers or `unknown`. An omitted field appears as `(absent)`.
- The module root must contain a hand-kept `BUILD-STATE.md` with one valid module envelope. The preview rejects generated kit state, never prints other fields and never writes files. See `kit-state.sh set-field --help`.
