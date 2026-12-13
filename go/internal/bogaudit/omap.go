package bogaudit

// omap is a Python dict of string keys: iteration in first-insertion order, a later set replaces the value.
type omap[V any] struct {
	keys []string
	m    map[string]V
}

func (o *omap[V]) set(k string, v V) {
	if o.m == nil {
		o.m = map[string]V{}
	}
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

func (o *omap[V]) get(k string) (V, bool) { v, ok := o.m[k]; return v, ok }
