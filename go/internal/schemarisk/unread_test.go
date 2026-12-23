package schemarisk

import "testing"

// one is the module of type Pan whose source is src.
func one(t *testing.T, src string) string {
	t.Helper()
	return module(t, "Pan=p.BPan", tree{"p/BPan.java": src})
}

func members(body string) string {
	return sys + "public class BPan extends BComponent {\n" + body + "}\n"
}

func TestUnreadAnnotationValues(t *testing.T) {
	t.Parallel()
	row := "OUTAGE  UNKNOWN  <unparsed>@"
	for name, args := range map[string]string{
		"concatenated name": `name = "set" + "point", type = "double"`,
		"concatenated type": `name = "sp", type = "baja:" + "Double"`,
		"constant type":     `name = "sp", type = K.T`,
		"parentheses":       `name = ("sp"), type = "double"`,
		"empty type":        `name = "sp", type = ""`,
		"no type":           `name = "sp"`,
	} {
		m := one(t, class("@NiagaraProperty("+args+")\n", "BPan", "BComponent"))
		check(t, name, m, m, ExitOutage, row, row)
	}
}

func TestFieldOnlySlots(t *testing.T) {
	t.Parallel()
	none := one(t, members(""))
	gone := "LOSSY  remove_slot_unknown  Pan.sp: "
	for name, body := range map[string]string{
		"qualified factory": "public static final Property sp = BComponent.newProperty(0, 1.0, null);\n",
		"cast factory":      "public static final Property sp = (Property) newProperty(0, 1.0, null);\n",
		"static block":      "public static final Property sp;\nstatic { sp = newProperty(0, 1.0, null); }\n",
		"another helper":    "public static final Property sp = slot(1.0);\n",
	} {
		check(t, name, one(t, members(body)), none, ExitLossy, gone)
	}
}

func TestActionIsNotTopic(t *testing.T) {
	t.Parallel()
	action := one(t, class("@NiagaraAction(name = \"go\")\n", "BPan", "BComponent"))
	topic := one(t, class("@NiagaraTopic(name = \"go\")\n", "BPan", "BComponent"))
	check(t, "action to topic", action, topic, ExitOutage, "OUTAGE  UNKNOWN  Pan.go: ")
	check(t, "topic removed", topic, one(t, members("")), ExitLossy, "LOSSY  remove_action_or_topic  Pan.go: ")
	field := one(t, members("public static final Topic go = newTopic(0, null);\n"))
	check(t, "action to topic field", action, field, ExitOutage, "OUTAGE  UNKNOWN  Pan.go: ")
}

func TestOutsideSuperclass(t *testing.T) {
	t.Parallel()
	src := func(imports, super string) string {
		return one(t, "package p;\n"+imports+"public class BPan extends "+super+" {}\n")
	}
	const wild = "import javax.baja.sys.*;\n"
	row := "LOSSY  change_superclass  Pan "
	base := src(wild, "BComponent")
	check(t, "changed", src(wild, "BNumericWritable"), base, ExitLossy, row+"BNumericWritable->BComponent: ")
	check(t, "dropped", base, one(t, "package p;\npublic class BPan {}\n"), ExitLossy, row+"BComponent->none: ")
	check(t, "another import", src("import a.BX;\n", "BX"), src("import b.BX;\n", "BX"), ExitLossy, row+"a.BX->b.BX: ")
	check(t, "unimported package", src("", "q.BX"), src("", "BX"), ExitLossy, row+"q.BX->BX: ")
	check(t, "gained where there was none", one(t, "package p;\npublic class BPan {}\n"), base, ExitSafe)
	check(t, "qualified over wildcard", base, src(wild, "javax.baja.sys.BComponent"), ExitSafe)
	check(t, "qualified from wildcard", src("", "javax.baja.sys.BComponent"), base, ExitSafe)
	check(t, "explicit over wildcard", base, src("import javax.baja.sys.BComponent;\n", "BComponent"), ExitSafe)
	check(t, "own package", src("", "BOther"), src("", "p.BOther"), ExitSafe)
	check(t, "nested name", src("import a.Outer;\n", "Outer.In"), src("", "a.Outer.In"), ExitSafe)
	check(t, "under a base with the same end", base, pan(t, "", "BBase", "BBase", ""), ExitSafe)
}

func TestNoRegisteredTypes(t *testing.T) {
	t.Parallel()
	d := prop("sp", "double")
	side := func(super string) string {
		return module(t, "", tree{"p/BBase.java": class(d, "BBase", "BComponent"), "p/BPan.java": class("", "BPan", super)})
	}
	check(t, "stops extending", side("BBase"), side("BComponent"), ExitLossy, "LOSSY  remove_slot_simple  BPan.sp: ")
}

func TestOutsideOverride(t *testing.T) {
	t.Parallel()
	over := func(typ string) string {
		return `@NiagaraProperty(name = "sp", type = "` + typ + "\", override = true)\n"
	}
	was := pan(t, over("BFacets"), "BNumericPoint", "", "")
	none := pan(t, "", "BNumericPoint", "", "")
	check(t, "override removed", was, none, ExitSafe)
	check(t, "override retyped", was, pan(t, over("BDouble"), "BNumericPoint", "", ""), ExitOutage, "OUTAGE  retype_simple  Pan.sp: ")
	// the base of the slot is in the snapshot: removing both declarations loses it
	inside := pan(t, over("double"), "BBase", "BBase", prop("sp", "double"))
	check(t, "inside base removed", inside, pan(t, "", "BBase", "BBase", ""), ExitLossy, "LOSSY  remove_slot_simple  Pan.sp: ")
	// two overrides of a slot from outside
	twice := pan(t, over("double"), "BBase", "BBase", over("double"))
	check(t, "override of an override", twice, pan(t, "", "BBase", "BBase", ""), ExitSafe)
}

func TestBajaSpellings(t *testing.T) {
	t.Parallel()
	with := func(typ string) string { return pan(t, prop("sp", typ), "BComponent", "", "") }
	for a, b := range map[string]string{
		"String": "BString", "BString": "baja:String", "baja:String": "String", "boolean": "BBoolean",
		"int": "baja:Integer", "long": "BLong", "float": "baja:Float", "double": "BDouble", "baja:Facets": "BFacets",
	} {
		check(t, a+" to "+b, with(a), with(b), ExitSafe)
	}
	check(t, "String to int", with("String"), with("int"), ExitOutage, "OUTAGE  retype_simple  Pan.sp: ")
}
