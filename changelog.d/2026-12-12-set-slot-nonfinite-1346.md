### Changed — mcp-n4 `n4_set_slot`: NaN and the infinities are refused for `baja:Double` and `baja:StatusNumeric`, now documented and pinned (#1346)

- README and the tool description say that the two value types take a finite number only: NaN and the infinities are refused at the dry run, before any token, with `value must be a finite number for <type>`. JSON has no literal for them, so only a string (refused) or a number past the float range can be sent; the read-back compares numbers.
- A test pins today's refusal for the strings `NaN`, `Infinity`, `-Infinity`, for `1e999` and for an integer past the float range, and that a finite number is unchanged. No behaviour change.
- Not observed: whether the station accepts NaN or an infinity in a BOX set, and how it encodes them. The step that would accept the three strings is not started; it waits for one live check on a lab station (the station is down: Refs #1346).
