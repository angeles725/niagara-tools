package schemarisk

import (
	"strings"
	"testing"
)

// mode is the module of the enum type Mode (class p.BMode) with the given @Range list.
func mode(t *testing.T, ranges string) string {
	t.Helper()
	return module(t, "Mode=p.BMode", tree{"p/BMode.java": class("@NiagaraType\n@NiagaraEnum(range = {"+
		ranges+"}, defaultValue = \"a\")\n", "BMode", "BFrozenEnum")})
}

func TestEnumOptions(t *testing.T) {
	t.Parallel()
	gone, added := "OUTAGE  remove_or_rename_enum_tag  Mode.b: ", "SAFE  add_enum_tag  Mode.c: "
	renumbered := "SAFE  renumber_enum_ordinals  Mode."
	two := mode(t, `@Range("a"), @Range("b")`)
	check(t, "removed", two, mode(t, `@Range("a")`), ExitOutage, gone)
	check(t, "renamed", two, mode(t, `@Range("a"), @Range("c")`), ExitOutage, gone, added)
	check(t, "added", two, mode(t, `@Range("a"), @Range("b"), @Range("c")`), ExitSafe, added)
	check(t, "reordered", two, mode(t, `@Range("b"), @Range("a")`), ExitSafe, renumbered+"a: ", renumbered+"b: ")
	check(t, "explicit ordinal", two, mode(t, `@Range("a"), @Range(value = "b", ordinal = 7)`), ExitSafe, renumbered+"b: ")
	check(t, "same ordinals written", two, mode(t, `@Range(value = "a", ordinal = 0), @Range(ordinal = 1, value = "b")`), ExitSafe)
	check(t, "self", two, two, ExitSafe)
	unregistered := func(ranges string) string {
		return module(t, "", tree{"p/BMode.java": class("@NiagaraEnum(range = {"+ranges+"})\n", "BMode", "BFrozenEnum")})
	}
	check(t, "no registered types", unregistered(`@Range("a"), @Range("b")`), unregistered(`@Range("a")`), ExitOutage,
		"OUTAGE  remove_or_rename_enum_tag  BMode.b: ")
}

func TestUnreadEnumRange(t *testing.T) {
	t.Parallel()
	row := "OUTAGE  UNKNOWN  <unparsed>@"
	for name, ranges := range map[string]string{"constant tag": `@Range(TAG)`, "concatenated": `@Range("a" + "b")`, "no range": ``} {
		m := mode(t, ranges)
		check(t, name, m, m, ExitOutage, row, row)
	}
	written := module(t, "Mode=p.BMode", tree{"p/BMode.java": class("", "BMode", "BFrozenEnum")})
	lost := "OUTAGE  UNKNOWN  Mode <enum range>: "
	check(t, "annotation gone", mode(t, `@Range("a")`), written, ExitOutage, lost)
	check(t, "annotation new", written, mode(t, `@Range("a")`), ExitOutage, lost)
}

// flagged is a module of one double property sp with the given annotation arguments after its type.
func flagged(t *testing.T, args string) string {
	t.Helper()
	return one(t, class(`@NiagaraProperty(name = "sp", type = "double"`+args+")\n", "BPan", "BComponent"))
}

func TestTransientAdded(t *testing.T) {
	t.Parallel()
	lost := "LOSSY  add_transient  Pan.sp: "
	saved := flagged(t, "")
	for _, flags := range []string{"Flags.TRANSIENT", "Flags.SUMMARY | Flags.TRANSIENT", "TRANSIENT",
		"javax.baja.sys.Flags.TRANSIENT"} {
		check(t, flags, saved, flagged(t, ", flags = "+flags), ExitLossy, lost)
		check(t, "kept "+flags, flagged(t, ", flags = "+flags), flagged(t, ", flags = "+flags), ExitSafe)
		check(t, "dropped "+flags, flagged(t, ", flags = "+flags), saved, ExitSafe)
	}
	check(t, "other flags", saved, flagged(t, ", flags = Flags.SUMMARY | Flags.OPERATOR"), ExitSafe)
	check(t, "zero", saved, flagged(t, ", flags = 0"), ExitSafe)
	unknown := "OUTAGE  UNKNOWN  Pan.sp: "
	for _, flags := range []string{"K.FLAGS", "MY_FLAGS", "2"} {
		check(t, flags, saved, flagged(t, ", flags = "+flags), ExitOutage, unknown)
		check(t, "same "+flags, flagged(t, ", flags = "+flags), flagged(t, ", flags = "+flags), ExitSafe)
	}
	added := one(t, members(""))
	check(t, "new slot", added, flagged(t, ", flags = Flags.TRANSIENT"), ExitSafe, "SAFE  add_slot  Pan.sp: ")
	check(t, "override of an outside base", added, flagged(t, ", override = true, flags = Flags.TRANSIENT"),
		ExitLossy, "SAFE  add_slot  Pan.sp: ", lost)
}

func TestTransientWithOtherChanges(t *testing.T) {
	t.Parallel()
	sp, on := prop("sp", "double"), strings.TrimSuffix(prop("sp", "double"), ")\n")+", flags = Flags.TRANSIENT)\n"
	lost := "LOSSY  add_transient  Pan.sp: "
	check(t, "override in a subclass", pan(t, "", "BBase", "BBase", sp),
		pan(t, strings.Replace(on, "name =", "override = true, name =", 1), "BBase", "BBase", sp), ExitLossy, lost)
	check(t, "with a reorder", pan(t, sp+prop("b", "int"), "BComponent", "", ""), pan(t, prop("b", "int")+on, "BComponent", "", ""),
		ExitLossy, "SAFE  reorder_slot  Pan.sp: ", "SAFE  reorder_slot  Pan.b: ", lost)
	field := func(flags string) string {
		return one(t, members("public static final Property sp = newProperty("+flags+", 1.0, null);\n"))
	}
	check(t, "field only", field("0"), field("Flags.TRANSIENT"), ExitLossy, lost)
	helper := one(t, members("public static final Property sp = slot(1.0);\n"))
	check(t, "field only, unread", field("0"), helper, ExitOutage, "OUTAGE  UNKNOWN  Pan.sp: ")
	check(t, "field only, unread and same", helper, helper, ExitSafe)
	action := func(flags string) string {
		return one(t, class(`@NiagaraAction(name = "go"`+flags+")\n", "BPan", "BComponent"))
	}
	check(t, "an action holds no value", action(""), action(", flags = Flags.TRANSIENT"), ExitSafe)
}
