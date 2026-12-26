//go:build arm64 || plan9_record

package f32

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start at or before x or y or both and overlap them, with a stride
// that is not larger.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 4, 5, 8, 11, 16, 33} {
			for _, s := range [][2]int{{1, 1}, {2, 2}, {3, 3}, {1, 3}, {2, 5}} { // strides of the output and of the input
				for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 12, 16, 20} {
					v := golden.Place[float32](k, d+(n-1)*s[1]+1) // the output starts at v[0], an input at v[d]
					golden.FillF32(rng, v, false)
					w := golden.Place[float32](k/2, len(v))
					golden.FillF32(rng, w, false)
					x, y, ix, iy := v, w, d, 0
					switch (k + n) % 3 {
					case 1:
						x, y, ix, iy = y, x, iy, ix
					case 2:
						y, iy = v, d/2
					}
					want := slices.Clone(v)
					refAxpyIncTo(want, s[0], 0, 1.1, slices.Clone(x), slices.Clone(y), n, s[1], s[1], ix, iy)
					c := rec.Case(im.Name, fmt.Sprint("before", d), v, w)
					im.Fn(v, uintptr(s[0]), 0, 1.1, x, y, uintptr(n), uintptr(s[1]), uintptr(s[1]), uintptr(ix), uintptr(iy))
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s n=%d strides=%v d=%d: %s", im.Name, n, s, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
