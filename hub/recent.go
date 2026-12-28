package hub

import "slices"

// recent keeps the values put last by key, dropping the oldest past max.
type recent[V any] struct {
	max   int
	vals  map[string]V
	order []string
}

func newRecent[V any](max int) recent[V] { return recent[V]{max: max, vals: map[string]V{}} }

func (r *recent[V]) get(k string) (V, bool) { v, ok := r.vals[k]; return v, ok }

func (r *recent[V]) has(k string) bool { _, ok := r.vals[k]; return ok }

func (r *recent[V]) put(k string, v V) {
	r.vals[k] = v
	r.order = append(slices.DeleteFunc(r.order, func(o string) bool { return o == k }), k)
	for len(r.order) > r.max {
		delete(r.vals, r.order[0])
		r.order = r.order[1:]
	}
}
