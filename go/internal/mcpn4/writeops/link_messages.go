package writeops

// The dry-run refusals of n4_create_link that come before a token (bench retro 2026-11-15
// delta 4).
const (
	// msgSlotMissing is a link end whose slot neither the component nor its type contract has:
	// the end ("source" or "target"), the slot, the component's ORD and its type.
	msgSlotMissing = "%s slot %s does not exist on %s (type %s): neither the component nor its type " +
		"declares it; check the slot name"
	// msgIdenticalLink is a link already on the target with the same source and slots: the
	// target ORD, the link's name, the source slot and the target slot.
	msgIdenticalLink = "an identical link already exists on %s: %s links the same source slot %s to " +
		"target slot %s; nothing to create"
	// msgLinkCommands is a link from an {ok} source into a writable's control input: the target
	// slot's ORD, the source's value as the station encodes it and its status.
	msgLinkCommands = "this link will command %s to %s %s as soon as it is made"

	// The hints of a link refused as "already linked" (issue #1345); each starts with the target
	// slot, its ORD and its flags.
	// msgFanInMissing: the slot has no Fan In flag.
	msgFanInMissing = "%s, with no Fan In flag (f). To take a second link on this slot set the Fan In flag " +
		"(`f`) with `n4_set_flags`; with it the slot holds the value of the last source that changed, and " +
		"removing one link resets it"
	// msgFanInHasIt: the slot has the flag, so the refusal has another cause; the station's text.
	msgFanInHasIt = "%s and already has the Fan In flag (f), so the refusal has another cause; the station's " +
		"text, unchanged: %q"
	// msgFanInWritable: a writable's inN; whether f lifts the refusal there was not tried.
	msgFanInWritable = "%s. This is the input of a writable: whether the Fan In flag (f) lifts this refusal " +
		"was not tried on a writable's inN, so none is suggested; the station's text, unchanged: %q"
)
