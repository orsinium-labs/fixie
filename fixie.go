package fixie

import (
	"context"
	"testing"
)

// Registry of fixtures.
//
// Use [NewRegistry] to construct.
type Registry struct {
	funcs map[any]any
}

func NewRegistry() Registry {
	return Registry{
		funcs: map[any]any{},
	}
}

// Add a new fixture into the registry.
func Register[V any](r Registry, f func(c C) V) {
	key := ctxKey[V]{}
	r.funcs[key] = f
}

type ctxKey[V any] struct{}

func Add[V any](t C, val V) {
	key := ctxKey[V]{}
	t.values[key] = val
}

// Get a value from the testing context.
//
// On the first call, calculated using a function from [Registry].
// On subsequent calls, returns the value cached in [C].
func Get[V any](t C) V {
	key := ctxKey[V]{}
	raw := t.values[key]
	if raw == nil {
		rawF := t.fixtures.funcs[key]
		if rawF == nil {
			panic("no fixture in the registry for the given type")
		}
		f := rawF.(func(C) V)
		val := f(t)
		t.values[key] = val
		return val
	}
	return raw.(V)
}

// Testing context. Responsible for caching fixture results.
//
// For convenience, inherits from [testing.T], so can be used
// as a drop-in replacement for it.
//
// Use [NewC] to construct.
type C struct {
	*testing.T
	ctx      context.Context
	fixtures Registry
	values   map[any]any
}

func NewC(t *testing.T, r Registry) C {
	return C{
		T:        t,
		ctx:      t.Context(),
		fixtures: r,
		values:   map[any]any{},
	}
}

func (t C) Context() context.Context {
	return t.ctx
}

func (t C) WithContext(ctx context.Context) C {
	t.ctx = ctx
	return t
}

func Eq[V comparable](t C, a, b V) {
	if a != b {
		t.Fatalf("got %v, expected %v", a, b)
	}
}
