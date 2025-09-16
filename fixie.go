package fixie

import (
	"context"
	"testing"
)

type Registry struct {
	funcs map[any]any
}

func NewRegistry() Registry {
	return Registry{
		funcs: map[any]any{},
	}
}

func Register[V any](r Registry, f func(t T) V) {
	key := ctxKey[V]{}
	r.funcs[key] = f
}

type ctxKey[V any] struct{}

func Add[V any](t T, val V) {
	key := ctxKey[V]{}
	t.values[key] = val
}

func Get[V any](t T) V {
	key := ctxKey[V]{}
	raw := t.values[key]
	if raw == nil {
		rawF := t.fixtures.funcs[key]
		if rawF == nil {
			panic("no fixture in the registry for the given type")
		}
		f := rawF.(func(t T) V)
		val := f(t)
		t.values[key] = val
	}
	return raw.(V)
}

type T struct {
	*testing.T
	ctx      context.Context
	fixtures Registry
	values   map[any]any
}

func New(t *testing.T, r Registry) T {
	return T{
		T:        t,
		ctx:      t.Context(),
		fixtures: r,
		values:   map[any]any{},
	}
}

func (t T) Context() context.Context {
	return t.ctx
}

func (t T) WithContext(ctx context.Context) T {
	t.ctx = ctx
	return t
}
