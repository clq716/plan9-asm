package add

import (
	"reflect"
	"testing"
)

func clone(s []int) []int {
	if s == nil {
		return nil
	}
	c := make([]int, len(s))
	copy(c, s)
	return c
}

// AsmAddSlice__todo is the unfinished stub of the upstream book: it only loads
// the slice headers into registers and returns without storing anything, so
// dst, a and b must be bit-for-bit unchanged after the call.
func TestAsmAddSliceTodo(t *testing.T) {
	cases := []struct {
		name          string
		dst, a, b     []int
	}{
		{"equal-len", []int{1, 2, 3}, []int{10, 20, 30}, []int{100, 200, 300}},
		{"dst-longer", []int{1, 2, 3, 4, 5}, []int{1}, []int{2}},
		{"dst-shorter", []int{1}, []int{1, 2, 3}, []int{4, 5, 6}},
		{"empty-dst", []int{}, []int{1, 2}, []int{3, 4}},
		{"nil-dst", nil, []int{1}, []int{2}},
		{"all-nil", nil, nil, nil},
	}
	for _, c := range cases {
		dstWant, aWant, bWant := clone(c.dst), clone(c.a), clone(c.b)
		AsmAddSlice__todo(c.dst, c.a, c.b)
		if !reflect.DeepEqual(c.dst, dstWant) {
			t.Errorf("%s: dst = %v, want %v (stub must not store)", c.name, c.dst, dstWant)
		}
		if !reflect.DeepEqual(c.a, aWant) {
			t.Errorf("%s: a = %v, want %v", c.name, c.a, aWant)
		}
		if !reflect.DeepEqual(c.b, bWant) {
			t.Errorf("%s: b = %v, want %v", c.name, c.b, bWant)
		}
	}
}

func BenchmarkAsmAddSliceTodo(b *testing.B) {
	dst := make([]int, 8)
	x := make([]int, 8)
	y := make([]int, 8)
	for i := 0; i < b.N; i++ {
		AsmAddSlice__todo(dst, x, y)
	}
}
