package fixie_test

import (
	"testing"

	"github.com/orsinium-labs/fixie"
)

// Test that the fixture gets called when a value is requested.
func TestCalled(t *testing.T) {
	r := fixie.NewRegistry()
	c := fixie.NewC(t, r)

	fixie.Register(r, func(c fixie.C) int {
		return 13
	})

	val := fixie.Get[int](c)
	fixie.Eq(c, val, 13)
}

// Test that the fixture result is cached.
func TestCached(t *testing.T) {
	r := fixie.NewRegistry()
	c := fixie.NewC(t, r)

	calls := 0
	fixie.Register(r, func(c fixie.C) int {
		calls++
		return 13
	})

	val1 := fixie.Get[int](c)
	val2 := fixie.Get[int](c)
	fixie.Eq(c, val1, val2)
	fixie.Eq(c, val1, 13)
	fixie.Eq(c, calls, 1)
}

// Test that fixtures can call other fixtures.
func TestSubfixtures(t *testing.T) {
	r := fixie.NewRegistry()
	c := fixie.NewC(t, r)

	calls1 := 0
	calls2 := 0
	fixie.Register(r, func(c fixie.C) int {
		calls1++
		return 13
	})
	fixie.Register(r, func(c fixie.C) string {
		calls2++
		i := fixie.Get[int](c)
		fixie.Eq(c, i, 13)
		return "hi"
	})

	val1 := fixie.Get[string](c)
	val2 := fixie.Get[string](c)
	val3 := fixie.Get[int](c)
	fixie.Eq(c, val1, val2)
	fixie.Eq(c, val1, "hi")
	fixie.Eq(c, val3, 13)
	fixie.Eq(c, calls1, 1)
	fixie.Eq(c, calls2, 1)
}
