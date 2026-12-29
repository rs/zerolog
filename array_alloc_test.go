//go:build !race

package zerolog

import (
	"io"
	"testing"
)

func TestArray_ObjectNoAllocs(t *testing.T) {
	obj1 := fixtureObj{"a", "b", 2}
	obj2 := fixtureObj{"c", "d", 3}
	obj3 := fixtureObj{"e", "f", 4}
	logger := New(io.Discard)

	t.Run("Arr", func(t *testing.T) {
		allocs := testing.AllocsPerRun(100, func() {
			arr := Arr()
			arr.Object(&obj1)
			arr.Object(&obj2)
			arr.Object(&obj3)
			logger.Info().Array("objects", arr).Msg("test")
		})
		if allocs != 0 {
			t.Errorf("AllocsPerRun = %v, want 0", allocs)
		}
	})

	t.Run("CreateArray", func(t *testing.T) {
		allocs := testing.AllocsPerRun(100, func() {
			e := logger.Info()
			arr := e.CreateArray()
			arr.Object(&obj1)
			arr.Object(&obj2)
			arr.Object(&obj3)
			e.Array("objects", arr).Msg("test")
		})
		if allocs != 0 {
			t.Errorf("AllocsPerRun = %v, want 0", allocs)
		}
	})
}
