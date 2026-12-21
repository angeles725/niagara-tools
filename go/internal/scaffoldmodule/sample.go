package scaffoldmodule

// withSample applies --with-sample: the type's sample overlay replaces its default one. A type without a sample, or
// a sample it does not have, is refused.
func withSample(typ moduleType, o options) (moduleType, *failure) {
	switch {
	case !o.sampleGiven:
		return typ, nil
	case typ.sample == "":
		return typ, failf(ExitUsage, sampleNeedsType, typ.name)
	case o.sample != typ.sample:
		return typ, failf(ExitUsage, unknownSample, o.sample, typ.name, typ.sample)
	}
	typ.overlay = typ.sampleOverlay
	return typ, nil
}
