### Fixed — schema-risk is no longer SAFE when an enum loses an option or a slot becomes TRANSIENT

- `schema-risk.sh` reads each `@NiagaraEnum` range: a removed or renamed tag is `remove_or_rename_enum_tag` (OUTAGE), since a `.bog` saves a frozen enum by tag; a new tag or ordinal is a SAFE row. A range that cannot be read is UNKNOWN (#1819).
- A saved property that gains `Flags.TRANSIENT` is `add_transient` (LOSSY); new flags that are not `Flags` constants are UNKNOWN (#1819).
