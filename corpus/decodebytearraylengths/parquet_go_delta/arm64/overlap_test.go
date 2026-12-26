//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets offsets start before lengths, by one item or more, and overlap them.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 4, 5, 8, 15, 16, 17, 32, 33, 50, 64, 100} {
			for k, d := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 20, 40} {
				v := golden.Place[uint32](k, d+n) // offsets start at v[0], lengths at v[d]
				for i := range v {
					v[i] = rng.Uint32() >> (k % 3 * 8)
				}
				lengths := unsafe.Slice((*int32)(unsafe.Pointer(&v[d])), n)
				want := slices.Clone(v)
				last, invalid, large := refLengths(want[:n+1], slices.Clone(lengths))
				c := rec.Case(im.Name, fmt.Sprint("before", d), v)
				a, b, l := im.Fn(v[:n+1], lengths)
				if diff := golden.Diff(v, want); diff != "" || a != last || b != invalid || l != large {
					t.Fatalf("%s n=%d d=%d: got %d, %d, %v want %d, %d, %v: %s", im.Name, n, d, a, b, l, last, invalid, large, diff)
				}
				c.Out(a, b, l, v)
			}
		}
	})
}
