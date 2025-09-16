package fixie

import (
	"context"
	"testing"
)

type ctxKey[V any] struct{}

func F[V any](t T, f func(t T) V) (V, T) {
	v := f(t)
	t = With(t, v)
	return v, t
}

func With[V any](t T, val V) T {
	key := ctxKey[V]{}
	if t.ctx.Value(key) != nil {
		panic("context already contains value of the given type")
	}
	t.ctx = context.WithValue(t.ctx, key, val)
	return t
}

func Get[V any](t T) V {
	raw := t.ctx.Value(ctxKey[V]{})
	if raw == nil {
		panic("no value of the given type in the context")
	}
	return raw.(V)
}

type T struct {
	*testing.T
	ctx context.Context
}

func NewT(t *testing.T) T {
	return T{T: t, ctx: t.Context()}
}

func (t T) Context() context.Context {
	return t.ctx
}

func (t T) WithContext(ctx context.Context) T {
	t.ctx = ctx
	return t
}
