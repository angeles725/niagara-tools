### Changed — `skill/SKILL.md`: a design-checklist item for a write to a writable (#1270)

- New "Design checklist item — a write to a writable" in `build-n4-module-kit/skill/SKILL.md`: the design names the input level (`in8`, `in16`, an emergency override) and why, releases by setting that input to null and never by writing a neutral value, does not repeat an unchanged write on a timer (a field-bus driver relies on Write On Start, Write On Up and Write On Enabled), and sends a non-null `fallback` with a linked `in16` on a prioritized BACnet point to a lab check. Evidence: corpus B1467 §1467.4, §1467.5.
- `types/logic-authoring.md`: the paragraph added earlier for this issue named the kit lines it extends by old numbers; they now point at the current lines (`:1061-1065`, `:1095`, `types/driver-authoring.md:1013-1017`, `:395-397`) and at the new checklist item.
- Not added: the advisory `lint-timers` row (the issue marks it as a follow-up outside the issue).
