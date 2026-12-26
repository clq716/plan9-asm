//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets y start at or before x and overlap it, with a stride that is not larger.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 4, 5, 8, 11, 16, 33} {
			for _, s := range [][2]int{{1, 1}, {2, 2}, {3, 3}, {1, 3}, {2, 5}} { // strides of the output and of the input
				for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 12, 16, 20} {
					v := golden.Place[float64](k, d+(n-1)*s[1]+1) // the output starts at v[0], an input at v[d]
					golden.FillF64(rng, v, false)
					want := slices.Clone(v)
					refAxpyInc(1.1, slices.Clone(v), want, n, s[1], s[0], d, 0)
					c := rec.Case(im.Name, fmt.Sprint("before", d), v)
					im.Fn(1.1, v, v, uintptr(n), uintptr(s[1]), uintptr(s[0]), uintptr(d), 0)
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s n=%d strides=%v d=%d: %s", im.Name, n, s, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
