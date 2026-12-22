package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// written is one value a batch wrote: whole is false for invokeAction set, which writes the
// fallback's value only.
type written struct {
	value any
	whole bool
}

// writtenValues is _written_values: {(handle, slot): what the batch wrote}, from its ops.
func writtenValues(view *pyjson.Object) (map[string]written, error) {
	ops, err := items(orEmpty(get(view, "ops")))
	if err != nil {
		return nil, err
	}
	out := map[string]written{}
	for _, e := range ops {
		op, ok := e.(*pyjson.Object)
		if !ok {
			continue
		}
		if b, ok := get(op, "b").(*pyjson.Object); ok && get(op, "nm") == "s" {
			if err := remember(out, b, get(op, "h"), get(op, "n"), true); err != nil {
				return nil, err
			}
		}
		if get(op, "ssc") != "invokeAction" {
			continue
		}
		if arg, ok := get(op, "arg").(*pyjson.Object); ok && get(arg, "a") == "set" {
			if b, ok := get(arg, "b").(*pyjson.Object); ok {
				if err := remember(out, b, get(arg, "h"), "fallback", false); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

// remember is out[(h, n)] = (_bson_value(b), whole): the value first, then the key's hash.
func remember(out map[string]written, b *pyjson.Object, h, n any, whole bool) error {
	v, err := bsonValue(b)
	if err != nil {
		return err
	}
	k, err := pair(h, n)
	if err != nil {
		return err
	}
	out[k] = written{v, whole}
	return nil
}

// bsonValue is _bson_value: a BSON body's value in the form _coerce returns.
func bsonValue(b *pyjson.Object) (any, error) {
	tv, err := need(b, "t")
	if err != nil {
		return nil, err
	}
	t, ok := tv.(string)
	if !ok {
		return nil, noStartswith(tv)
	}
	if own, ok := ownValue(t, b); ok { // a text Status or a schedule day: rollback_values_own.go
		return own, nil
	}
	if strings.HasPrefix(t, "baja:Status") {
		kids, err := items(sOf(b))
		if err != nil {
			return nil, err
		}
		values := map[string]any{}
		for _, k := range kids {
			c, err := dict(k, "get")
			if err != nil {
				return nil, err
			}
			key, err := pyjson.DictKey(get(c, "n"))
			if err != nil {
				return nil, unhashable(get(c, "n"))
			}
			values[key] = get(c, "v")
		}
		raw := values["svalue"]
		var value any = box.PyEqual(raw, "true")
		if strings.HasSuffix(t, "Numeric") {
			if value, err = plan.Float(orZero(raw)); err != nil {
				return nil, err
			}
		}
		status, ok := values["sstatus"]
		if !ok {
			status = "0"
		}
		return obj("value", value, "status", status), nil
	}
	v := get(b, "v")
	switch t {
	case "baja:Double":
		return plan.Float(orZero(v))
	case "baja:Boolean":
		return box.PyEqual(v, "true"), nil
	}
	if !pyjson.Truthy(v) {
		return "", nil
	}
	return v, nil
}

func canonical(v any) string {
	b, _ := pyjson.Marshal(v, pyjson.Canonical) // decoded and computed values always encode
	return string(b)
}

// notSubscriptable is the TypeError of v["key"] on a value that is not a dict.
func notSubscriptable(v any) error {
	msg := "'" + plan.TypeName(v) + "' object is not subscriptable"
	switch v.(type) {
	case []any:
		msg = "list indices must be integers or slices, not str"
	case string:
		msg = "string indices must be integers, not 'str'"
	}
	return &plan.PyError{Type: "TypeError", Msg: msg}
}

// noStartswith is the AttributeError of v.startswith on a value that is no str.
func noStartswith(v any) error {
	return &plan.PyError{Type: "AttributeError", Msg: "'" + plan.TypeName(v) + "' object has no attribute 'startswith'"}
}
