package livewrite

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

// kv is one member of an ordered JSON object: the calls files keep the order the shell script's jq program wrote.
type kv struct {
	k string
	v any
}

// obj is a JSON object that marshals its members in order.
type obj []kv

func (o obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := marshal(m.k)
		v, err := marshal(m.v)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// marshal is compact JSON without HTML escaping (jq -c does not escape <, > or &).
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// line is the one-line JSON of v.
func line(v any) string {
	b, _ := marshal(v)
	return string(b)
}

// show is how jq writes a value inside a string ("\(v)"): a string as it is, anything else as compact JSON.
func show(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return line(v)
}

// decode reads one JSON value, numbers kept as written; trailing text is an error.
func decode(data []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err == nil {
		return nil, errors.New("more than one JSON value")
	}
	return v, nil
}

// get is the member k of v when v is an object, else nil (jq's `.k` on null).
func get(v any, k string) any {
	m, _ := v.(map[string]any)
	return m[k]
}

func has(v any, k string) bool {
	m, ok := v.(map[string]any)
	_, present := m[k]
	return ok && present
}

// orDefault is jq's `v // d`: d for null and false.
func orDefault(v, d any) any {
	if v == nil || v == false {
		return d
	}
	return v
}

// list is the elements of v when it is an array, else nil (`.[]?`).
func list(v any) []any {
	a, _ := v.([]any)
	return a
}

// num is v as a float when it is a JSON number.
func num(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	return f, err == nil
}

// typeName is jq's `type`.
func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case json.Number:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	}
	return "object"
}

// isStatus is an integer HTTP status, 100 to 599.
func isStatus(v any) bool {
	f, ok := num(v)
	return ok && f == math.Floor(f) && f >= 100 && f <= 599
}

func join(vs []any, sep string) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = show(v)
	}
	return strings.Join(parts, sep)
}

// intNum is n as a JSON number.
func intNum(n int) any { return json.Number(strconv.Itoa(n)) }

// hasStatus is true when the status n is one of want (numbers compare by value).
func hasStatus(want []any, n int) bool {
	for _, w := range want {
		if f, ok := num(w); ok && f == float64(n) {
			return true
		}
	}
	return false
}
